#include "agni/client.h"

#include "agni/v1/webapi/snapshot.grpc.pb.h"

#include <algorithm>
#include <fstream>
#include <iterator>
#include <memory>
#include <stdexcept>
#include <utility>

#include <google/protobuf/empty.pb.h>
#include <google/protobuf/unknown_field_set.h>
#include <grpcpp/support/client_interceptor.h>

namespace agni {
namespace {

using grpc::experimental::ClientInterceptorFactoryInterface;
using grpc::experimental::ClientRpcInfo;
using grpc::experimental::InterceptionHookPoints;
using grpc::experimental::Interceptor;
using grpc::experimental::InterceptorBatchMethods;

// Header adds one metadata entry to every call: the bearer token, or a design's routing key. A gRPC
// call credential would do the same for the token, but gRPC sends call credentials only over TLS,
// and agni serve speaks cleartext for now.
class Header : public Interceptor {
 public:
  Header(const std::string* name, const std::string* value) : name_(name), value_(value) {}
  void Intercept(InterceptorBatchMethods* methods) override {
    if (methods->QueryInterceptionHookPoint(InterceptionHookPoints::PRE_SEND_INITIAL_METADATA)) {
      methods->GetSendInitialMetadata()->insert({*name_, *value_});
    }
    methods->Proceed();
  }

 private:
  const std::string* name_;
  const std::string* value_;
};

class HeaderFactory : public ClientInterceptorFactoryInterface {
 public:
  HeaderFactory(std::string name, std::string value) : name_(std::move(name)), value_(std::move(value)) {}
  Interceptor* CreateClientInterceptor(ClientRpcInfo*) override { return new Header(&name_, &value_); }

