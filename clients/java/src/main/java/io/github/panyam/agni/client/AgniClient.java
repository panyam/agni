package io.github.panyam.agni.client;

import io.github.panyam.agni.v1.webapi.CheckServiceGrpc;
import io.github.panyam.agni.v1.webapi.DesignServiceGrpc;
import io.github.panyam.agni.v1.webapi.ConnectionServiceGrpc;
import io.github.panyam.agni.v1.webapi.BomMappingServiceGrpc;
import io.github.panyam.agni.v1.webapi.LibraryAssignmentServiceGrpc;
import io.github.panyam.agni.v1.webapi.LibraryKeyServiceGrpc;
import io.github.panyam.agni.v1.webapi.LibraryServiceGrpc;
import io.github.panyam.agni.v1.webapi.PackDraftServiceGrpc;
import io.github.panyam.agni.v1.webapi.RuleSetAssertServiceGrpc;
import io.github.panyam.agni.v1.webapi.RuleSetEdgeClassServiceGrpc;
import io.github.panyam.agni.v1.webapi.RuleSetGroupKindServiceGrpc;
import io.github.panyam.agni.v1.webapi.RuleSetServiceGrpc;
import io.github.panyam.agni.v1.webapi.DeleteSnapshotRequest;
import io.github.panyam.agni.v1.webapi.DesignViewServiceGrpc;
import io.github.panyam.agni.v1.webapi.GetServerInfoRequest;
import io.github.panyam.agni.v1.webapi.IngestRequest;
import io.github.panyam.agni.v1.webapi.QueryServiceGrpc;
import io.github.panyam.agni.v1.webapi.ServerInfo;
import io.github.panyam.agni.v1.webapi.ServerServiceGrpc;
import io.github.panyam.agni.v1.webapi.Snapshot;
import io.github.panyam.agni.v1.webapi.SnapshotServiceGrpc;
import io.grpc.CallOptions;
import io.grpc.Channel;
import io.grpc.ChannelCredentials;
import io.grpc.ClientCall;
import io.grpc.ClientInterceptor;
import io.grpc.ClientInterceptors;
import io.grpc.ForwardingClientCall;
import io.grpc.Grpc;
import io.grpc.InsecureChannelCredentials;
import io.grpc.ManagedChannel;
import io.grpc.Metadata;
import io.grpc.MethodDescriptor;
import io.grpc.TlsChannelCredentials;
import java.io.File;
import java.io.IOException;
import java.io.UncheckedIOException;
import java.net.URI;
import java.util.concurrent.TimeUnit;

/**
 * A client of a shared {@code agni serve}, over gRPC (agni issue 1632). It holds one channel to the
 * server and sends the bearer token, when it has one, on every call.
 *
 * <p>Call {@link #connect()} first. It asks the server what it is and refuses a server that speaks
 * another package. Then ask questions through the stubs: {@link #snapshots()} ingests a design,
 * and the other stubs name the snapshot it returns. A service without a method here takes {@link
 * #channel()}, as in {@code DiffServiceGrpc.newBlockingStub(client.channel())}. {@link AgniErrors}
 * reads the details a failed call carries.
 *
 * <p>docsite/content/build/client-contract.md says what every language's client does.
 */
public final class AgniClient implements AutoCloseable {
  /** The proto package this client was generated from, and the only {@code api} it accepts. */
  public static final String API = "agni.v1";

  private static final Metadata.Key<String> AUTHORIZATION =
      Metadata.Key.of("authorization", Metadata.ASCII_STRING_MARSHALLER);

  /** The header a design's routing key goes in, service.RoutingHeader on the server. */
  private static final Metadata.Key<String> ROUTING =
      Metadata.Key.of("x-agni-design", Metadata.ASCII_STRING_MARSHALLER);

  private final ManagedChannel managed;
  private final Channel channel;
  // owns says whether close() shuts the channel down. A view from forDesign shares its client's.
  private final boolean owns;

  private AgniClient(ManagedChannel managed, Channel channel, boolean owns) {
    this.managed = managed;
    this.channel = channel;
    this.owns = owns;
  }

  /** A client of the server at {@code address}, with no bearer token. */
  public static AgniClient create(String address) {
    return create(address, null);
  }

  /**
   * A client of the server at {@code address}. The address is {@code http://host:port} or {@code
   * host:port} for cleartext HTTP/2, or {@code https://host:port} for TLS. A non-empty {@code token}
   * goes out as {@code authorization: Bearer <token>} on every call. A server started with {@code
   * --auth tokens} refuses a call without a good one (agni issue 1627).
   */
  public static AgniClient create(String address, String token) {
    return create(address, token, null);
  }

