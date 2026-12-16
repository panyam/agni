package io.github.panyam.agni.v1.webapi;

import static io.grpc.MethodDescriptor.generateFullMethodName;

/**
 * <pre>
 * RuleSetGroupKindService edits a rule set's group kinds: which property makes a group, such as bus,
 * and the roles a complete one has. A list is in name order.
 * </pre>
 */
@io.grpc.stub.annotations.GrpcGenerated
public final class RuleSetGroupKindServiceGrpc {

  private RuleSetGroupKindServiceGrpc() {}

  public static final java.lang.String SERVICE_NAME = "agni.v1.webapi.RuleSetGroupKindService";

  // Static method descriptors that strictly reflect the proto.
  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest,
      io.github.panyam.agni.v1.webapi.RuleSetGroupKind> getGetRuleSetGroupKindMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetRuleSetGroupKind",
      requestType = io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.RuleSetGroupKind.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest,
      io.github.panyam.agni.v1.webapi.RuleSetGroupKind> getGetRuleSetGroupKindMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest, io.github.panyam.agni.v1.webapi.RuleSetGroupKind> getGetRuleSetGroupKindMethod;
    if ((getGetRuleSetGroupKindMethod = RuleSetGroupKindServiceGrpc.getGetRuleSetGroupKindMethod) == null) {
      synchronized (RuleSetGroupKindServiceGrpc.class) {
        if ((getGetRuleSetGroupKindMethod = RuleSetGroupKindServiceGrpc.getGetRuleSetGroupKindMethod) == null) {
          RuleSetGroupKindServiceGrpc.getGetRuleSetGroupKindMethod = getGetRuleSetGroupKindMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest, io.github.panyam.agni.v1.webapi.RuleSetGroupKind>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetRuleSetGroupKind"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.RuleSetGroupKind.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetGroupKindServiceMethodDescriptorSupplier("GetRuleSetGroupKind"))
              .build();
        }
      }
    }
    return getGetRuleSetGroupKindMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest,
      io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse> getListRuleSetGroupKindsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListRuleSetGroupKinds",
      requestType = io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest,
      io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse> getListRuleSetGroupKindsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest, io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse> getListRuleSetGroupKindsMethod;
    if ((getListRuleSetGroupKindsMethod = RuleSetGroupKindServiceGrpc.getListRuleSetGroupKindsMethod) == null) {
      synchronized (RuleSetGroupKindServiceGrpc.class) {
        if ((getListRuleSetGroupKindsMethod = RuleSetGroupKindServiceGrpc.getListRuleSetGroupKindsMethod) == null) {
          RuleSetGroupKindServiceGrpc.getListRuleSetGroupKindsMethod = getListRuleSetGroupKindsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest, io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListRuleSetGroupKinds"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetGroupKindServiceMethodDescriptorSupplier("ListRuleSetGroupKinds"))
              .build();
        }
      }
    }
    return getListRuleSetGroupKindsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest,
      io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse> getBatchGetRuleSetGroupKindsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "BatchGetRuleSetGroupKinds",
      requestType = io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest,
      io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse> getBatchGetRuleSetGroupKindsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest, io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse> getBatchGetRuleSetGroupKindsMethod;
    if ((getBatchGetRuleSetGroupKindsMethod = RuleSetGroupKindServiceGrpc.getBatchGetRuleSetGroupKindsMethod) == null) {
      synchronized (RuleSetGroupKindServiceGrpc.class) {
        if ((getBatchGetRuleSetGroupKindsMethod = RuleSetGroupKindServiceGrpc.getBatchGetRuleSetGroupKindsMethod) == null) {
          RuleSetGroupKindServiceGrpc.getBatchGetRuleSetGroupKindsMethod = getBatchGetRuleSetGroupKindsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest, io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "BatchGetRuleSetGroupKinds"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetGroupKindServiceMethodDescriptorSupplier("BatchGetRuleSetGroupKinds"))
              .build();
        }
      }
    }
    return getBatchGetRuleSetGroupKindsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateRuleSetGroupKindRequest,
      io.github.panyam.agni.v1.webapi.RuleSetGroupKind> getCreateRuleSetGroupKindMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "CreateRuleSetGroupKind",
      requestType = io.github.panyam.agni.v1.webapi.CreateRuleSetGroupKindRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.RuleSetGroupKind.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateRuleSetGroupKindRequest,
      io.github.panyam.agni.v1.webapi.RuleSetGroupKind> getCreateRuleSetGroupKindMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateRuleSetGroupKindRequest, io.github.panyam.agni.v1.webapi.RuleSetGroupKind> getCreateRuleSetGroupKindMethod;
    if ((getCreateRuleSetGroupKindMethod = RuleSetGroupKindServiceGrpc.getCreateRuleSetGroupKindMethod) == null) {
      synchronized (RuleSetGroupKindServiceGrpc.class) {
        if ((getCreateRuleSetGroupKindMethod = RuleSetGroupKindServiceGrpc.getCreateRuleSetGroupKindMethod) == null) {
          RuleSetGroupKindServiceGrpc.getCreateRuleSetGroupKindMethod = getCreateRuleSetGroupKindMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.CreateRuleSetGroupKindRequest, io.github.panyam.agni.v1.webapi.RuleSetGroupKind>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "CreateRuleSetGroupKind"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.CreateRuleSetGroupKindRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.RuleSetGroupKind.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetGroupKindServiceMethodDescriptorSupplier("CreateRuleSetGroupKind"))
              .build();
        }
      }
    }
    return getCreateRuleSetGroupKindMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateRuleSetGroupKindRequest,
      io.github.panyam.agni.v1.webapi.RuleSetGroupKind> getUpdateRuleSetGroupKindMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "UpdateRuleSetGroupKind",
      requestType = io.github.panyam.agni.v1.webapi.UpdateRuleSetGroupKindRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.RuleSetGroupKind.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateRuleSetGroupKindRequest,
      io.github.panyam.agni.v1.webapi.RuleSetGroupKind> getUpdateRuleSetGroupKindMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateRuleSetGroupKindRequest, io.github.panyam.agni.v1.webapi.RuleSetGroupKind> getUpdateRuleSetGroupKindMethod;
    if ((getUpdateRuleSetGroupKindMethod = RuleSetGroupKindServiceGrpc.getUpdateRuleSetGroupKindMethod) == null) {
      synchronized (RuleSetGroupKindServiceGrpc.class) {
        if ((getUpdateRuleSetGroupKindMethod = RuleSetGroupKindServiceGrpc.getUpdateRuleSetGroupKindMethod) == null) {
          RuleSetGroupKindServiceGrpc.getUpdateRuleSetGroupKindMethod = getUpdateRuleSetGroupKindMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.UpdateRuleSetGroupKindRequest, io.github.panyam.agni.v1.webapi.RuleSetGroupKind>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "UpdateRuleSetGroupKind"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.UpdateRuleSetGroupKindRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.RuleSetGroupKind.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetGroupKindServiceMethodDescriptorSupplier("UpdateRuleSetGroupKind"))
              .build();
        }
      }
    }
    return getUpdateRuleSetGroupKindMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest,
      com.google.protobuf.Empty> getDeleteRuleSetGroupKindMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "DeleteRuleSetGroupKind",
      requestType = io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest.class,
      responseType = com.google.protobuf.Empty.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest,
      com.google.protobuf.Empty> getDeleteRuleSetGroupKindMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest, com.google.protobuf.Empty> getDeleteRuleSetGroupKindMethod;
    if ((getDeleteRuleSetGroupKindMethod = RuleSetGroupKindServiceGrpc.getDeleteRuleSetGroupKindMethod) == null) {
      synchronized (RuleSetGroupKindServiceGrpc.class) {
        if ((getDeleteRuleSetGroupKindMethod = RuleSetGroupKindServiceGrpc.getDeleteRuleSetGroupKindMethod) == null) {
          RuleSetGroupKindServiceGrpc.getDeleteRuleSetGroupKindMethod = getDeleteRuleSetGroupKindMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest, com.google.protobuf.Empty>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "DeleteRuleSetGroupKind"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  com.google.protobuf.Empty.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetGroupKindServiceMethodDescriptorSupplier("DeleteRuleSetGroupKind"))
              .build();
        }
      }
    }
    return getDeleteRuleSetGroupKindMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetGroupKindsRequest,
      io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse> getBatchUpdateRuleSetGroupKindsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "BatchUpdateRuleSetGroupKinds",
      requestType = io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetGroupKindsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetGroupKindsRequest,
      io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse> getBatchUpdateRuleSetGroupKindsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetGroupKindsRequest, io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse> getBatchUpdateRuleSetGroupKindsMethod;
    if ((getBatchUpdateRuleSetGroupKindsMethod = RuleSetGroupKindServiceGrpc.getBatchUpdateRuleSetGroupKindsMethod) == null) {
      synchronized (RuleSetGroupKindServiceGrpc.class) {
        if ((getBatchUpdateRuleSetGroupKindsMethod = RuleSetGroupKindServiceGrpc.getBatchUpdateRuleSetGroupKindsMethod) == null) {
          RuleSetGroupKindServiceGrpc.getBatchUpdateRuleSetGroupKindsMethod = getBatchUpdateRuleSetGroupKindsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetGroupKindsRequest, io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "BatchUpdateRuleSetGroupKinds"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetGroupKindsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetGroupKindServiceMethodDescriptorSupplier("BatchUpdateRuleSetGroupKinds"))
              .build();
        }
      }
    }
    return getBatchUpdateRuleSetGroupKindsMethod;
  }

  /**
   * Creates a new async stub that supports all call types for the service
   */
  public static RuleSetGroupKindServiceStub newStub(io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<RuleSetGroupKindServiceStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<RuleSetGroupKindServiceStub>() {
        @java.lang.Override
        public RuleSetGroupKindServiceStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new RuleSetGroupKindServiceStub(channel, callOptions);
        }
      };
    return RuleSetGroupKindServiceStub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports all types of calls on the service
   */
  public static RuleSetGroupKindServiceBlockingV2Stub newBlockingV2Stub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<RuleSetGroupKindServiceBlockingV2Stub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<RuleSetGroupKindServiceBlockingV2Stub>() {
        @java.lang.Override
        public RuleSetGroupKindServiceBlockingV2Stub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new RuleSetGroupKindServiceBlockingV2Stub(channel, callOptions);
        }
      };
    return RuleSetGroupKindServiceBlockingV2Stub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports unary and streaming output calls on the service
   */
  public static RuleSetGroupKindServiceBlockingStub newBlockingStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<RuleSetGroupKindServiceBlockingStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<RuleSetGroupKindServiceBlockingStub>() {
        @java.lang.Override
        public RuleSetGroupKindServiceBlockingStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new RuleSetGroupKindServiceBlockingStub(channel, callOptions);
        }
      };
    return RuleSetGroupKindServiceBlockingStub.newStub(factory, channel);
  }

  /**
   * Creates a new ListenableFuture-style stub that supports unary calls on the service
   */
  public static RuleSetGroupKindServiceFutureStub newFutureStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<RuleSetGroupKindServiceFutureStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<RuleSetGroupKindServiceFutureStub>() {
        @java.lang.Override
        public RuleSetGroupKindServiceFutureStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new RuleSetGroupKindServiceFutureStub(channel, callOptions);
        }
      };
    return RuleSetGroupKindServiceFutureStub.newStub(factory, channel);
  }

  /**
   * <pre>
   * RuleSetGroupKindService edits a rule set's group kinds: which property makes a group, such as bus,
   * and the roles a complete one has. A list is in name order.
   * </pre>
   */
  public interface AsyncService {

    /**
     */
    default void getRuleSetGroupKind(io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetGroupKind> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetRuleSetGroupKindMethod(), responseObserver);
    }

    /**
     */
    default void listRuleSetGroupKinds(io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListRuleSetGroupKindsMethod(), responseObserver);
    }

    /**
     */
    default void batchGetRuleSetGroupKinds(io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getBatchGetRuleSetGroupKindsMethod(), responseObserver);
    }

    /**
     */
    default void createRuleSetGroupKind(io.github.panyam.agni.v1.webapi.CreateRuleSetGroupKindRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetGroupKind> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getCreateRuleSetGroupKindMethod(), responseObserver);
    }

    /**
     * <pre>
     * UpdateRuleSetGroupKind writes the fields update_mask names, each "group_kind" or
     * "group_kind.&lt;field&gt;".
     * </pre>
     */
    default void updateRuleSetGroupKind(io.github.panyam.agni.v1.webapi.UpdateRuleSetGroupKindRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetGroupKind> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getUpdateRuleSetGroupKindMethod(), responseObserver);
    }

    /**
     * <pre>
     * DeleteRuleSetGroupKind removes a group kind, in the draft. An assert or another kind's link that
     * still names it makes the write INVALID_ARGUMENT.
     * </pre>
     */
    default void deleteRuleSetGroupKind(io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getDeleteRuleSetGroupKindMethod(), responseObserver);
    }

    /**
     */
    default void batchUpdateRuleSetGroupKinds(io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetGroupKindsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getBatchUpdateRuleSetGroupKindsMethod(), responseObserver);
    }
  }

  /**
   * Base class for the server implementation of the service RuleSetGroupKindService.
   * <pre>
   * RuleSetGroupKindService edits a rule set's group kinds: which property makes a group, such as bus,
   * and the roles a complete one has. A list is in name order.
   * </pre>
   */
  public static abstract class RuleSetGroupKindServiceImplBase
      implements io.grpc.BindableService, AsyncService {

    @java.lang.Override public final io.grpc.ServerServiceDefinition bindService() {
      return RuleSetGroupKindServiceGrpc.bindService(this);
    }
  }

  /**
   * A stub to allow clients to do asynchronous rpc calls to service RuleSetGroupKindService.
   * <pre>
   * RuleSetGroupKindService edits a rule set's group kinds: which property makes a group, such as bus,
   * and the roles a complete one has. A list is in name order.
   * </pre>
   */
  public static final class RuleSetGroupKindServiceStub
      extends io.grpc.stub.AbstractAsyncStub<RuleSetGroupKindServiceStub> {
    private RuleSetGroupKindServiceStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected RuleSetGroupKindServiceStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new RuleSetGroupKindServiceStub(channel, callOptions);
    }

    /**
     */
    public void getRuleSetGroupKind(io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetGroupKind> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetRuleSetGroupKindMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void listRuleSetGroupKinds(io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListRuleSetGroupKindsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void batchGetRuleSetGroupKinds(io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getBatchGetRuleSetGroupKindsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void createRuleSetGroupKind(io.github.panyam.agni.v1.webapi.CreateRuleSetGroupKindRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetGroupKind> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getCreateRuleSetGroupKindMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * UpdateRuleSetGroupKind writes the fields update_mask names, each "group_kind" or
     * "group_kind.&lt;field&gt;".
     * </pre>
     */
    public void updateRuleSetGroupKind(io.github.panyam.agni.v1.webapi.UpdateRuleSetGroupKindRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetGroupKind> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getUpdateRuleSetGroupKindMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * DeleteRuleSetGroupKind removes a group kind, in the draft. An assert or another kind's link that
     * still names it makes the write INVALID_ARGUMENT.
     * </pre>
     */
    public void deleteRuleSetGroupKind(io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getDeleteRuleSetGroupKindMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void batchUpdateRuleSetGroupKinds(io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetGroupKindsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getBatchUpdateRuleSetGroupKindsMethod(), getCallOptions()), request, responseObserver);
    }
  }

  /**
   * A stub to allow clients to do synchronous rpc calls to service RuleSetGroupKindService.
   * <pre>
   * RuleSetGroupKindService edits a rule set's group kinds: which property makes a group, such as bus,
   * and the roles a complete one has. A list is in name order.
   * </pre>
   */
  public static final class RuleSetGroupKindServiceBlockingV2Stub
      extends io.grpc.stub.AbstractBlockingStub<RuleSetGroupKindServiceBlockingV2Stub> {
    private RuleSetGroupKindServiceBlockingV2Stub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected RuleSetGroupKindServiceBlockingV2Stub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new RuleSetGroupKindServiceBlockingV2Stub(channel, callOptions);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.RuleSetGroupKind getRuleSetGroupKind(io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetRuleSetGroupKindMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse listRuleSetGroupKinds(io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListRuleSetGroupKindsMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse batchGetRuleSetGroupKinds(io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getBatchGetRuleSetGroupKindsMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.RuleSetGroupKind createRuleSetGroupKind(io.github.panyam.agni.v1.webapi.CreateRuleSetGroupKindRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getCreateRuleSetGroupKindMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateRuleSetGroupKind writes the fields update_mask names, each "group_kind" or
     * "group_kind.&lt;field&gt;".
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RuleSetGroupKind updateRuleSetGroupKind(io.github.panyam.agni.v1.webapi.UpdateRuleSetGroupKindRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getUpdateRuleSetGroupKindMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteRuleSetGroupKind removes a group kind, in the draft. An assert or another kind's link that
     * still names it makes the write INVALID_ARGUMENT.
     * </pre>
     */
    public com.google.protobuf.Empty deleteRuleSetGroupKind(io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getDeleteRuleSetGroupKindMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse batchUpdateRuleSetGroupKinds(io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetGroupKindsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getBatchUpdateRuleSetGroupKindsMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do limited synchronous rpc calls to service RuleSetGroupKindService.
   * <pre>
   * RuleSetGroupKindService edits a rule set's group kinds: which property makes a group, such as bus,
   * and the roles a complete one has. A list is in name order.
   * </pre>
   */
  public static final class RuleSetGroupKindServiceBlockingStub
      extends io.grpc.stub.AbstractBlockingStub<RuleSetGroupKindServiceBlockingStub> {
    private RuleSetGroupKindServiceBlockingStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected RuleSetGroupKindServiceBlockingStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new RuleSetGroupKindServiceBlockingStub(channel, callOptions);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.RuleSetGroupKind getRuleSetGroupKind(io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetRuleSetGroupKindMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse listRuleSetGroupKinds(io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListRuleSetGroupKindsMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse batchGetRuleSetGroupKinds(io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getBatchGetRuleSetGroupKindsMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.RuleSetGroupKind createRuleSetGroupKind(io.github.panyam.agni.v1.webapi.CreateRuleSetGroupKindRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getCreateRuleSetGroupKindMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateRuleSetGroupKind writes the fields update_mask names, each "group_kind" or
     * "group_kind.&lt;field&gt;".
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RuleSetGroupKind updateRuleSetGroupKind(io.github.panyam.agni.v1.webapi.UpdateRuleSetGroupKindRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getUpdateRuleSetGroupKindMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteRuleSetGroupKind removes a group kind, in the draft. An assert or another kind's link that
     * still names it makes the write INVALID_ARGUMENT.
     * </pre>
     */
    public com.google.protobuf.Empty deleteRuleSetGroupKind(io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getDeleteRuleSetGroupKindMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse batchUpdateRuleSetGroupKinds(io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetGroupKindsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getBatchUpdateRuleSetGroupKindsMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do ListenableFuture-style rpc calls to service RuleSetGroupKindService.
   * <pre>
   * RuleSetGroupKindService edits a rule set's group kinds: which property makes a group, such as bus,
   * and the roles a complete one has. A list is in name order.
   * </pre>
   */
  public static final class RuleSetGroupKindServiceFutureStub
      extends io.grpc.stub.AbstractFutureStub<RuleSetGroupKindServiceFutureStub> {
    private RuleSetGroupKindServiceFutureStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected RuleSetGroupKindServiceFutureStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new RuleSetGroupKindServiceFutureStub(channel, callOptions);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.RuleSetGroupKind> getRuleSetGroupKind(
        io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetRuleSetGroupKindMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse> listRuleSetGroupKinds(
        io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListRuleSetGroupKindsMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse> batchGetRuleSetGroupKinds(
        io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getBatchGetRuleSetGroupKindsMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.RuleSetGroupKind> createRuleSetGroupKind(
        io.github.panyam.agni.v1.webapi.CreateRuleSetGroupKindRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getCreateRuleSetGroupKindMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * UpdateRuleSetGroupKind writes the fields update_mask names, each "group_kind" or
     * "group_kind.&lt;field&gt;".
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.RuleSetGroupKind> updateRuleSetGroupKind(
        io.github.panyam.agni.v1.webapi.UpdateRuleSetGroupKindRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getUpdateRuleSetGroupKindMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * DeleteRuleSetGroupKind removes a group kind, in the draft. An assert or another kind's link that
     * still names it makes the write INVALID_ARGUMENT.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<com.google.protobuf.Empty> deleteRuleSetGroupKind(
        io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getDeleteRuleSetGroupKindMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse> batchUpdateRuleSetGroupKinds(
        io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetGroupKindsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getBatchUpdateRuleSetGroupKindsMethod(), getCallOptions()), request);
    }
  }

  private static final int METHODID_GET_RULE_SET_GROUP_KIND = 0;
  private static final int METHODID_LIST_RULE_SET_GROUP_KINDS = 1;
  private static final int METHODID_BATCH_GET_RULE_SET_GROUP_KINDS = 2;
  private static final int METHODID_CREATE_RULE_SET_GROUP_KIND = 3;
  private static final int METHODID_UPDATE_RULE_SET_GROUP_KIND = 4;
  private static final int METHODID_DELETE_RULE_SET_GROUP_KIND = 5;
  private static final int METHODID_BATCH_UPDATE_RULE_SET_GROUP_KINDS = 6;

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
        case METHODID_GET_RULE_SET_GROUP_KIND:
          serviceImpl.getRuleSetGroupKind((io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetGroupKind>) responseObserver);
          break;
        case METHODID_LIST_RULE_SET_GROUP_KINDS:
          serviceImpl.listRuleSetGroupKinds((io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse>) responseObserver);
          break;
        case METHODID_BATCH_GET_RULE_SET_GROUP_KINDS:
          serviceImpl.batchGetRuleSetGroupKinds((io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse>) responseObserver);
          break;
        case METHODID_CREATE_RULE_SET_GROUP_KIND:
          serviceImpl.createRuleSetGroupKind((io.github.panyam.agni.v1.webapi.CreateRuleSetGroupKindRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetGroupKind>) responseObserver);
          break;
        case METHODID_UPDATE_RULE_SET_GROUP_KIND:
          serviceImpl.updateRuleSetGroupKind((io.github.panyam.agni.v1.webapi.UpdateRuleSetGroupKindRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetGroupKind>) responseObserver);
          break;
        case METHODID_DELETE_RULE_SET_GROUP_KIND:
          serviceImpl.deleteRuleSetGroupKind((io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest) request,
              (io.grpc.stub.StreamObserver<com.google.protobuf.Empty>) responseObserver);
          break;
        case METHODID_BATCH_UPDATE_RULE_SET_GROUP_KINDS:
          serviceImpl.batchUpdateRuleSetGroupKinds((io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetGroupKindsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse>) responseObserver);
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
          getGetRuleSetGroupKindMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest,
              io.github.panyam.agni.v1.webapi.RuleSetGroupKind>(
                service, METHODID_GET_RULE_SET_GROUP_KIND)))
        .addMethod(
          getListRuleSetGroupKindsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest,
              io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse>(
                service, METHODID_LIST_RULE_SET_GROUP_KINDS)))
        .addMethod(
          getBatchGetRuleSetGroupKindsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest,
              io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse>(
                service, METHODID_BATCH_GET_RULE_SET_GROUP_KINDS)))
        .addMethod(
          getCreateRuleSetGroupKindMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.CreateRuleSetGroupKindRequest,
              io.github.panyam.agni.v1.webapi.RuleSetGroupKind>(
                service, METHODID_CREATE_RULE_SET_GROUP_KIND)))
        .addMethod(
          getUpdateRuleSetGroupKindMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.UpdateRuleSetGroupKindRequest,
              io.github.panyam.agni.v1.webapi.RuleSetGroupKind>(
                service, METHODID_UPDATE_RULE_SET_GROUP_KIND)))
        .addMethod(
          getDeleteRuleSetGroupKindMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest,
              com.google.protobuf.Empty>(
                service, METHODID_DELETE_RULE_SET_GROUP_KIND)))
        .addMethod(
          getBatchUpdateRuleSetGroupKindsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetGroupKindsRequest,
              io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse>(
                service, METHODID_BATCH_UPDATE_RULE_SET_GROUP_KINDS)))
        .build();
  }

  private static abstract class RuleSetGroupKindServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoFileDescriptorSupplier, io.grpc.protobuf.ProtoServiceDescriptorSupplier {
    RuleSetGroupKindServiceBaseDescriptorSupplier() {}

    @java.lang.Override
    public com.google.protobuf.Descriptors.FileDescriptor getFileDescriptor() {
      return io.github.panyam.agni.v1.webapi.RuleSetSectionsProto.getDescriptor();
    }

    @java.lang.Override
    public com.google.protobuf.Descriptors.ServiceDescriptor getServiceDescriptor() {
      return getFileDescriptor().findServiceByName("RuleSetGroupKindService");
    }
  }

  private static final class RuleSetGroupKindServiceFileDescriptorSupplier
      extends RuleSetGroupKindServiceBaseDescriptorSupplier {
    RuleSetGroupKindServiceFileDescriptorSupplier() {}
  }

  private static final class RuleSetGroupKindServiceMethodDescriptorSupplier
      extends RuleSetGroupKindServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoMethodDescriptorSupplier {
    private final java.lang.String methodName;

    RuleSetGroupKindServiceMethodDescriptorSupplier(java.lang.String methodName) {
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
      synchronized (RuleSetGroupKindServiceGrpc.class) {
        result = serviceDescriptor;
        if (result == null) {
          serviceDescriptor = result = io.grpc.ServiceDescriptor.newBuilder(SERVICE_NAME)
              .setSchemaDescriptor(new RuleSetGroupKindServiceFileDescriptorSupplier())
              .addMethod(getGetRuleSetGroupKindMethod())
              .addMethod(getListRuleSetGroupKindsMethod())
              .addMethod(getBatchGetRuleSetGroupKindsMethod())
              .addMethod(getCreateRuleSetGroupKindMethod())
              .addMethod(getUpdateRuleSetGroupKindMethod())
              .addMethod(getDeleteRuleSetGroupKindMethod())
              .addMethod(getBatchUpdateRuleSetGroupKindsMethod())
              .build();
        }
      }
    }
    return result;
  }
}