 private:
  // The channel owns this factory and outlives every interceptor it makes.
  const std::string name_;
  const std::string value_;
};

}  // namespace

std::string GrpcTarget(std::string_view server) {
  std::string_view s = server;
  if (auto at = s.find("://"); at != std::string_view::npos) {
    std::string_view scheme = s.substr(0, at);
    if (scheme != "http" && scheme != "https") {
      throw std::invalid_argument("the server " + std::string(server) + " is not http://, https:// or host:port");
    }
    s.remove_prefix(at + 3);
  }
  while (!s.empty() && s.back() == '/') s.remove_suffix(1);
  if (s.empty() || s.find('/') != std::string_view::npos) {
    throw std::invalid_argument("the server " + std::string(server) + " is not a URL with only a host and port");
  }
  return std::string(s);
}

Client::Client(std::string_view server, std::string token, const std::string& ca_file)
    : target_(GrpcTarget(server)) {
  std::shared_ptr<grpc::ChannelCredentials> creds;
  if (server.substr(0, 8) == "https://") {
    // The system's CAs, or the ones in ca_file, such as a team's own (agni issue 1765).
    grpc::SslCredentialsOptions ssl;
    if (!ca_file.empty()) {
      std::ifstream in(ca_file, std::ios::binary);
      if (!in) throw std::invalid_argument("cannot read the CA file " + ca_file);
      ssl.pem_root_certs.assign(std::istreambuf_iterator<char>(in), std::istreambuf_iterator<char>());
    }
    creds = grpc::SslCredentials(ssl);
  } else {
    creds = grpc::InsecureChannelCredentials();
  }
  creds_ = std::move(creds);
  token_ = std::move(token);
  Dial();
}

void Client::Dial() {
  std::vector<std::unique_ptr<ClientInterceptorFactoryInterface>> interceptors;
  if (!token_.empty()) interceptors.push_back(std::make_unique<HeaderFactory>("authorization", "Bearer " + token_));
  if (!route_.empty()) interceptors.push_back(std::make_unique<HeaderFactory>(std::string(kRoutingHeader), route_));
  if (interceptors.empty()) {
    channel_ = grpc::CreateChannel(target_, creds_);
    return;
  }
  channel_ = grpc::experimental::CreateCustomChannelWithInterceptors(target_, creds_, grpc::ChannelArguments(),
                                                                     std::move(interceptors));
}

Client Client::ForDesign(std::string routing_key) const {
  Client c = *this;
  c.route_ = std::move(routing_key);
  c.Dial();
  return c;
}

grpc::Status Client::Ingest(const v1::webapi::IngestRequest& request, v1::webapi::Snapshot* snapshot,
                            Client* routed) const {
  v1::webapi::IngestRequest probe = request;
  probe.set_read_board(false);
  v1::webapi::Snapshot first;
  {
    grpc::ClientContext ctx;
    grpc::Status st = Stub<v1::webapi::SnapshotService>()->Ingest(&ctx, probe, &first);
    if (!st.ok()) return st;
  }
  if (first.routing_key().empty() && !request.read_board()) {
    *snapshot = std::move(first);
    *routed = *this;
    return grpc::Status::OK;
  }
  {
    v1::webapi::DeleteSnapshotRequest del;
    del.set_name(first.name());
    google::protobuf::Empty empty;
    grpc::ClientContext ctx;
    grpc::Status st = Stub<v1::webapi::SnapshotService>()->DeleteSnapshot(&ctx, del, &empty);
    if (!st.ok()) return st;
  }
  Client r = ForDesign(first.routing_key());
  grpc::ClientContext ctx;
  grpc::Status st = r.Stub<v1::webapi::SnapshotService>()->Ingest(&ctx, request, snapshot);
  if (!st.ok()) return st;
  *routed = std::move(r);
  return grpc::Status::OK;
}

grpc::Status Client::Connect(v1::webapi::ServerInfo* info) {
  v1::webapi::ServerInfo got;
  grpc::ClientContext ctx;
  grpc::Status st = Stub<v1::webapi::ServerService>()->GetServerInfo(&ctx, v1::webapi::GetServerInfoRequest(), &got);
  if (!st.ok()) return st;
  if (got.api() != kApi) {
    return grpc::Status(grpc::StatusCode::FAILED_PRECONDITION,
                        "the server at " + target_ + " speaks \"" + got.api() + "\", and this client was built for " +
                            std::string(kApi));
  }
  info_ = got;
  if (info != nullptr) *info = std::move(got);
  return grpc::Status::OK;
}

bool Client::HasFeature(std::string_view feature) const {
  const auto& f = info_.features();
  return std::find(f.begin(), f.end(), feature) != f.end();
}

std::string CodeName(grpc::StatusCode code) {
  switch (code) {
    case grpc::StatusCode::OK: return "ok";
    case grpc::StatusCode::CANCELLED: return "canceled";
    case grpc::StatusCode::UNKNOWN: return "unknown";
    case grpc::StatusCode::INVALID_ARGUMENT: return "invalid_argument";
    case grpc::StatusCode::DEADLINE_EXCEEDED: return "deadline_exceeded";
    case grpc::StatusCode::NOT_FOUND: return "not_found";
    case grpc::StatusCode::ALREADY_EXISTS: return "already_exists";
    case grpc::StatusCode::PERMISSION_DENIED: return "permission_denied";
    case grpc::StatusCode::RESOURCE_EXHAUSTED: return "resource_exhausted";
    case grpc::StatusCode::FAILED_PRECONDITION: return "failed_precondition";
    case grpc::StatusCode::ABORTED: return "aborted";
    case grpc::StatusCode::OUT_OF_RANGE: return "out_of_range";
    case grpc::StatusCode::UNIMPLEMENTED: return "unimplemented";
    case grpc::StatusCode::INTERNAL: return "internal";
    case grpc::StatusCode::UNAVAILABLE: return "unavailable";
    case grpc::StatusCode::DATA_LOSS: return "data_loss";
    case grpc::StatusCode::UNAUTHENTICATED: return "unauthenticated";
    default: return "code_" + std::to_string(static_cast<int>(code));
  }
}

std::vector<google::protobuf::Any> ErrorDetails(const grpc::Status& status) {
  // google.rpc.Status is code = 1, message = 2 and repeated Any details = 3. Reading field 3 as an
  // unknown field spares every user of this library a copy of googleapis' status.proto.
  std::vector<google::protobuf::Any> out;
  google::protobuf::UnknownFieldSet fields;
  if (status.error_details().empty() || !fields.ParseFromString(status.error_details())) return out;
  for (int i = 0; i < fields.field_count(); ++i) {
    const auto& f = fields.field(i);
    if (f.number() != 3 || f.type() != google::protobuf::UnknownField::TYPE_LENGTH_DELIMITED) continue;
    google::protobuf::Any any;
    if (!any.ParseFromString(f.length_delimited())) return {};
    out.push_back(std::move(any));
  }
  return out;
}

}  // namespace agni
