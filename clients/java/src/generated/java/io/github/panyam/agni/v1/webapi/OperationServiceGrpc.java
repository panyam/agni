package io.github.panyam.agni.v1.webapi;

import static io.grpc.MethodDescriptor.generateFullMethodName;

/**
 * <pre>
 * OperationService answers the server's long-running work on a design, an operation per write that
 * starts it (agni issue 2318). Say a customer drops forty boards into a container the server
 * ingests: each drop's operation says whether its design is still being prepared, is done, or
 * failed and why. A script that wrote a design waits on its operation rather than on the write.
 * Operations live in --store, so any replica answers for one, and a done one expires after a
 * retention period. The server makes them itself: a write that starts preparation returns its
 * operation's name, and the design's parts manifest names its latest.
 * </pre>
 */
@io.grpc.stub.annotations.GrpcGenerated
public final class OperationServiceGrpc {

  private OperationServiceGrpc() {}

  public static final java.lang.String SERVICE_NAME = "agni.v1.webapi.OperationService";

  // Static method descriptors that strictly reflect the proto.
  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetOperationRequest,
      io.github.panyam.agni.v1.webapi.Operation> getGetOperationMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetOperation",
      requestType = io.github.panyam.agni.v1.webapi.GetOperationRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Operation.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetOperationRequest,
      io.github.panyam.agni.v1.webapi.Operation> getGetOperationMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetOperationRequest, io.github.panyam.agni.v1.webapi.Operation> getGetOperationMethod;
    if ((getGetOperationMethod = OperationServiceGrpc.getGetOperationMethod) == null) {
      synchronized (OperationServiceGrpc.class) {
        if ((getGetOperationMethod = OperationServiceGrpc.getGetOperationMethod) == null) {
          OperationServiceGrpc.getGetOperationMethod = getGetOperationMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetOperationRequest, io.github.panyam.agni.v1.webapi.Operation>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetOperation"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetOperationRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Operation.getDefaultInstance()))
              .setSchemaDescriptor(new OperationServiceMethodDescriptorSupplier("GetOperation"))
              .build();
        }
      }
    }
    return getGetOperationMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListOperationsRequest,
      io.github.panyam.agni.v1.webapi.ListOperationsResponse> getListOperationsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListOperations",
      requestType = io.github.panyam.agni.v1.webapi.ListOperationsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListOperationsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListOperationsRequest,
      io.github.panyam.agni.v1.webapi.ListOperationsResponse> getListOperationsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListOperationsRequest, io.github.panyam.agni.v1.webapi.ListOperationsResponse> getListOperationsMethod;
    if ((getListOperationsMethod = OperationServiceGrpc.getListOperationsMethod) == null) {
      synchronized (OperationServiceGrpc.class) {
        if ((getListOperationsMethod = OperationServiceGrpc.getListOperationsMethod) == null) {
          OperationServiceGrpc.getListOperationsMethod = getListOperationsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListOperationsRequest, io.github.panyam.agni.v1.webapi.ListOperationsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListOperations"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListOperationsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListOperationsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new OperationServiceMethodDescriptorSupplier("ListOperations"))
              .build();
        }
      }
    }
    return getListOperationsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.WaitOperationRequest,
      io.github.panyam.agni.v1.webapi.Operation> getWaitOperationMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "WaitOperation",
      requestType = io.github.panyam.agni.v1.webapi.WaitOperationRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Operation.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.WaitOperationRequest,
      io.github.panyam.agni.v1.webapi.Operation> getWaitOperationMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.WaitOperationRequest, io.github.panyam.agni.v1.webapi.Operation> getWaitOperationMethod;
    if ((getWaitOperationMethod = OperationServiceGrpc.getWaitOperationMethod) == null) {
      synchronized (OperationServiceGrpc.class) {
        if ((getWaitOperationMethod = OperationServiceGrpc.getWaitOperationMethod) == null) {
          OperationServiceGrpc.getWaitOperationMethod = getWaitOperationMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.WaitOperationRequest, io.github.panyam.agni.v1.webapi.Operation>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "WaitOperation"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.WaitOperationRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Operation.getDefaultInstance()))
              .setSchemaDescriptor(new OperationServiceMethodDescriptorSupplier("WaitOperation"))
              .build();
        }
      }
    }
    return getWaitOperationMethod;
  }

  /**
   * Creates a new async stub that supports all call types for the service
   */
  public static OperationServiceStub newStub(io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<OperationServiceStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<OperationServiceStub>() {
        @java.lang.Override
        public OperationServiceStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new OperationServiceStub(channel, callOptions);
        }
      };
    return OperationServiceStub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports all types of calls on the service
   */
  public static OperationServiceBlockingV2Stub newBlockingV2Stub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<OperationServiceBlockingV2Stub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<OperationServiceBlockingV2Stub>() {
        @java.lang.Override
        public OperationServiceBlockingV2Stub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new OperationServiceBlockingV2Stub(channel, callOptions);
        }
      };
    return OperationServiceBlockingV2Stub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports unary and streaming output calls on the service
   */
  public static OperationServiceBlockingStub newBlockingStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<OperationServiceBlockingStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<OperationServiceBlockingStub>() {
        @java.lang.Override
        public OperationServiceBlockingStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new OperationServiceBlockingStub(channel, callOptions);
        }
      };
    return OperationServiceBlockingStub.newStub(factory, channel);
  }

  /**
   * Creates a new ListenableFuture-style stub that supports unary calls on the service
   */
  public static OperationServiceFutureStub newFutureStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<OperationServiceFutureStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<OperationServiceFutureStub>() {
        @java.lang.Override
        public OperationServiceFutureStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new OperationServiceFutureStub(channel, callOptions);
        }
      };
    return OperationServiceFutureStub.newStub(factory, channel);
  }

  /**
   * <pre>
   * OperationService answers the server's long-running work on a design, an operation per write that
   * starts it (agni issue 2318). Say a customer drops forty boards into a container the server
   * ingests: each drop's operation says whether its design is still being prepared, is done, or
   * failed and why. A script that wrote a design waits on its operation rather than on the write.
   * Operations live in --store, so any replica answers for one, and a done one expires after a
   * retention period. The server makes them itself: a write that starts preparation returns its
   * operation's name, and the design's parts manifest names its latest.
   * </pre>
   */
  public interface AsyncService {

    /**
     * <pre>
     * GetOperation answers one operation by name, "operations/{operation}". One expired or never made
     * is NOT_FOUND.
     * </pre>
     */
    default void getOperation(io.github.panyam.agni.v1.webapi.GetOperationRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Operation> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetOperationMethod(), responseObserver);
    }

    /**
     * <pre>
     * ListOperations lists the operations the server keeps, newest first. filter narrows it (AIP-160):
     * `design = "designs/gateway"` keeps one design's, `datasheet = "datasheets/{sha256}"` one
     * datasheet's, and `state = RUNNING` (or QUEUED, DONE, FAILED) one state's. Clauses join with AND.
     * Any other filter is INVALID_ARGUMENT.
     * </pre>
     */
    default void listOperations(io.github.panyam.agni.v1.webapi.ListOperationsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListOperationsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListOperationsMethod(), responseObserver);
    }

    /**
     * <pre>
     * WaitOperation answers the operation once it is done or failed, or as it stands when timeout
     * passes first, as AIP-151's Wait does. A timeout of 0 uses the server's limit, a minute.
     * </pre>
     */
    default void waitOperation(io.github.panyam.agni.v1.webapi.WaitOperationRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Operation> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getWaitOperationMethod(), responseObserver);
    }
  }

  /**
   * Base class for the server implementation of the service OperationService.
   * <pre>
   * OperationService answers the server's long-running work on a design, an operation per write that
   * starts it (agni issue 2318). Say a customer drops forty boards into a container the server
   * ingests: each drop's operation says whether its design is still being prepared, is done, or
   * failed and why. A script that wrote a design waits on its operation rather than on the write.
   * Operations live in --store, so any replica answers for one, and a done one expires after a
   * retention period. The server makes them itself: a write that starts preparation returns its
   * operation's name, and the design's parts manifest names its latest.
   * </pre>
   */
  public static abstract class OperationServiceImplBase
      implements io.grpc.BindableService, AsyncService {

    @java.lang.Override public final io.grpc.ServerServiceDefinition bindService() {
      return OperationServiceGrpc.bindService(this);
    }
  }

  /**
   * A stub to allow clients to do asynchronous rpc calls to service OperationService.
   * <pre>
   * OperationService answers the server's long-running work on a design, an operation per write that
   * starts it (agni issue 2318). Say a customer drops forty boards into a container the server
   * ingests: each drop's operation says whether its design is still being prepared, is done, or
   * failed and why. A script that wrote a design waits on its operation rather than on the write.
   * Operations live in --store, so any replica answers for one, and a done one expires after a
   * retention period. The server makes them itself: a write that starts preparation returns its
   * operation's name, and the design's parts manifest names its latest.
   * </pre>
   */
  public static final class OperationServiceStub
      extends io.grpc.stub.AbstractAsyncStub<OperationServiceStub> {
    private OperationServiceStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected OperationServiceStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new OperationServiceStub(channel, callOptions);
    }

    /**
     * <pre>
     * GetOperation answers one operation by name, "operations/{operation}". One expired or never made
     * is NOT_FOUND.
     * </pre>
     */
    public void getOperation(io.github.panyam.agni.v1.webapi.GetOperationRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Operation> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetOperationMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ListOperations lists the operations the server keeps, newest first. filter narrows it (AIP-160):
     * `design = "designs/gateway"` keeps one design's, `datasheet = "datasheets/{sha256}"` one
     * datasheet's, and `state = RUNNING` (or QUEUED, DONE, FAILED) one state's. Clauses join with AND.
     * Any other filter is INVALID_ARGUMENT.
     * </pre>
     */
    public void listOperations(io.github.panyam.agni.v1.webapi.ListOperationsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListOperationsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListOperationsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * WaitOperation answers the operation once it is done or failed, or as it stands when timeout
     * passes first, as AIP-151's Wait does. A timeout of 0 uses the server's limit, a minute.
     * </pre>
     */
    public void waitOperation(io.github.panyam.agni.v1.webapi.WaitOperationRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Operation> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getWaitOperationMethod(), getCallOptions()), request, responseObserver);
    }
  }

  /**
   * A stub to allow clients to do synchronous rpc calls to service OperationService.
   * <pre>
   * OperationService answers the server's long-running work on a design, an operation per write that
   * starts it (agni issue 2318). Say a customer drops forty boards into a container the server
   * ingests: each drop's operation says whether its design is still being prepared, is done, or
   * failed and why. A script that wrote a design waits on its operation rather than on the write.
   * Operations live in --store, so any replica answers for one, and a done one expires after a
   * retention period. The server makes them itself: a write that starts preparation returns its
   * operation's name, and the design's parts manifest names its latest.
   * </pre>
   */
  public static final class OperationServiceBlockingV2Stub
      extends io.grpc.stub.AbstractBlockingStub<OperationServiceBlockingV2Stub> {
    private OperationServiceBlockingV2Stub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected OperationServiceBlockingV2Stub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new OperationServiceBlockingV2Stub(channel, callOptions);
    }

    /**
     * <pre>
     * GetOperation answers one operation by name, "operations/{operation}". One expired or never made
     * is NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Operation getOperation(io.github.panyam.agni.v1.webapi.GetOperationRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetOperationMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListOperations lists the operations the server keeps, newest first. filter narrows it (AIP-160):
     * `design = "designs/gateway"` keeps one design's, `datasheet = "datasheets/{sha256}"` one
     * datasheet's, and `state = RUNNING` (or QUEUED, DONE, FAILED) one state's. Clauses join with AND.
     * Any other filter is INVALID_ARGUMENT.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListOperationsResponse listOperations(io.github.panyam.agni.v1.webapi.ListOperationsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListOperationsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * WaitOperation answers the operation once it is done or failed, or as it stands when timeout
     * passes first, as AIP-151's Wait does. A timeout of 0 uses the server's limit, a minute.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Operation waitOperation(io.github.panyam.agni.v1.webapi.WaitOperationRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getWaitOperationMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do limited synchronous rpc calls to service OperationService.
   * <pre>
   * OperationService answers the server's long-running work on a design, an operation per write that
   * starts it (agni issue 2318). Say a customer drops forty boards into a container the server
   * ingests: each drop's operation says whether its design is still being prepared, is done, or
   * failed and why. A script that wrote a design waits on its operation rather than on the write.
   * Operations live in --store, so any replica answers for one, and a done one expires after a
   * retention period. The server makes them itself: a write that starts preparation returns its
   * operation's name, and the design's parts manifest names its latest.
   * </pre>
   */
  public static final class OperationServiceBlockingStub
      extends io.grpc.stub.AbstractBlockingStub<OperationServiceBlockingStub> {
    private OperationServiceBlockingStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected OperationServiceBlockingStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new OperationServiceBlockingStub(channel, callOptions);
    }

    /**
     * <pre>
     * GetOperation answers one operation by name, "operations/{operation}". One expired or never made
     * is NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Operation getOperation(io.github.panyam.agni.v1.webapi.GetOperationRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetOperationMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListOperations lists the operations the server keeps, newest first. filter narrows it (AIP-160):
     * `design = "designs/gateway"` keeps one design's, `datasheet = "datasheets/{sha256}"` one
     * datasheet's, and `state = RUNNING` (or QUEUED, DONE, FAILED) one state's. Clauses join with AND.
     * Any other filter is INVALID_ARGUMENT.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListOperationsResponse listOperations(io.github.panyam.agni.v1.webapi.ListOperationsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListOperationsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * WaitOperation answers the operation once it is done or failed, or as it stands when timeout
     * passes first, as AIP-151's Wait does. A timeout of 0 uses the server's limit, a minute.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Operation waitOperation(io.github.panyam.agni.v1.webapi.WaitOperationRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getWaitOperationMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do ListenableFuture-style rpc calls to service OperationService.
   * <pre>
   * OperationService answers the server's long-running work on a design, an operation per write that
   * starts it (agni issue 2318). Say a customer drops forty boards into a container the server
   * ingests: each drop's operation says whether its design is still being prepared, is done, or
   * failed and why. A script that wrote a design waits on its operation rather than on the write.
   * Operations live in --store, so any replica answers for one, and a done one expires after a
   * retention period. The server makes them itself: a write that starts preparation returns its
   * operation's name, and the design's parts manifest names its latest.
   * </pre>
   */
  public static final class OperationServiceFutureStub
      extends io.grpc.stub.AbstractFutureStub<OperationServiceFutureStub> {
    private OperationServiceFutureStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected OperationServiceFutureStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new OperationServiceFutureStub(channel, callOptions);
    }

    /**
     * <pre>
     * GetOperation answers one operation by name, "operations/{operation}". One expired or never made
     * is NOT_FOUND.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Operation> getOperation(
        io.github.panyam.agni.v1.webapi.GetOperationRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetOperationMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ListOperations lists the operations the server keeps, newest first. filter narrows it (AIP-160):
     * `design = "designs/gateway"` keeps one design's, `datasheet = "datasheets/{sha256}"` one
     * datasheet's, and `state = RUNNING` (or QUEUED, DONE, FAILED) one state's. Clauses join with AND.
     * Any other filter is INVALID_ARGUMENT.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListOperationsResponse> listOperations(
        io.github.panyam.agni.v1.webapi.ListOperationsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListOperationsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * WaitOperation answers the operation once it is done or failed, or as it stands when timeout
     * passes first, as AIP-151's Wait does. A timeout of 0 uses the server's limit, a minute.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Operation> waitOperation(
        io.github.panyam.agni.v1.webapi.WaitOperationRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getWaitOperationMethod(), getCallOptions()), request);
    }
  }

  private static final int METHODID_GET_OPERATION = 0;
  private static final int METHODID_LIST_OPERATIONS = 1;
  private static final int METHODID_WAIT_OPERATION = 2;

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
        case METHODID_GET_OPERATION:
          serviceImpl.getOperation((io.github.panyam.agni.v1.webapi.GetOperationRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Operation>) responseObserver);
          break;
        case METHODID_LIST_OPERATIONS:
          serviceImpl.listOperations((io.github.panyam.agni.v1.webapi.ListOperationsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListOperationsResponse>) responseObserver);
          break;
        case METHODID_WAIT_OPERATION:
          serviceImpl.waitOperation((io.github.panyam.agni.v1.webapi.WaitOperationRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Operation>) responseObserver);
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
          getGetOperationMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetOperationRequest,
              io.github.panyam.agni.v1.webapi.Operation>(
                service, METHODID_GET_OPERATION)))
        .addMethod(
          getListOperationsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListOperationsRequest,
              io.github.panyam.agni.v1.webapi.ListOperationsResponse>(
                service, METHODID_LIST_OPERATIONS)))
        .addMethod(
          getWaitOperationMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.WaitOperationRequest,
              io.github.panyam.agni.v1.webapi.Operation>(
                service, METHODID_WAIT_OPERATION)))
        .build();
  }

  private static abstract class OperationServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoFileDescriptorSupplier, io.grpc.protobuf.ProtoServiceDescriptorSupplier {
    OperationServiceBaseDescriptorSupplier() {}

    @java.lang.Override
    public com.google.protobuf.Descriptors.FileDescriptor getFileDescriptor() {
      return io.github.panyam.agni.v1.webapi.OperationsProto.getDescriptor();
    }

    @java.lang.Override
    public com.google.protobuf.Descriptors.ServiceDescriptor getServiceDescriptor() {
      return getFileDescriptor().findServiceByName("OperationService");
    }
  }

  private static final class OperationServiceFileDescriptorSupplier
      extends OperationServiceBaseDescriptorSupplier {
    OperationServiceFileDescriptorSupplier() {}
  }

  private static final class OperationServiceMethodDescriptorSupplier
      extends OperationServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoMethodDescriptorSupplier {
    private final java.lang.String methodName;

    OperationServiceMethodDescriptorSupplier(java.lang.String methodName) {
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
      synchronized (OperationServiceGrpc.class) {
        result = serviceDescriptor;
        if (result == null) {
          serviceDescriptor = result = io.grpc.ServiceDescriptor.newBuilder(SERVICE_NAME)
              .setSchemaDescriptor(new OperationServiceFileDescriptorSupplier())
              .addMethod(getGetOperationMethod())
              .addMethod(getListOperationsMethod())
              .addMethod(getWaitOperationMethod())
              .build();
        }
      }
    }
    return result;
  }
}