  /**
   * A client of the server at {@code address} with {@code token}, as {@link #create(String,
   * String)}, that trusts the CA certificates in the PEM file {@code caFile} for an {@code https://}
   * address, in place of the system's (agni issue 1765). A team's own CA signs its server's
   * certificate this way. A null or empty {@code caFile} trusts the system's CAs.
   *
   * @throws UncheckedIOException when {@code caFile} can't be read
   */
  public static AgniClient create(String address, String token, String caFile) {
    Target t = Target.parse(address);
    ChannelCredentials creds;
    if (!t.tls) {
      creds = InsecureChannelCredentials.create();
    } else if (caFile == null || caFile.isEmpty()) {
      creds = TlsChannelCredentials.create();
    } else {
      try {
        creds = TlsChannelCredentials.newBuilder().trustManager(new File(caFile)).build();
      } catch (IOException e) {
        throw new UncheckedIOException("cannot read the CA file " + caFile, e);
      }
    }
    ManagedChannel managed = Grpc.newChannelBuilderForAddress(t.host, t.port, creds).build();
    Channel channel = managed;
    if (token != null && !token.isEmpty()) {
      channel = ClientInterceptors.intercept(managed, new Header(AUTHORIZATION, "Bearer " + token));
    }
    return new AgniClient(managed, channel, true);
  }

  /**
   * Asks the server what it is, and returns its answer when it speaks {@link #API}.
   *
   * @throws IncompatibleServerException when the server speaks another package
   * @throws io.grpc.StatusRuntimeException when the call fails
   */
  public ServerInfo connect() {
    ServerInfo info = server().getServerInfo(GetServerInfoRequest.getDefaultInstance());
    if (!API.equals(info.getApi())) {
      throw new IncompatibleServerException(info);
    }
    return info;
  }

  /**
   * A view of this client whose every call sends {@code routingKey} as {@code X-Agni-Design}, so a
   * router in front of several replicas sends the calls to the replica reading that design (agni
   * issues 1827 and 2151). The key is a snapshot's or a stored design's {@code routing_key}. The
   * view shares this client's channel, and closing it leaves the channel open. An empty key gives a
   * view that sends no header.
   */
  public AgniClient forDesign(String routingKey) {
    if (routingKey == null || routingKey.isEmpty()) {
      return new AgniClient(managed, channel, false);
    }
    return new AgniClient(
        managed, ClientInterceptors.intercept(channel, new Header(ROUTING, routingKey)), false);
  }

  /** What {@link #ingest} returns: the snapshot, and a view routed to the replica holding it. */
  public record Routed(Snapshot snapshot, AgniClient client) {}

  /**
   * Ingests a design on the replica its routing key picks, as {@code agni --remote} does (agni issue
   * 2151). The first ingest can reach any replica, so it goes without {@code read_board} and only
   * resolves the design. Its answer carries the key. This deletes that snapshot, sending no key, so
   * the delete reaches the replica holding it, then ingests {@code request} through {@link
   * #forDesign}. Ask every later question, and delete the snapshot, through the returned client.
   * A server that issues no key keeps the first snapshot when {@code request} reads no board.
   *
   * @throws io.grpc.StatusRuntimeException when a call fails
   */
  public Routed ingest(IngestRequest request) {
    Snapshot probe = snapshots().ingest(request.toBuilder().setReadBoard(false).build());
    String key = probe.getRoutingKey();
    if (key.isEmpty() && !request.getReadBoard()) {
      return new Routed(probe, forDesign(""));
    }
    snapshots().deleteSnapshot(DeleteSnapshotRequest.newBuilder().setName(probe.getName()).build());
    AgniClient routed = forDesign(key);
    return new Routed(routed.snapshots().ingest(request), routed);
  }

  /** The channel every stub here uses, with the bearer token attached. */
  public Channel channel() {
    return channel;
  }

  public ServerServiceGrpc.ServerServiceBlockingStub server() {
    return ServerServiceGrpc.newBlockingStub(channel);
  }

  public SnapshotServiceGrpc.SnapshotServiceBlockingStub snapshots() {
    return SnapshotServiceGrpc.newBlockingStub(channel);
  }

  /** The designs a server holds, by name (agni issue 1694). */
  public DesignServiceGrpc.DesignServiceBlockingStub designs() {
    return DesignServiceGrpc.newBlockingStub(channel);
  }

  /** The connections a server reads private sources through, by name (agni issue 1724). */
  public ConnectionServiceGrpc.ConnectionServiceBlockingStub connections() {
    return ConnectionServiceGrpc.newBlockingStub(channel);
  }

  /** The libraries a server keeps, how to read a design, by name (agni issue 2451). */
  public LibraryServiceGrpc.LibraryServiceBlockingStub libraries() {
    return LibraryServiceGrpc.newBlockingStub(channel);
  }

