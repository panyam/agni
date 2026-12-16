package io.github.panyam.agni.v1.webapi;

import static io.grpc.MethodDescriptor.generateFullMethodName;

/**
 * <pre>
 * RuleSetAssertService edits a rule set's asserts: a shipped template applied to a group kind. A list
 * keeps the rule set's own order, and a new assert goes at the end.
 * </pre>
 */
@io.grpc.stub.annotations.GrpcGenerated
public final class RuleSetAssertServiceGrpc {

  private RuleSetAssertServiceGrpc() {}

  public static final java.lang.String SERVICE_NAME = "agni.v1.webapi.RuleSetAssertService";

  // Static method descriptors that strictly reflect the proto.
  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest,
      io.github.panyam.agni.v1.webapi.RuleSetAssert> getGetRuleSetAssertMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetRuleSetAssert",
      requestType = io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.RuleSetAssert.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest,
      io.github.panyam.agni.v1.webapi.RuleSetAssert> getGetRuleSetAssertMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest, io.github.panyam.agni.v1.webapi.RuleSetAssert> getGetRuleSetAssertMethod;
    if ((getGetRuleSetAssertMethod = RuleSetAssertServiceGrpc.getGetRuleSetAssertMethod) == null) {
      synchronized (RuleSetAssertServiceGrpc.class) {
        if ((getGetRuleSetAssertMethod = RuleSetAssertServiceGrpc.getGetRuleSetAssertMethod) == null) {
          RuleSetAssertServiceGrpc.getGetRuleSetAssertMethod = getGetRuleSetAssertMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest, io.github.panyam.agni.v1.webapi.RuleSetAssert>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetRuleSetAssert"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.RuleSetAssert.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetAssertServiceMethodDescriptorSupplier("GetRuleSetAssert"))
              .build();
        }
      }
    }
    return getGetRuleSetAssertMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest,
      io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse> getListRuleSetAssertsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListRuleSetAsserts",
      requestType = io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest,
      io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse> getListRuleSetAssertsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest, io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse> getListRuleSetAssertsMethod;
    if ((getListRuleSetAssertsMethod = RuleSetAssertServiceGrpc.getListRuleSetAssertsMethod) == null) {
      synchronized (RuleSetAssertServiceGrpc.class) {
        if ((getListRuleSetAssertsMethod = RuleSetAssertServiceGrpc.getListRuleSetAssertsMethod) == null) {
          RuleSetAssertServiceGrpc.getListRuleSetAssertsMethod = getListRuleSetAssertsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest, io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListRuleSetAsserts"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetAssertServiceMethodDescriptorSupplier("ListRuleSetAsserts"))
              .build();
        }
      }
    }
    return getListRuleSetAssertsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest,
      io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse> getBatchGetRuleSetAssertsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "BatchGetRuleSetAsserts",
      requestType = io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest,
      io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse> getBatchGetRuleSetAssertsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest, io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse> getBatchGetRuleSetAssertsMethod;
    if ((getBatchGetRuleSetAssertsMethod = RuleSetAssertServiceGrpc.getBatchGetRuleSetAssertsMethod) == null) {
      synchronized (RuleSetAssertServiceGrpc.class) {
        if ((getBatchGetRuleSetAssertsMethod = RuleSetAssertServiceGrpc.getBatchGetRuleSetAssertsMethod) == null) {
          RuleSetAssertServiceGrpc.getBatchGetRuleSetAssertsMethod = getBatchGetRuleSetAssertsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest, io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "BatchGetRuleSetAsserts"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetAssertServiceMethodDescriptorSupplier("BatchGetRuleSetAsserts"))
              .build();
        }
      }
    }
    return getBatchGetRuleSetAssertsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateRuleSetAssertRequest,
      io.github.panyam.agni.v1.webapi.RuleSetAssert> getCreateRuleSetAssertMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "CreateRuleSetAssert",
      requestType = io.github.panyam.agni.v1.webapi.CreateRuleSetAssertRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.RuleSetAssert.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateRuleSetAssertRequest,
      io.github.panyam.agni.v1.webapi.RuleSetAssert> getCreateRuleSetAssertMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateRuleSetAssertRequest, io.github.panyam.agni.v1.webapi.RuleSetAssert> getCreateRuleSetAssertMethod;
    if ((getCreateRuleSetAssertMethod = RuleSetAssertServiceGrpc.getCreateRuleSetAssertMethod) == null) {
      synchronized (RuleSetAssertServiceGrpc.class) {
        if ((getCreateRuleSetAssertMethod = RuleSetAssertServiceGrpc.getCreateRuleSetAssertMethod) == null) {
          RuleSetAssertServiceGrpc.getCreateRuleSetAssertMethod = getCreateRuleSetAssertMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.CreateRuleSetAssertRequest, io.github.panyam.agni.v1.webapi.RuleSetAssert>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "CreateRuleSetAssert"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.CreateRuleSetAssertRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.RuleSetAssert.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetAssertServiceMethodDescriptorSupplier("CreateRuleSetAssert"))
              .build();
        }
      }
    }
    return getCreateRuleSetAssertMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateRuleSetAssertRequest,
      io.github.panyam.agni.v1.webapi.RuleSetAssert> getUpdateRuleSetAssertMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "UpdateRuleSetAssert",
      requestType = io.github.panyam.agni.v1.webapi.UpdateRuleSetAssertRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.RuleSetAssert.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateRuleSetAssertRequest,
      io.github.panyam.agni.v1.webapi.RuleSetAssert> getUpdateRuleSetAssertMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateRuleSetAssertRequest, io.github.panyam.agni.v1.webapi.RuleSetAssert> getUpdateRuleSetAssertMethod;
    if ((getUpdateRuleSetAssertMethod = RuleSetAssertServiceGrpc.getUpdateRuleSetAssertMethod) == null) {
      synchronized (RuleSetAssertServiceGrpc.class) {
        if ((getUpdateRuleSetAssertMethod = RuleSetAssertServiceGrpc.getUpdateRuleSetAssertMethod) == null) {
          RuleSetAssertServiceGrpc.getUpdateRuleSetAssertMethod = getUpdateRuleSetAssertMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.UpdateRuleSetAssertRequest, io.github.panyam.agni.v1.webapi.RuleSetAssert>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "UpdateRuleSetAssert"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.UpdateRuleSetAssertRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.RuleSetAssert.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetAssertServiceMethodDescriptorSupplier("UpdateRuleSetAssert"))
              .build();
        }
      }
    }
    return getUpdateRuleSetAssertMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest,
      com.google.protobuf.Empty> getDeleteRuleSetAssertMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "DeleteRuleSetAssert",
      requestType = io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest.class,
      responseType = com.google.protobuf.Empty.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest,
      com.google.protobuf.Empty> getDeleteRuleSetAssertMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest, com.google.protobuf.Empty> getDeleteRuleSetAssertMethod;
    if ((getDeleteRuleSetAssertMethod = RuleSetAssertServiceGrpc.getDeleteRuleSetAssertMethod) == null) {
      synchronized (RuleSetAssertServiceGrpc.class) {
        if ((getDeleteRuleSetAssertMethod = RuleSetAssertServiceGrpc.getDeleteRuleSetAssertMethod) == null) {
          RuleSetAssertServiceGrpc.getDeleteRuleSetAssertMethod = getDeleteRuleSetAssertMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest, com.google.protobuf.Empty>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "DeleteRuleSetAssert"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  com.google.protobuf.Empty.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetAssertServiceMethodDescriptorSupplier("DeleteRuleSetAssert"))
              .build();
        }
      }
    }
    return getDeleteRuleSetAssertMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetAssertsRequest,
      io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse> getBatchUpdateRuleSetAssertsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "BatchUpdateRuleSetAsserts",
      requestType = io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetAssertsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetAssertsRequest,
      io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse> getBatchUpdateRuleSetAssertsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetAssertsRequest, io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse> getBatchUpdateRuleSetAssertsMethod;
    if ((getBatchUpdateRuleSetAssertsMethod = RuleSetAssertServiceGrpc.getBatchUpdateRuleSetAssertsMethod) == null) {
      synchronized (RuleSetAssertServiceGrpc.class) {
        if ((getBatchUpdateRuleSetAssertsMethod = RuleSetAssertServiceGrpc.getBatchUpdateRuleSetAssertsMethod) == null) {
          RuleSetAssertServiceGrpc.getBatchUpdateRuleSetAssertsMethod = getBatchUpdateRuleSetAssertsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetAssertsRequest, io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "BatchUpdateRuleSetAsserts"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetAssertsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetAssertServiceMethodDescriptorSupplier("BatchUpdateRuleSetAsserts"))
              .build();
        }
      }
    }
    return getBatchUpdateRuleSetAssertsMethod;
  }

  /**
   * Creates a new async stub that supports all call types for the service
   */
  public static RuleSetAssertServiceStub newStub(io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<RuleSetAssertServiceStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<RuleSetAssertServiceStub>() {
        @java.lang.Override
        public RuleSetAssertServiceStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new RuleSetAssertServiceStub(channel, callOptions);
        }
      };
    return RuleSetAssertServiceStub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports all types of calls on the service
   */
  public static RuleSetAssertServiceBlockingV2Stub newBlockingV2Stub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<RuleSetAssertServiceBlockingV2Stub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<RuleSetAssertServiceBlockingV2Stub>() {
        @java.lang.Override
        public RuleSetAssertServiceBlockingV2Stub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new RuleSetAssertServiceBlockingV2Stub(channel, callOptions);
        }
      };
    return RuleSetAssertServiceBlockingV2Stub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports unary and streaming output calls on the service
   */
  public static RuleSetAssertServiceBlockingStub newBlockingStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<RuleSetAssertServiceBlockingStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<RuleSetAssertServiceBlockingStub>() {
        @java.lang.Override
        public RuleSetAssertServiceBlockingStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new RuleSetAssertServiceBlockingStub(channel, callOptions);
        }
      };
    return RuleSetAssertServiceBlockingStub.newStub(factory, channel);
  }

  /**
   * Creates a new ListenableFuture-style stub that supports unary calls on the service
   */
  public static RuleSetAssertServiceFutureStub newFutureStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<RuleSetAssertServiceFutureStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<RuleSetAssertServiceFutureStub>() {
        @java.lang.Override
        public RuleSetAssertServiceFutureStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new RuleSetAssertServiceFutureStub(channel, callOptions);
        }
      };
    return RuleSetAssertServiceFutureStub.newStub(factory, channel);
  }

  /**
   * <pre>
   * RuleSetAssertService edits a rule set's asserts: a shipped template applied to a group kind. A list
   * keeps the rule set's own order, and a new assert goes at the end.
   * </pre>
   */
  public interface AsyncService {

    /**
     */
    default void getRuleSetAssert(io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetAssert> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetRuleSetAssertMethod(), responseObserver);
    }

    /**
     */
    default void listRuleSetAsserts(io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListRuleSetAssertsMethod(), responseObserver);
    }

    /**
     */
    default void batchGetRuleSetAsserts(io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getBatchGetRuleSetAssertsMethod(), responseObserver);
    }

    /**
     * <pre>
     * CreateRuleSetAssert adds an assert at the end, in the draft. assert_id is its name; the
     * assertion's own name may be empty, or must equal it.
     * </pre>
     */
    default void createRuleSetAssert(io.github.panyam.agni.v1.webapi.CreateRuleSetAssertRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetAssert> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getCreateRuleSetAssertMethod(), responseObserver);
    }

    /**
     * <pre>
     * UpdateRuleSetAssert writes the fields update_mask names, each "assertion" or "assertion.&lt;field&gt;",
     * keeping the assert's place.
     * </pre>
     */
    default void updateRuleSetAssert(io.github.panyam.agni.v1.webapi.UpdateRuleSetAssertRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetAssert> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getUpdateRuleSetAssertMethod(), responseObserver);
    }

    /**
     */
    default void deleteRuleSetAssert(io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getDeleteRuleSetAssertMethod(), responseObserver);
    }

    /**
     */
    default void batchUpdateRuleSetAsserts(io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetAssertsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getBatchUpdateRuleSetAssertsMethod(), responseObserver);
    }
  }

  /**
   * Base class for the server implementation of the service RuleSetAssertService.
   * <pre>
   * RuleSetAssertService edits a rule set's asserts: a shipped template applied to a group kind. A list
   * keeps the rule set's own order, and a new assert goes at the end.
   * </pre>
   */
  public static abstract class RuleSetAssertServiceImplBase
      implements io.grpc.BindableService, AsyncService {

    @java.lang.Override public final io.grpc.ServerServiceDefinition bindService() {
      return RuleSetAssertServiceGrpc.bindService(this);
    }
  }

  /**
   * A stub to allow clients to do asynchronous rpc calls to service RuleSetAssertService.
   * <pre>
   * RuleSetAssertService edits a rule set's asserts: a shipped template applied to a group kind. A list
   * keeps the rule set's own order, and a new assert goes at the end.
   * </pre>
   */
  public static final class RuleSetAssertServiceStub
      extends io.grpc.stub.AbstractAsyncStub<RuleSetAssertServiceStub> {
    private RuleSetAssertServiceStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected RuleSetAssertServiceStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new RuleSetAssertServiceStub(channel, callOptions);
    }

    /**
     */
    public void getRuleSetAssert(io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetAssert> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetRuleSetAssertMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void listRuleSetAsserts(io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListRuleSetAssertsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void batchGetRuleSetAsserts(io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getBatchGetRuleSetAssertsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * CreateRuleSetAssert adds an assert at the end, in the draft. assert_id is its name; the
     * assertion's own name may be empty, or must equal it.
     * </pre>
     */
    public void createRuleSetAssert(io.github.panyam.agni.v1.webapi.CreateRuleSetAssertRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetAssert> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getCreateRuleSetAssertMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * UpdateRuleSetAssert writes the fields update_mask names, each "assertion" or "assertion.&lt;field&gt;",
     * keeping the assert's place.
     * </pre>
     */
    public void updateRuleSetAssert(io.github.panyam.agni.v1.webapi.UpdateRuleSetAssertRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetAssert> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getUpdateRuleSetAssertMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void deleteRuleSetAssert(io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getDeleteRuleSetAssertMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void batchUpdateRuleSetAsserts(io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetAssertsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getBatchUpdateRuleSetAssertsMethod(), getCallOptions()), request, responseObserver);
    }
  }

  /**
   * A stub to allow clients to do synchronous rpc calls to service RuleSetAssertService.
   * <pre>
   * RuleSetAssertService edits a rule set's asserts: a shipped template applied to a group kind. A list
   * keeps the rule set's own order, and a new assert goes at the end.
   * </pre>
   */
  public static final class RuleSetAssertServiceBlockingV2Stub
      extends io.grpc.stub.AbstractBlockingStub<RuleSetAssertServiceBlockingV2Stub> {
    private RuleSetAssertServiceBlockingV2Stub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected RuleSetAssertServiceBlockingV2Stub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new RuleSetAssertServiceBlockingV2Stub(channel, callOptions);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.RuleSetAssert getRuleSetAssert(io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetRuleSetAssertMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse listRuleSetAsserts(io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListRuleSetAssertsMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse batchGetRuleSetAsserts(io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getBatchGetRuleSetAssertsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * CreateRuleSetAssert adds an assert at the end, in the draft. assert_id is its name; the
     * assertion's own name may be empty, or must equal it.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RuleSetAssert createRuleSetAssert(io.github.panyam.agni.v1.webapi.CreateRuleSetAssertRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getCreateRuleSetAssertMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateRuleSetAssert writes the fields update_mask names, each "assertion" or "assertion.&lt;field&gt;",
     * keeping the assert's place.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RuleSetAssert updateRuleSetAssert(io.github.panyam.agni.v1.webapi.UpdateRuleSetAssertRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getUpdateRuleSetAssertMethod(), getCallOptions(), request);
    }

    /**
     */
    public com.google.protobuf.Empty deleteRuleSetAssert(io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getDeleteRuleSetAssertMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse batchUpdateRuleSetAsserts(io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetAssertsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getBatchUpdateRuleSetAssertsMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do limited synchronous rpc calls to service RuleSetAssertService.
   * <pre>
   * RuleSetAssertService edits a rule set's asserts: a shipped template applied to a group kind. A list
   * keeps the rule set's own order, and a new assert goes at the end.
   * </pre>
   */
  public static final class RuleSetAssertServiceBlockingStub
      extends io.grpc.stub.AbstractBlockingStub<RuleSetAssertServiceBlockingStub> {
    private RuleSetAssertServiceBlockingStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected RuleSetAssertServiceBlockingStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new RuleSetAssertServiceBlockingStub(channel, callOptions);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.RuleSetAssert getRuleSetAssert(io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetRuleSetAssertMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse listRuleSetAsserts(io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListRuleSetAssertsMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse batchGetRuleSetAsserts(io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getBatchGetRuleSetAssertsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * CreateRuleSetAssert adds an assert at the end, in the draft. assert_id is its name; the
     * assertion's own name may be empty, or must equal it.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RuleSetAssert createRuleSetAssert(io.github.panyam.agni.v1.webapi.CreateRuleSetAssertRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getCreateRuleSetAssertMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateRuleSetAssert writes the fields update_mask names, each "assertion" or "assertion.&lt;field&gt;",
     * keeping the assert's place.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RuleSetAssert updateRuleSetAssert(io.github.panyam.agni.v1.webapi.UpdateRuleSetAssertRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getUpdateRuleSetAssertMethod(), getCallOptions(), request);
    }

    /**
     */
    public com.google.protobuf.Empty deleteRuleSetAssert(io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getDeleteRuleSetAssertMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse batchUpdateRuleSetAsserts(io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetAssertsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getBatchUpdateRuleSetAssertsMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do ListenableFuture-style rpc calls to service RuleSetAssertService.
   * <pre>
   * RuleSetAssertService edits a rule set's asserts: a shipped template applied to a group kind. A list
   * keeps the rule set's own order, and a new assert goes at the end.
   * </pre>
   */
  public static final class RuleSetAssertServiceFutureStub
      extends io.grpc.stub.AbstractFutureStub<RuleSetAssertServiceFutureStub> {
    private RuleSetAssertServiceFutureStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected RuleSetAssertServiceFutureStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new RuleSetAssertServiceFutureStub(channel, callOptions);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.RuleSetAssert> getRuleSetAssert(
        io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetRuleSetAssertMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse> listRuleSetAsserts(
        io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListRuleSetAssertsMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse> batchGetRuleSetAsserts(
        io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getBatchGetRuleSetAssertsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * CreateRuleSetAssert adds an assert at the end, in the draft. assert_id is its name; the
     * assertion's own name may be empty, or must equal it.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.RuleSetAssert> createRuleSetAssert(
        io.github.panyam.agni.v1.webapi.CreateRuleSetAssertRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getCreateRuleSetAssertMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * UpdateRuleSetAssert writes the fields update_mask names, each "assertion" or "assertion.&lt;field&gt;",
     * keeping the assert's place.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.RuleSetAssert> updateRuleSetAssert(
        io.github.panyam.agni.v1.webapi.UpdateRuleSetAssertRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getUpdateRuleSetAssertMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<com.google.protobuf.Empty> deleteRuleSetAssert(
        io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getDeleteRuleSetAssertMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse> batchUpdateRuleSetAsserts(
        io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetAssertsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getBatchUpdateRuleSetAssertsMethod(), getCallOptions()), request);
    }
  }

  private static final int METHODID_GET_RULE_SET_ASSERT = 0;
  private static final int METHODID_LIST_RULE_SET_ASSERTS = 1;
  private static final int METHODID_BATCH_GET_RULE_SET_ASSERTS = 2;
  private static final int METHODID_CREATE_RULE_SET_ASSERT = 3;
  private static final int METHODID_UPDATE_RULE_SET_ASSERT = 4;
  private static final int METHODID_DELETE_RULE_SET_ASSERT = 5;
  private static final int METHODID_BATCH_UPDATE_RULE_SET_ASSERTS = 6;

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
        case METHODID_GET_RULE_SET_ASSERT:
          serviceImpl.getRuleSetAssert((io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetAssert>) responseObserver);
          break;
        case METHODID_LIST_RULE_SET_ASSERTS:
          serviceImpl.listRuleSetAsserts((io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse>) responseObserver);
          break;
        case METHODID_BATCH_GET_RULE_SET_ASSERTS:
          serviceImpl.batchGetRuleSetAsserts((io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse>) responseObserver);
          break;
        case METHODID_CREATE_RULE_SET_ASSERT:
          serviceImpl.createRuleSetAssert((io.github.panyam.agni.v1.webapi.CreateRuleSetAssertRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetAssert>) responseObserver);
          break;
        case METHODID_UPDATE_RULE_SET_ASSERT:
          serviceImpl.updateRuleSetAssert((io.github.panyam.agni.v1.webapi.UpdateRuleSetAssertRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetAssert>) responseObserver);
          break;
        case METHODID_DELETE_RULE_SET_ASSERT:
          serviceImpl.deleteRuleSetAssert((io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest) request,
              (io.grpc.stub.StreamObserver<com.google.protobuf.Empty>) responseObserver);
          break;
        case METHODID_BATCH_UPDATE_RULE_SET_ASSERTS:
          serviceImpl.batchUpdateRuleSetAsserts((io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetAssertsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse>) responseObserver);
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
          getGetRuleSetAssertMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest,
              io.github.panyam.agni.v1.webapi.RuleSetAssert>(
                service, METHODID_GET_RULE_SET_ASSERT)))
        .addMethod(
          getListRuleSetAssertsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest,
              io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse>(
                service, METHODID_LIST_RULE_SET_ASSERTS)))
        .addMethod(
          getBatchGetRuleSetAssertsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest,
              io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse>(
                service, METHODID_BATCH_GET_RULE_SET_ASSERTS)))
        .addMethod(
          getCreateRuleSetAssertMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.CreateRuleSetAssertRequest,
              io.github.panyam.agni.v1.webapi.RuleSetAssert>(
                service, METHODID_CREATE_RULE_SET_ASSERT)))
        .addMethod(
          getUpdateRuleSetAssertMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.UpdateRuleSetAssertRequest,
              io.github.panyam.agni.v1.webapi.RuleSetAssert>(
                service, METHODID_UPDATE_RULE_SET_ASSERT)))
        .addMethod(
          getDeleteRuleSetAssertMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest,
              com.google.protobuf.Empty>(
                service, METHODID_DELETE_RULE_SET_ASSERT)))
        .addMethod(
          getBatchUpdateRuleSetAssertsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetAssertsRequest,
              io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse>(
                service, METHODID_BATCH_UPDATE_RULE_SET_ASSERTS)))
        .build();
  }

  private static abstract class RuleSetAssertServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoFileDescriptorSupplier, io.grpc.protobuf.ProtoServiceDescriptorSupplier {
    RuleSetAssertServiceBaseDescriptorSupplier() {}

    @java.lang.Override
    public com.google.protobuf.Descriptors.FileDescriptor getFileDescriptor() {
      return io.github.panyam.agni.v1.webapi.RuleSetSectionsProto.getDescriptor();
    }

    @java.lang.Override
    public com.google.protobuf.Descriptors.ServiceDescriptor getServiceDescriptor() {
      return getFileDescriptor().findServiceByName("RuleSetAssertService");
    }
  }

  private static final class RuleSetAssertServiceFileDescriptorSupplier
      extends RuleSetAssertServiceBaseDescriptorSupplier {
    RuleSetAssertServiceFileDescriptorSupplier() {}
  }

  private static final class RuleSetAssertServiceMethodDescriptorSupplier
      extends RuleSetAssertServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoMethodDescriptorSupplier {
    private final java.lang.String methodName;

    RuleSetAssertServiceMethodDescriptorSupplier(java.lang.String methodName) {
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
      synchronized (RuleSetAssertServiceGrpc.class) {
        result = serviceDescriptor;
        if (result == null) {
          serviceDescriptor = result = io.grpc.ServiceDescriptor.newBuilder(SERVICE_NAME)
              .setSchemaDescriptor(new RuleSetAssertServiceFileDescriptorSupplier())
              .addMethod(getGetRuleSetAssertMethod())
              .addMethod(getListRuleSetAssertsMethod())
              .addMethod(getBatchGetRuleSetAssertsMethod())
              .addMethod(getCreateRuleSetAssertMethod())
              .addMethod(getUpdateRuleSetAssertMethod())
              .addMethod(getDeleteRuleSetAssertMethod())
              .addMethod(getBatchUpdateRuleSetAssertsMethod())
              .build();
        }
      }
    }
    return result;
  }
}
