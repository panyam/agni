package io.github.panyam.agni.v1.webapi;

import static io.grpc.MethodDescriptor.generateFullMethodName;

/**
 * <pre>
 * PackDraftService keeps changes to a pack before they are committed (agni issue 2422). Trying a
 * change is a value, CompareAssignments, and stores nothing. Keeping it is a resource: a draft has a
 * URL, so a reviewer opens someone else's draft, sees what it changes and comments before it reaches
 * every design that attaches the pack.
 * A library's draft lives at "libraries/{library}/drafts/{draft}" and a rule set's at
 * "rulesets/{rule_set}/drafts/{draft}". A library's draft changes its assignments and keys, and a
 * rule set's its edge classes, group kinds and asserts. An operation of the other kind is
 * INVALID_ARGUMENT.
 * </pre>
 */
@io.grpc.stub.annotations.GrpcGenerated
public final class PackDraftServiceGrpc {

  private PackDraftServiceGrpc() {}

  public static final java.lang.String SERVICE_NAME = "agni.v1.webapi.PackDraftService";

  // Static method descriptors that strictly reflect the proto.
  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreatePackDraftRequest,
      io.github.panyam.agni.v1.webapi.PackDraft> getCreatePackDraftMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "CreatePackDraft",
      requestType = io.github.panyam.agni.v1.webapi.CreatePackDraftRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.PackDraft.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreatePackDraftRequest,
      io.github.panyam.agni.v1.webapi.PackDraft> getCreatePackDraftMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreatePackDraftRequest, io.github.panyam.agni.v1.webapi.PackDraft> getCreatePackDraftMethod;
    if ((getCreatePackDraftMethod = PackDraftServiceGrpc.getCreatePackDraftMethod) == null) {
      synchronized (PackDraftServiceGrpc.class) {
        if ((getCreatePackDraftMethod = PackDraftServiceGrpc.getCreatePackDraftMethod) == null) {
          PackDraftServiceGrpc.getCreatePackDraftMethod = getCreatePackDraftMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.CreatePackDraftRequest, io.github.panyam.agni.v1.webapi.PackDraft>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "CreatePackDraft"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.CreatePackDraftRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.PackDraft.getDefaultInstance()))
              .setSchemaDescriptor(new PackDraftServiceMethodDescriptorSupplier("CreatePackDraft"))
              .build();
        }
      }
    }
    return getCreatePackDraftMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetPackDraftRequest,
      io.github.panyam.agni.v1.webapi.PackDraft> getGetPackDraftMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetPackDraft",
      requestType = io.github.panyam.agni.v1.webapi.GetPackDraftRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.PackDraft.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetPackDraftRequest,
      io.github.panyam.agni.v1.webapi.PackDraft> getGetPackDraftMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetPackDraftRequest, io.github.panyam.agni.v1.webapi.PackDraft> getGetPackDraftMethod;
    if ((getGetPackDraftMethod = PackDraftServiceGrpc.getGetPackDraftMethod) == null) {
      synchronized (PackDraftServiceGrpc.class) {
        if ((getGetPackDraftMethod = PackDraftServiceGrpc.getGetPackDraftMethod) == null) {
          PackDraftServiceGrpc.getGetPackDraftMethod = getGetPackDraftMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetPackDraftRequest, io.github.panyam.agni.v1.webapi.PackDraft>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetPackDraft"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetPackDraftRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.PackDraft.getDefaultInstance()))
              .setSchemaDescriptor(new PackDraftServiceMethodDescriptorSupplier("GetPackDraft"))
              .build();
        }
      }
    }
    return getGetPackDraftMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListPackDraftsRequest,
      io.github.panyam.agni.v1.webapi.ListPackDraftsResponse> getListPackDraftsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListPackDrafts",
      requestType = io.github.panyam.agni.v1.webapi.ListPackDraftsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListPackDraftsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListPackDraftsRequest,
      io.github.panyam.agni.v1.webapi.ListPackDraftsResponse> getListPackDraftsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListPackDraftsRequest, io.github.panyam.agni.v1.webapi.ListPackDraftsResponse> getListPackDraftsMethod;
    if ((getListPackDraftsMethod = PackDraftServiceGrpc.getListPackDraftsMethod) == null) {
      synchronized (PackDraftServiceGrpc.class) {
        if ((getListPackDraftsMethod = PackDraftServiceGrpc.getListPackDraftsMethod) == null) {
          PackDraftServiceGrpc.getListPackDraftsMethod = getListPackDraftsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListPackDraftsRequest, io.github.panyam.agni.v1.webapi.ListPackDraftsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListPackDrafts"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListPackDraftsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListPackDraftsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new PackDraftServiceMethodDescriptorSupplier("ListPackDrafts"))
              .build();
        }
      }
    }
    return getListPackDraftsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdatePackDraftRequest,
      io.github.panyam.agni.v1.webapi.PackDraft> getUpdatePackDraftMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "UpdatePackDraft",
      requestType = io.github.panyam.agni.v1.webapi.UpdatePackDraftRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.PackDraft.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdatePackDraftRequest,
      io.github.panyam.agni.v1.webapi.PackDraft> getUpdatePackDraftMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdatePackDraftRequest, io.github.panyam.agni.v1.webapi.PackDraft> getUpdatePackDraftMethod;
    if ((getUpdatePackDraftMethod = PackDraftServiceGrpc.getUpdatePackDraftMethod) == null) {
      synchronized (PackDraftServiceGrpc.class) {
        if ((getUpdatePackDraftMethod = PackDraftServiceGrpc.getUpdatePackDraftMethod) == null) {
          PackDraftServiceGrpc.getUpdatePackDraftMethod = getUpdatePackDraftMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.UpdatePackDraftRequest, io.github.panyam.agni.v1.webapi.PackDraft>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "UpdatePackDraft"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.UpdatePackDraftRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.PackDraft.getDefaultInstance()))
              .setSchemaDescriptor(new PackDraftServiceMethodDescriptorSupplier("UpdatePackDraft"))
              .build();
        }
      }
    }
    return getUpdatePackDraftMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeletePackDraftRequest,
      com.google.protobuf.Empty> getDeletePackDraftMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "DeletePackDraft",
      requestType = io.github.panyam.agni.v1.webapi.DeletePackDraftRequest.class,
      responseType = com.google.protobuf.Empty.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeletePackDraftRequest,
      com.google.protobuf.Empty> getDeletePackDraftMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeletePackDraftRequest, com.google.protobuf.Empty> getDeletePackDraftMethod;
    if ((getDeletePackDraftMethod = PackDraftServiceGrpc.getDeletePackDraftMethod) == null) {
      synchronized (PackDraftServiceGrpc.class) {
        if ((getDeletePackDraftMethod = PackDraftServiceGrpc.getDeletePackDraftMethod) == null) {
          PackDraftServiceGrpc.getDeletePackDraftMethod = getDeletePackDraftMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.DeletePackDraftRequest, com.google.protobuf.Empty>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "DeletePackDraft"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.DeletePackDraftRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  com.google.protobuf.Empty.getDefaultInstance()))
              .setSchemaDescriptor(new PackDraftServiceMethodDescriptorSupplier("DeletePackDraft"))
              .build();
        }
      }
    }
    return getDeletePackDraftMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.TryPackDraftRequest,
      io.github.panyam.agni.v1.webapi.Operation> getTryPackDraftMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "TryPackDraft",
      requestType = io.github.panyam.agni.v1.webapi.TryPackDraftRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Operation.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.TryPackDraftRequest,
      io.github.panyam.agni.v1.webapi.Operation> getTryPackDraftMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.TryPackDraftRequest, io.github.panyam.agni.v1.webapi.Operation> getTryPackDraftMethod;
    if ((getTryPackDraftMethod = PackDraftServiceGrpc.getTryPackDraftMethod) == null) {
      synchronized (PackDraftServiceGrpc.class) {
        if ((getTryPackDraftMethod = PackDraftServiceGrpc.getTryPackDraftMethod) == null) {
          PackDraftServiceGrpc.getTryPackDraftMethod = getTryPackDraftMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.TryPackDraftRequest, io.github.panyam.agni.v1.webapi.Operation>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "TryPackDraft"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.TryPackDraftRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Operation.getDefaultInstance()))
              .setSchemaDescriptor(new PackDraftServiceMethodDescriptorSupplier("TryPackDraft"))
              .build();
        }
      }
    }
    return getTryPackDraftMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CommitPackDraftRequest,
      io.github.panyam.agni.v1.webapi.CommitPackDraftResponse> getCommitPackDraftMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "CommitPackDraft",
      requestType = io.github.panyam.agni.v1.webapi.CommitPackDraftRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.CommitPackDraftResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CommitPackDraftRequest,
      io.github.panyam.agni.v1.webapi.CommitPackDraftResponse> getCommitPackDraftMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CommitPackDraftRequest, io.github.panyam.agni.v1.webapi.CommitPackDraftResponse> getCommitPackDraftMethod;
    if ((getCommitPackDraftMethod = PackDraftServiceGrpc.getCommitPackDraftMethod) == null) {
      synchronized (PackDraftServiceGrpc.class) {
        if ((getCommitPackDraftMethod = PackDraftServiceGrpc.getCommitPackDraftMethod) == null) {
          PackDraftServiceGrpc.getCommitPackDraftMethod = getCommitPackDraftMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.CommitPackDraftRequest, io.github.panyam.agni.v1.webapi.CommitPackDraftResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "CommitPackDraft"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.CommitPackDraftRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.CommitPackDraftResponse.getDefaultInstance()))
              .setSchemaDescriptor(new PackDraftServiceMethodDescriptorSupplier("CommitPackDraft"))
              .build();
        }
      }
    }
    return getCommitPackDraftMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.RenderPackRequest,
      io.github.panyam.agni.v1.webapi.RenderedPack> getRenderPackMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "RenderPack",
      requestType = io.github.panyam.agni.v1.webapi.RenderPackRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.RenderedPack.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.RenderPackRequest,
      io.github.panyam.agni.v1.webapi.RenderedPack> getRenderPackMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.RenderPackRequest, io.github.panyam.agni.v1.webapi.RenderedPack> getRenderPackMethod;
    if ((getRenderPackMethod = PackDraftServiceGrpc.getRenderPackMethod) == null) {
      synchronized (PackDraftServiceGrpc.class) {
        if ((getRenderPackMethod = PackDraftServiceGrpc.getRenderPackMethod) == null) {
          PackDraftServiceGrpc.getRenderPackMethod = getRenderPackMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.RenderPackRequest, io.github.panyam.agni.v1.webapi.RenderedPack>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "RenderPack"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.RenderPackRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.RenderedPack.getDefaultInstance()))
              .setSchemaDescriptor(new PackDraftServiceMethodDescriptorSupplier("RenderPack"))
              .build();
        }
      }
    }
    return getRenderPackMethod;
  }

  /**
   * Creates a new async stub that supports all call types for the service
   */
  public static PackDraftServiceStub newStub(io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<PackDraftServiceStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<PackDraftServiceStub>() {
        @java.lang.Override
        public PackDraftServiceStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new PackDraftServiceStub(channel, callOptions);
        }
      };
    return PackDraftServiceStub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports all types of calls on the service
   */
  public static PackDraftServiceBlockingV2Stub newBlockingV2Stub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<PackDraftServiceBlockingV2Stub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<PackDraftServiceBlockingV2Stub>() {
        @java.lang.Override
        public PackDraftServiceBlockingV2Stub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new PackDraftServiceBlockingV2Stub(channel, callOptions);
        }
      };
    return PackDraftServiceBlockingV2Stub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports unary and streaming output calls on the service
   */
  public static PackDraftServiceBlockingStub newBlockingStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<PackDraftServiceBlockingStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<PackDraftServiceBlockingStub>() {
        @java.lang.Override
        public PackDraftServiceBlockingStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new PackDraftServiceBlockingStub(channel, callOptions);
        }
      };
    return PackDraftServiceBlockingStub.newStub(factory, channel);
  }

  /**
   * Creates a new ListenableFuture-style stub that supports unary calls on the service
   */
  public static PackDraftServiceFutureStub newFutureStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<PackDraftServiceFutureStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<PackDraftServiceFutureStub>() {
        @java.lang.Override
        public PackDraftServiceFutureStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new PackDraftServiceFutureStub(channel, callOptions);
        }
      };
    return PackDraftServiceFutureStub.newStub(factory, channel);
  }

  /**
   * <pre>
   * PackDraftService keeps changes to a pack before they are committed (agni issue 2422). Trying a
   * change is a value, CompareAssignments, and stores nothing. Keeping it is a resource: a draft has a
   * URL, so a reviewer opens someone else's draft, sees what it changes and comments before it reaches
   * every design that attaches the pack.
   * A library's draft lives at "libraries/{library}/drafts/{draft}" and a rule set's at
   * "rulesets/{rule_set}/drafts/{draft}". A library's draft changes its assignments and keys, and a
   * rule set's its edge classes, group kinds and asserts. An operation of the other kind is
   * INVALID_ARGUMENT.
   * </pre>
   */
  public interface AsyncService {

    /**
     * <pre>
     * CreatePackDraft keeps a new draft of the pack parent names, based on the pack as it is now. The
     * caller becomes its owner. A draft_id the pack already has is ALREADY_EXISTS.
     * </pre>
     */
    default void createPackDraft(io.github.panyam.agni.v1.webapi.CreatePackDraftRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.PackDraft> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getCreatePackDraftMethod(), responseObserver);
    }

    /**
     */
    default void getPackDraft(io.github.panyam.agni.v1.webapi.GetPackDraftRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.PackDraft> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetPackDraftMethod(), responseObserver);
    }

    /**
     * <pre>
     * ListPackDrafts lists a pack's drafts by name. A draft untouched for 30 days is listed with stale
     * set. The server never deletes a draft on its own.
     * </pre>
     */
    default void listPackDrafts(io.github.panyam.agni.v1.webapi.ListPackDraftsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListPackDraftsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListPackDraftsMethod(), responseObserver);
    }

    /**
     * <pre>
     * UpdatePackDraft changes a draft's title or operations, as update_mask names. Each operation must
     * apply to the draft's base, or the update is INVALID_ARGUMENT and names the operation.
     * </pre>
     */
    default void updatePackDraft(io.github.panyam.agni.v1.webapi.UpdatePackDraftRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.PackDraft> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getUpdatePackDraftMethod(), responseObserver);
    }

    /**
     */
    default void deletePackDraft(io.github.panyam.agni.v1.webapi.DeletePackDraftRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getDeletePackDraftMethod(), responseObserver);
    }

    /**
     * <pre>
     * TryPackDraft reads every stored design that attaches the pack, as it is and with the draft
     * applied, and keeps what changes on the draft as last_try. It returns at once with an operation of
     * kind "try-draft", which WaitOperation follows, so closing a tab does not stop it.
     * </pre>
     */
    default void tryPackDraft(io.github.panyam.agni.v1.webapi.TryPackDraftRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Operation> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getTryPackDraftMethod(), responseObserver);
    }

    /**
     * <pre>
     * CommitPackDraft writes the pack's next version as one write. When the pack moved since the
     * draft's base, the operations apply again on the new version, and one on a part someone else
     * changed stops the commit as FAILED_PRECONDITION naming the part. A linked pack is never written:
     * the response carries the pack as YAML for its repo. A committed draft is deleted.
     * </pre>
     */
    default void commitPackDraft(io.github.panyam.agni.v1.webapi.CommitPackDraftRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.CommitPackDraftResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getCommitPackDraftMethod(), responseObserver);
    }

    /**
     * <pre>
     * RenderPack writes a lexicon, a BOM mapping, a part list or a rule set as the project.yaml that
     * holds it, as its draft leaves it when one is named (agni issue 2692). agni config push reads that
     * file back. A symbol pack and a module have no yaml form, so they are FAILED_PRECONDITION.
     * </pre>
     */
    default void renderPack(io.github.panyam.agni.v1.webapi.RenderPackRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RenderedPack> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getRenderPackMethod(), responseObserver);
    }
  }

  /**
   * Base class for the server implementation of the service PackDraftService.
   * <pre>
   * PackDraftService keeps changes to a pack before they are committed (agni issue 2422). Trying a
   * change is a value, CompareAssignments, and stores nothing. Keeping it is a resource: a draft has a
   * URL, so a reviewer opens someone else's draft, sees what it changes and comments before it reaches
   * every design that attaches the pack.
   * A library's draft lives at "libraries/{library}/drafts/{draft}" and a rule set's at
   * "rulesets/{rule_set}/drafts/{draft}". A library's draft changes its assignments and keys, and a
   * rule set's its edge classes, group kinds and asserts. An operation of the other kind is
   * INVALID_ARGUMENT.
   * </pre>
   */
  public static abstract class PackDraftServiceImplBase
      implements io.grpc.BindableService, AsyncService {

    @java.lang.Override public final io.grpc.ServerServiceDefinition bindService() {
      return PackDraftServiceGrpc.bindService(this);
    }
  }

  /**
   * A stub to allow clients to do asynchronous rpc calls to service PackDraftService.
   * <pre>
   * PackDraftService keeps changes to a pack before they are committed (agni issue 2422). Trying a
   * change is a value, CompareAssignments, and stores nothing. Keeping it is a resource: a draft has a
   * URL, so a reviewer opens someone else's draft, sees what it changes and comments before it reaches
   * every design that attaches the pack.
   * A library's draft lives at "libraries/{library}/drafts/{draft}" and a rule set's at
   * "rulesets/{rule_set}/drafts/{draft}". A library's draft changes its assignments and keys, and a
   * rule set's its edge classes, group kinds and asserts. An operation of the other kind is
   * INVALID_ARGUMENT.
   * </pre>
   */
  public static final class PackDraftServiceStub
      extends io.grpc.stub.AbstractAsyncStub<PackDraftServiceStub> {
    private PackDraftServiceStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected PackDraftServiceStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new PackDraftServiceStub(channel, callOptions);
    }

    /**
     * <pre>
     * CreatePackDraft keeps a new draft of the pack parent names, based on the pack as it is now. The
     * caller becomes its owner. A draft_id the pack already has is ALREADY_EXISTS.
     * </pre>
     */
    public void createPackDraft(io.github.panyam.agni.v1.webapi.CreatePackDraftRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.PackDraft> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getCreatePackDraftMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void getPackDraft(io.github.panyam.agni.v1.webapi.GetPackDraftRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.PackDraft> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetPackDraftMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ListPackDrafts lists a pack's drafts by name. A draft untouched for 30 days is listed with stale
     * set. The server never deletes a draft on its own.
     * </pre>
     */
    public void listPackDrafts(io.github.panyam.agni.v1.webapi.ListPackDraftsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListPackDraftsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListPackDraftsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * UpdatePackDraft changes a draft's title or operations, as update_mask names. Each operation must
     * apply to the draft's base, or the update is INVALID_ARGUMENT and names the operation.
     * </pre>
     */
    public void updatePackDraft(io.github.panyam.agni.v1.webapi.UpdatePackDraftRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.PackDraft> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getUpdatePackDraftMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void deletePackDraft(io.github.panyam.agni.v1.webapi.DeletePackDraftRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getDeletePackDraftMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * TryPackDraft reads every stored design that attaches the pack, as it is and with the draft
     * applied, and keeps what changes on the draft as last_try. It returns at once with an operation of
     * kind "try-draft", which WaitOperation follows, so closing a tab does not stop it.
     * </pre>
     */
    public void tryPackDraft(io.github.panyam.agni.v1.webapi.TryPackDraftRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Operation> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getTryPackDraftMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * CommitPackDraft writes the pack's next version as one write. When the pack moved since the
     * draft's base, the operations apply again on the new version, and one on a part someone else
     * changed stops the commit as FAILED_PRECONDITION naming the part. A linked pack is never written:
     * the response carries the pack as YAML for its repo. A committed draft is deleted.
     * </pre>
     */
    public void commitPackDraft(io.github.panyam.agni.v1.webapi.CommitPackDraftRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.CommitPackDraftResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getCommitPackDraftMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * RenderPack writes a lexicon, a BOM mapping, a part list or a rule set as the project.yaml that
     * holds it, as its draft leaves it when one is named (agni issue 2692). agni config push reads that
     * file back. A symbol pack and a module have no yaml form, so they are FAILED_PRECONDITION.
     * </pre>
     */
    public void renderPack(io.github.panyam.agni.v1.webapi.RenderPackRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RenderedPack> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getRenderPackMethod(), getCallOptions()), request, responseObserver);
    }
  }

  /**
   * A stub to allow clients to do synchronous rpc calls to service PackDraftService.
   * <pre>
   * PackDraftService keeps changes to a pack before they are committed (agni issue 2422). Trying a
   * change is a value, CompareAssignments, and stores nothing. Keeping it is a resource: a draft has a
   * URL, so a reviewer opens someone else's draft, sees what it changes and comments before it reaches
   * every design that attaches the pack.
   * A library's draft lives at "libraries/{library}/drafts/{draft}" and a rule set's at
   * "rulesets/{rule_set}/drafts/{draft}". A library's draft changes its assignments and keys, and a
   * rule set's its edge classes, group kinds and asserts. An operation of the other kind is
   * INVALID_ARGUMENT.
   * </pre>
   */
  public static final class PackDraftServiceBlockingV2Stub
      extends io.grpc.stub.AbstractBlockingStub<PackDraftServiceBlockingV2Stub> {
    private PackDraftServiceBlockingV2Stub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected PackDraftServiceBlockingV2Stub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new PackDraftServiceBlockingV2Stub(channel, callOptions);
    }

    /**
     * <pre>
     * CreatePackDraft keeps a new draft of the pack parent names, based on the pack as it is now. The
     * caller becomes its owner. A draft_id the pack already has is ALREADY_EXISTS.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.PackDraft createPackDraft(io.github.panyam.agni.v1.webapi.CreatePackDraftRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getCreatePackDraftMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.PackDraft getPackDraft(io.github.panyam.agni.v1.webapi.GetPackDraftRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetPackDraftMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListPackDrafts lists a pack's drafts by name. A draft untouched for 30 days is listed with stale
     * set. The server never deletes a draft on its own.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListPackDraftsResponse listPackDrafts(io.github.panyam.agni.v1.webapi.ListPackDraftsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListPackDraftsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdatePackDraft changes a draft's title or operations, as update_mask names. Each operation must
     * apply to the draft's base, or the update is INVALID_ARGUMENT and names the operation.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.PackDraft updatePackDraft(io.github.panyam.agni.v1.webapi.UpdatePackDraftRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getUpdatePackDraftMethod(), getCallOptions(), request);
    }

    /**
     */
    public com.google.protobuf.Empty deletePackDraft(io.github.panyam.agni.v1.webapi.DeletePackDraftRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getDeletePackDraftMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * TryPackDraft reads every stored design that attaches the pack, as it is and with the draft
     * applied, and keeps what changes on the draft as last_try. It returns at once with an operation of
     * kind "try-draft", which WaitOperation follows, so closing a tab does not stop it.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Operation tryPackDraft(io.github.panyam.agni.v1.webapi.TryPackDraftRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getTryPackDraftMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * CommitPackDraft writes the pack's next version as one write. When the pack moved since the
     * draft's base, the operations apply again on the new version, and one on a part someone else
     * changed stops the commit as FAILED_PRECONDITION naming the part. A linked pack is never written:
     * the response carries the pack as YAML for its repo. A committed draft is deleted.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.CommitPackDraftResponse commitPackDraft(io.github.panyam.agni.v1.webapi.CommitPackDraftRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getCommitPackDraftMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * RenderPack writes a lexicon, a BOM mapping, a part list or a rule set as the project.yaml that
     * holds it, as its draft leaves it when one is named (agni issue 2692). agni config push reads that
     * file back. A symbol pack and a module have no yaml form, so they are FAILED_PRECONDITION.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RenderedPack renderPack(io.github.panyam.agni.v1.webapi.RenderPackRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getRenderPackMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do limited synchronous rpc calls to service PackDraftService.
   * <pre>
   * PackDraftService keeps changes to a pack before they are committed (agni issue 2422). Trying a
   * change is a value, CompareAssignments, and stores nothing. Keeping it is a resource: a draft has a
   * URL, so a reviewer opens someone else's draft, sees what it changes and comments before it reaches
   * every design that attaches the pack.
   * A library's draft lives at "libraries/{library}/drafts/{draft}" and a rule set's at
   * "rulesets/{rule_set}/drafts/{draft}". A library's draft changes its assignments and keys, and a
   * rule set's its edge classes, group kinds and asserts. An operation of the other kind is
   * INVALID_ARGUMENT.
   * </pre>
   */
  public static final class PackDraftServiceBlockingStub
      extends io.grpc.stub.AbstractBlockingStub<PackDraftServiceBlockingStub> {
    private PackDraftServiceBlockingStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected PackDraftServiceBlockingStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new PackDraftServiceBlockingStub(channel, callOptions);
    }

    /**
     * <pre>
     * CreatePackDraft keeps a new draft of the pack parent names, based on the pack as it is now. The
     * caller becomes its owner. A draft_id the pack already has is ALREADY_EXISTS.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.PackDraft createPackDraft(io.github.panyam.agni.v1.webapi.CreatePackDraftRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getCreatePackDraftMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.PackDraft getPackDraft(io.github.panyam.agni.v1.webapi.GetPackDraftRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetPackDraftMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListPackDrafts lists a pack's drafts by name. A draft untouched for 30 days is listed with stale
     * set. The server never deletes a draft on its own.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListPackDraftsResponse listPackDrafts(io.github.panyam.agni.v1.webapi.ListPackDraftsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListPackDraftsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdatePackDraft changes a draft's title or operations, as update_mask names. Each operation must
     * apply to the draft's base, or the update is INVALID_ARGUMENT and names the operation.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.PackDraft updatePackDraft(io.github.panyam.agni.v1.webapi.UpdatePackDraftRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getUpdatePackDraftMethod(), getCallOptions(), request);
    }

    /**
     */
    public com.google.protobuf.Empty deletePackDraft(io.github.panyam.agni.v1.webapi.DeletePackDraftRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getDeletePackDraftMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * TryPackDraft reads every stored design that attaches the pack, as it is and with the draft
     * applied, and keeps what changes on the draft as last_try. It returns at once with an operation of
     * kind "try-draft", which WaitOperation follows, so closing a tab does not stop it.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Operation tryPackDraft(io.github.panyam.agni.v1.webapi.TryPackDraftRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getTryPackDraftMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * CommitPackDraft writes the pack's next version as one write. When the pack moved since the
     * draft's base, the operations apply again on the new version, and one on a part someone else
     * changed stops the commit as FAILED_PRECONDITION naming the part. A linked pack is never written:
     * the response carries the pack as YAML for its repo. A committed draft is deleted.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.CommitPackDraftResponse commitPackDraft(io.github.panyam.agni.v1.webapi.CommitPackDraftRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getCommitPackDraftMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * RenderPack writes a lexicon, a BOM mapping, a part list or a rule set as the project.yaml that
     * holds it, as its draft leaves it when one is named (agni issue 2692). agni config push reads that
     * file back. A symbol pack and a module have no yaml form, so they are FAILED_PRECONDITION.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RenderedPack renderPack(io.github.panyam.agni.v1.webapi.RenderPackRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getRenderPackMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do ListenableFuture-style rpc calls to service PackDraftService.
   * <pre>
   * PackDraftService keeps changes to a pack before they are committed (agni issue 2422). Trying a
   * change is a value, CompareAssignments, and stores nothing. Keeping it is a resource: a draft has a
   * URL, so a reviewer opens someone else's draft, sees what it changes and comments before it reaches
   * every design that attaches the pack.
   * A library's draft lives at "libraries/{library}/drafts/{draft}" and a rule set's at
   * "rulesets/{rule_set}/drafts/{draft}". A library's draft changes its assignments and keys, and a
   * rule set's its edge classes, group kinds and asserts. An operation of the other kind is
   * INVALID_ARGUMENT.
   * </pre>
   */
  public static final class PackDraftServiceFutureStub
      extends io.grpc.stub.AbstractFutureStub<PackDraftServiceFutureStub> {
    private PackDraftServiceFutureStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected PackDraftServiceFutureStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new PackDraftServiceFutureStub(channel, callOptions);
    }

    /**
     * <pre>
     * CreatePackDraft keeps a new draft of the pack parent names, based on the pack as it is now. The
     * caller becomes its owner. A draft_id the pack already has is ALREADY_EXISTS.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.PackDraft> createPackDraft(
        io.github.panyam.agni.v1.webapi.CreatePackDraftRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getCreatePackDraftMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.PackDraft> getPackDraft(
        io.github.panyam.agni.v1.webapi.GetPackDraftRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetPackDraftMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ListPackDrafts lists a pack's drafts by name. A draft untouched for 30 days is listed with stale
     * set. The server never deletes a draft on its own.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListPackDraftsResponse> listPackDrafts(
        io.github.panyam.agni.v1.webapi.ListPackDraftsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListPackDraftsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * UpdatePackDraft changes a draft's title or operations, as update_mask names. Each operation must
     * apply to the draft's base, or the update is INVALID_ARGUMENT and names the operation.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.PackDraft> updatePackDraft(
        io.github.panyam.agni.v1.webapi.UpdatePackDraftRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getUpdatePackDraftMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<com.google.protobuf.Empty> deletePackDraft(
        io.github.panyam.agni.v1.webapi.DeletePackDraftRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getDeletePackDraftMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * TryPackDraft reads every stored design that attaches the pack, as it is and with the draft
     * applied, and keeps what changes on the draft as last_try. It returns at once with an operation of
     * kind "try-draft", which WaitOperation follows, so closing a tab does not stop it.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Operation> tryPackDraft(
        io.github.panyam.agni.v1.webapi.TryPackDraftRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getTryPackDraftMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * CommitPackDraft writes the pack's next version as one write. When the pack moved since the
     * draft's base, the operations apply again on the new version, and one on a part someone else
     * changed stops the commit as FAILED_PRECONDITION naming the part. A linked pack is never written:
     * the response carries the pack as YAML for its repo. A committed draft is deleted.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.CommitPackDraftResponse> commitPackDraft(
        io.github.panyam.agni.v1.webapi.CommitPackDraftRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getCommitPackDraftMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * RenderPack writes a lexicon, a BOM mapping, a part list or a rule set as the project.yaml that
     * holds it, as its draft leaves it when one is named (agni issue 2692). agni config push reads that
     * file back. A symbol pack and a module have no yaml form, so they are FAILED_PRECONDITION.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.RenderedPack> renderPack(
        io.github.panyam.agni.v1.webapi.RenderPackRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getRenderPackMethod(), getCallOptions()), request);
    }
  }

  private static final int METHODID_CREATE_PACK_DRAFT = 0;
  private static final int METHODID_GET_PACK_DRAFT = 1;
  private static final int METHODID_LIST_PACK_DRAFTS = 2;
  private static final int METHODID_UPDATE_PACK_DRAFT = 3;
  private static final int METHODID_DELETE_PACK_DRAFT = 4;
  private static final int METHODID_TRY_PACK_DRAFT = 5;
  private static final int METHODID_COMMIT_PACK_DRAFT = 6;
  private static final int METHODID_RENDER_PACK = 7;

  private static final class MethodHandlers<Req, Resp> implements
      io.grpc.stub.ServerCalls.UnaryMethod<Req, Resp>,
      io.grpc.stub.ServerCalls.ServerStreamingMethod<Req, Resp>,
      io.grpc.stub.ServerCalls.ClientStreamingMethod<Req, Resp>,
      io.grpc.stub.ServerCalls.BidiStreamingMethod<Req, Resp> {
    private final AsyncService serviceImpl;
    private final int methodId;

    MethodHandlers(AsyncService serviceImpl, int methodId) {
      this.serviceImpl = serviceImpl;
      this.methodId = methodId;
    }

    @java.lang.Override
    @java.lang.SuppressWarnings("unchecked")
    public void invoke(Req request, io.grpc.stub.StreamObserver<Resp> responseObserver) {
      switch (methodId) {
        case METHODID_CREATE_PACK_DRAFT:
          serviceImpl.createPackDraft((io.github.panyam.agni.v1.webapi.CreatePackDraftRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.PackDraft>) responseObserver);
          break;
        case METHODID_GET_PACK_DRAFT:
          serviceImpl.getPackDraft((io.github.panyam.agni.v1.webapi.GetPackDraftRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.PackDraft>) responseObserver);
          break;
        case METHODID_LIST_PACK_DRAFTS:
          serviceImpl.listPackDrafts((io.github.panyam.agni.v1.webapi.ListPackDraftsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListPackDraftsResponse>) responseObserver);
          break;
        case METHODID_UPDATE_PACK_DRAFT:
          serviceImpl.updatePackDraft((io.github.panyam.agni.v1.webapi.UpdatePackDraftRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.PackDraft>) responseObserver);
          break;
        case METHODID_DELETE_PACK_DRAFT:
          serviceImpl.deletePackDraft((io.github.panyam.agni.v1.webapi.DeletePackDraftRequest) request,
              (io.grpc.stub.StreamObserver<com.google.protobuf.Empty>) responseObserver);
          break;
        case METHODID_TRY_PACK_DRAFT:
          serviceImpl.tryPackDraft((io.github.panyam.agni.v1.webapi.TryPackDraftRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Operation>) responseObserver);
          break;
        case METHODID_COMMIT_PACK_DRAFT:
          serviceImpl.commitPackDraft((io.github.panyam.agni.v1.webapi.CommitPackDraftRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.CommitPackDraftResponse>) responseObserver);
          break;
        case METHODID_RENDER_PACK:
          serviceImpl.renderPack((io.github.panyam.agni.v1.webapi.RenderPackRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RenderedPack>) responseObserver);
          break;
        default:
          throw new AssertionError();
      }
    }

    @java.lang.Override
    @java.lang.SuppressWarnings("unchecked")
    public io.grpc.stub.StreamObserver<Req> invoke(
        io.grpc.stub.StreamObserver<Resp> responseObserver) {
      switch (methodId) {
        default:
          throw new AssertionError();
      }
    }
  }

  public static final io.grpc.ServerServiceDefinition bindService(AsyncService service) {
    return io.grpc.ServerServiceDefinition.builder(getServiceDescriptor())
        .addMethod(
          getCreatePackDraftMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.CreatePackDraftRequest,
              io.github.panyam.agni.v1.webapi.PackDraft>(
                service, METHODID_CREATE_PACK_DRAFT)))
        .addMethod(
          getGetPackDraftMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetPackDraftRequest,
              io.github.panyam.agni.v1.webapi.PackDraft>(
                service, METHODID_GET_PACK_DRAFT)))
        .addMethod(
          getListPackDraftsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListPackDraftsRequest,
              io.github.panyam.agni.v1.webapi.ListPackDraftsResponse>(
                service, METHODID_LIST_PACK_DRAFTS)))
        .addMethod(
          getUpdatePackDraftMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.UpdatePackDraftRequest,
              io.github.panyam.agni.v1.webapi.PackDraft>(
                service, METHODID_UPDATE_PACK_DRAFT)))
        .addMethod(
          getDeletePackDraftMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.DeletePackDraftRequest,
              com.google.protobuf.Empty>(
                service, METHODID_DELETE_PACK_DRAFT)))
        .addMethod(
          getTryPackDraftMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.TryPackDraftRequest,
              io.github.panyam.agni.v1.webapi.Operation>(
                service, METHODID_TRY_PACK_DRAFT)))
        .addMethod(
          getCommitPackDraftMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.CommitPackDraftRequest,
              io.github.panyam.agni.v1.webapi.CommitPackDraftResponse>(
                service, METHODID_COMMIT_PACK_DRAFT)))
        .addMethod(
          getRenderPackMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.RenderPackRequest,
              io.github.panyam.agni.v1.webapi.RenderedPack>(
                service, METHODID_RENDER_PACK)))
        .build();
  }

  private static abstract class PackDraftServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoFileDescriptorSupplier, io.grpc.protobuf.ProtoServiceDescriptorSupplier {
    PackDraftServiceBaseDescriptorSupplier() {}

    @java.lang.Override
    public com.google.protobuf.Descriptors.FileDescriptor getFileDescriptor() {
      return io.github.panyam.agni.v1.webapi.DraftsProto.getDescriptor();
    }

    @java.lang.Override
    public com.google.protobuf.Descriptors.ServiceDescriptor getServiceDescriptor() {
      return getFileDescriptor().findServiceByName("PackDraftService");
    }
  }

  private static final class PackDraftServiceFileDescriptorSupplier
      extends PackDraftServiceBaseDescriptorSupplier {
    PackDraftServiceFileDescriptorSupplier() {}
  }

  private static final class PackDraftServiceMethodDescriptorSupplier
      extends PackDraftServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoMethodDescriptorSupplier {
    private final java.lang.String methodName;

    PackDraftServiceMethodDescriptorSupplier(java.lang.String methodName) {
      this.methodName = methodName;
    }

    @java.lang.Override
    public com.google.protobuf.Descriptors.MethodDescriptor getMethodDescriptor() {
      return getServiceDescriptor().findMethodByName(methodName);
    }
  }

  private static volatile io.grpc.ServiceDescriptor serviceDescriptor;

  public static io.grpc.ServiceDescriptor getServiceDescriptor() {
    io.grpc.ServiceDescriptor result = serviceDescriptor;
    if (result == null) {
      synchronized (PackDraftServiceGrpc.class) {
        result = serviceDescriptor;
        if (result == null) {
          serviceDescriptor = result = io.grpc.ServiceDescriptor.newBuilder(SERVICE_NAME)
              .setSchemaDescriptor(new PackDraftServiceFileDescriptorSupplier())
              .addMethod(getCreatePackDraftMethod())
              .addMethod(getGetPackDraftMethod())
              .addMethod(getListPackDraftsMethod())
              .addMethod(getUpdatePackDraftMethod())
              .addMethod(getDeletePackDraftMethod())
              .addMethod(getTryPackDraftMethod())
              .addMethod(getCommitPackDraftMethod())
              .addMethod(getRenderPackMethod())
              .build();
        }
      }
    }
    return result;
  }
}