  /** A library's BOM mapping, edited through its drafts (agni issue 2638). */
  public BomMappingServiceGrpc.BomMappingServiceBlockingStub bomMappings() {
    return BomMappingServiceGrpc.newBlockingStub(channel);
  }

  /** A library's assignments, edited through its drafts (agni issue 2638). */
  public LibraryAssignmentServiceGrpc.LibraryAssignmentServiceBlockingStub libraryAssignments() {
    return LibraryAssignmentServiceGrpc.newBlockingStub(channel);
  }

  /** The keys a library declares, edited through its drafts (agni issue 2638). */
  public LibraryKeyServiceGrpc.LibraryKeyServiceBlockingStub libraryKeys() {
    return LibraryKeyServiceGrpc.newBlockingStub(channel);
  }

  /** The rule sets a server keeps, what to check a design for, by name (agni issue 2451). */
  public RuleSetServiceGrpc.RuleSetServiceBlockingStub ruleSets() {
    return RuleSetServiceGrpc.newBlockingStub(channel);
  }

  /** A rule set's edge classes, edited through its drafts (agni issue 2647). */
  public RuleSetEdgeClassServiceGrpc.RuleSetEdgeClassServiceBlockingStub ruleSetEdgeClasses() {
    return RuleSetEdgeClassServiceGrpc.newBlockingStub(channel);
  }

  /** A rule set's group kinds, edited through its drafts (agni issue 2647). */
  public RuleSetGroupKindServiceGrpc.RuleSetGroupKindServiceBlockingStub ruleSetGroupKinds() {
    return RuleSetGroupKindServiceGrpc.newBlockingStub(channel);
  }

  /** A rule set's asserts, edited through its drafts (agni issue 2647). */
  public RuleSetAssertServiceGrpc.RuleSetAssertServiceBlockingStub ruleSetAsserts() {
    return RuleSetAssertServiceGrpc.newBlockingStub(channel);
  }

  /** PackDraftService, a library's or rule set's change before it is committed (agni issue 2422). */
  public PackDraftServiceGrpc.PackDraftServiceBlockingStub packDrafts() {
    return PackDraftServiceGrpc.newBlockingStub(channel);
  }

  public DesignViewServiceGrpc.DesignViewServiceBlockingStub designViews() {
    return DesignViewServiceGrpc.newBlockingStub(channel);
  }

  public CheckServiceGrpc.CheckServiceBlockingStub checks() {
    return CheckServiceGrpc.newBlockingStub(channel);
  }

  public QueryServiceGrpc.QueryServiceBlockingStub queries() {
    return QueryServiceGrpc.newBlockingStub(channel);
  }

  /**
   * Closes the channel, waiting up to five seconds for calls in flight. A view from {@link
   * #forDesign} or {@link #ingest} leaves its client's channel open.
   */
  @Override
  public void close() {
    if (!owns) {
      return;
    }
    managed.shutdown();
    try {
      if (!managed.awaitTermination(5, TimeUnit.SECONDS)) {
        managed.shutdownNow();
      }
    } catch (InterruptedException e) {
      managed.shutdownNow();
      Thread.currentThread().interrupt();
    }
  }

  /** The host, port and transport an address names. */
  private record Target(String host, int port, boolean tls) {
    static Target parse(String address) {
      String a = address.trim();
      if (!a.contains("://")) {
        a = "http://" + a;
      }
      URI u = URI.create(a);
      boolean tls;
      switch (u.getScheme()) {
        case "http" -> tls = false;
        case "https" -> tls = true;
        default ->
            throw new IllegalArgumentException(
                "agni: the address " + address + " is not http://host:port or https://host:port");
      }
      if (u.getHost() == null) {
        throw new IllegalArgumentException("agni: the address " + address + " names no host");
      }
      int port = u.getPort() >= 0 ? u.getPort() : (tls ? 443 : 80);
      return new Target(u.getHost(), port, tls);
    }
  }

  /** Header adds one metadata entry to every call: the bearer token, or a design's routing key. */
  private static final class Header implements ClientInterceptor {
    private final Metadata.Key<String> key;
    private final String value;

    Header(Metadata.Key<String> key, String value) {
      this.key = key;
      this.value = value;
    }

    @Override
    public <Q, R> ClientCall<Q, R> interceptCall(
        MethodDescriptor<Q, R> method, CallOptions options, Channel next) {
      return new ForwardingClientCall.SimpleForwardingClientCall<>(next.newCall(method, options)) {
        @Override
        public void start(Listener<R> listener, Metadata headers) {
          headers.put(key, value);
          super.start(listener, headers);
        }
      };
    }
  }
}
