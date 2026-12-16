package io.github.panyam.agni.v1.webapi;

import static io.grpc.MethodDescriptor.generateFullMethodName;

/**
 * <pre>
 * BomMappingService edits the singleton "libraries/{library}/bomMapping": which of a BOM's columns
 * hold the designators, part numbers, maker and quantity.
 * </pre>
 */
@io.grpc.stub.annotations.GrpcGenerated
public final class BomMappingServiceGrpc {

  private BomMappingServiceGrpc() {}

  public static final java.lang.String SERVICE_NAME = "agni.v1.webapi.BomMappingService";

  // Static method descriptors that strictly reflect the proto.
  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetBomMappingRequest,
      io.github.panyam.agni.v1.webapi.LibraryBomMapping> getGetBomMappingMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetBomMapping",
      requestType = io.github.panyam.agni.v1.webapi.GetBomMappingRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.LibraryBomMapping.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetBomMappingRequest,
      io.github.panyam.agni.v1.webapi.LibraryBomMapping> getGetBomMappingMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetBomMappingRequest, io.github.panyam.agni.v1.webapi.LibraryBomMapping> getGetBomMappingMethod;
    if ((getGetBomMappingMethod = BomMappingServiceGrpc.getGetBomMappingMethod) == null) {
      synchronized (BomMappingServiceGrpc.class) {
        if ((getGetBomMappingMethod = BomMappingServiceGrpc.getGetBomMappingMethod) == null) {
          BomMappingServiceGrpc.getGetBomMappingMethod = getGetBomMappingMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetBomMappingRequest, io.github.panyam.agni.v1.webapi.LibraryBomMapping>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetBomMapping"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetBomMappingRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.LibraryBomMapping.getDefaultInstance()))
              .setSchemaDescriptor(new BomMappingServiceMethodDescriptorSupplier("GetBomMapping"))
              .build();
        }
      }
    }
    return getGetBomMappingMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetBomMappingsRequest,
      io.github.panyam.agni.v1.webapi.BatchGetBomMappingsResponse> getBatchGetBomMappingsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "BatchGetBomMappings",
      requestType = io.github.panyam.agni.v1.webapi.BatchGetBomMappingsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.BatchGetBomMappingsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetBomMappingsRequest,
      io.github.panyam.agni.v1.webapi.BatchGetBomMappingsResponse> getBatchGetBomMappingsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetBomMappingsRequest, io.github.panyam.agni.v1.webapi.BatchGetBomMappingsResponse> getBatchGetBomMappingsMethod;
    if ((getBatchGetBomMappingsMethod = BomMappingServiceGrpc.getBatchGetBomMappingsMethod) == null) {
      synchronized (BomMappingServiceGrpc.class) {
        if ((getBatchGetBomMappingsMethod = BomMappingServiceGrpc.getBatchGetBomMappingsMethod) == null) {
          BomMappingServiceGrpc.getBatchGetBomMappingsMethod = getBatchGetBomMappingsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.BatchGetBomMappingsRequest, io.github.panyam.agni.v1.webapi.BatchGetBomMappingsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "BatchGetBomMappings"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchGetBomMappingsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchGetBomMappingsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new BomMappingServiceMethodDescriptorSupplier("BatchGetBomMappings"))
              .build();
        }
      }
    }
    return getBatchGetBomMappingsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateBomMappingRequest,
      io.github.panyam.agni.v1.webapi.LibraryBomMapping> getUpdateBomMappingMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "UpdateBomMapping",
      requestType = io.github.panyam.agni.v1.webapi.UpdateBomMappingRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.LibraryBomMapping.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateBomMappingRequest,
      io.github.panyam.agni.v1.webapi.LibraryBomMapping> getUpdateBomMappingMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateBomMappingRequest, io.github.panyam.agni.v1.webapi.LibraryBomMapping> getUpdateBomMappingMethod;
    if ((getUpdateBomMappingMethod = BomMappingServiceGrpc.getUpdateBomMappingMethod) == null) {
      synchronized (BomMappingServiceGrpc.class) {
        if ((getUpdateBomMappingMethod = BomMappingServiceGrpc.getUpdateBomMappingMethod) == null) {
          BomMappingServiceGrpc.getUpdateBomMappingMethod = getUpdateBomMappingMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.UpdateBomMappingRequest, io.github.panyam.agni.v1.webapi.LibraryBomMapping>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "UpdateBomMapping"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.UpdateBomMappingRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.LibraryBomMapping.getDefaultInstance()))
              .setSchemaDescriptor(new BomMappingServiceMethodDescriptorSupplier("UpdateBomMapping"))
              .build();
        }
      }
    }
    return getUpdateBomMappingMethod;
  }

  /**
   * Creates a new async stub that supports all call types for the service
   */
  public static BomMappingServiceStub newStub(io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<BomMappingServiceStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<BomMappingServiceStub>() {
        @java.lang.Override
        public BomMappingServiceStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new BomMappingServiceStub(channel, callOptions);
        }
      };
    return BomMappingServiceStub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports all types of calls on the service
   */
  public static BomMappingServiceBlockingV2Stub newBlockingV2Stub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<BomMappingServiceBlockingV2Stub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<BomMappingServiceBlockingV2Stub>() {
        @java.lang.Override
        public BomMappingServiceBlockingV2Stub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new BomMappingServiceBlockingV2Stub(channel, callOptions);
        }
      };
    return BomMappingServiceBlockingV2Stub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports unary and streaming output calls on the service
   */
  public static BomMappingServiceBlockingStub newBlockingStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<BomMappingServiceBlockingStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<BomMappingServiceBlockingStub>() {
        @java.lang.Override
        public BomMappingServiceBlockingStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new BomMappingServiceBlockingStub(channel, callOptions);
        }
      };
    return BomMappingServiceBlockingStub.newStub(factory, channel);
  }

  /**
   * Creates a new ListenableFuture-style stub that supports unary calls on the service
   */
  public static BomMappingServiceFutureStub newFutureStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<BomMappingServiceFutureStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<BomMappingServiceFutureStub>() {
        @java.lang.Override
        public BomMappingServiceFutureStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new BomMappingServiceFutureStub(channel, callOptions);
        }
      };
    return BomMappingServiceFutureStub.newStub(factory, channel);
  }

  /**
   * <pre>
   * BomMappingService edits the singleton "libraries/{library}/bomMapping": which of a BOM's columns
   * hold the designators, part numbers, maker and quantity.
   * </pre>
   */
  public interface AsyncService {

    /**
     * <pre>
     * GetBomMapping returns a library's BOM mapping. A library that maps no BOM answers an empty mapping.
     * </pre>
     */
    default void getBomMapping(io.github.panyam.agni.v1.webapi.GetBomMappingRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryBomMapping> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetBomMappingMethod(), responseObserver);
    }

    /**
     * <pre>
     * BatchGetBomMappings returns the BOM mappings of several libraries, in the order of names. A name
     * whose library does not exist fails the batch with NOT_FOUND.
     * </pre>
     */
    default void batchGetBomMappings(io.github.panyam.agni.v1.webapi.BatchGetBomMappingsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetBomMappingsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getBatchGetBomMappingsMethod(), responseObserver);
    }

    /**
     * <pre>
     * UpdateBomMapping writes the fields update_mask names into the draft, such as
     * "mapping.quantity_column", and answers the mapping as the draft now leaves it. An empty mask
     * replaces the whole mapping.
     * </pre>
     */
    default void updateBomMapping(io.github.panyam.agni.v1.webapi.UpdateBomMappingRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryBomMapping> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getUpdateBomMappingMethod(), responseObserver);
    }
  }

  /**
   * Base class for the server implementation of the service BomMappingService.
   * <pre>
   * BomMappingService edits the singleton "libraries/{library}/bomMapping": which of a BOM's columns
   * hold the designators, part numbers, maker and quantity.
   * </pre>
   */
  public static abstract class BomMappingServiceImplBase
      implements io.grpc.BindableService, AsyncService {

    @java.lang.Override public final io.grpc.ServerServiceDefinition bindService() {
      return BomMappingServiceGrpc.bindService(this);
    }
  }

  /**
   * A stub to allow clients to do asynchronous rpc calls to service BomMappingService.
   * <pre>
   * BomMappingService edits the singleton "libraries/{library}/bomMapping": which of a BOM's columns
   * hold the designators, part numbers, maker and quantity.
   * </pre>
   */
  public static final class BomMappingServiceStub
      extends io.grpc.stub.AbstractAsyncStub<BomMappingServiceStub> {
    private BomMappingServiceStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected BomMappingServiceStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new BomMappingServiceStub(channel, callOptions);
    }

    /**
     * <pre>
     * GetBomMapping returns a library's BOM mapping. A library that maps no BOM answers an empty mapping.
     * </pre>
     */
    public void getBomMapping(io.github.panyam.agni.v1.webapi.GetBomMappingRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryBomMapping> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetBomMappingMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * BatchGetBomMappings returns the BOM mappings of several libraries, in the order of names. A name
     * whose library does not exist fails the batch with NOT_FOUND.
     * </pre>
     */
    public void batchGetBomMappings(io.github.panyam.agni.v1.webapi.BatchGetBomMappingsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetBomMappingsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getBatchGetBomMappingsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * UpdateBomMapping writes the fields update_mask names into the draft, such as
     * "mapping.quantity_column", and answers the mapping as the draft now leaves it. An empty mask
     * replaces the whole mapping.
     * </pre>
     */
    public void updateBomMapping(io.github.panyam.agni.v1.webapi.UpdateBomMappingRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryBomMapping> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getUpdateBomMappingMethod(), getCallOptions()), request, responseObserver);
    }
  }

  /**
   * A stub to allow clients to do synchronous rpc calls to service BomMappingService.
   * <pre>
   * BomMappingService edits the singleton "libraries/{library}/bomMapping": which of a BOM's columns
   * hold the designators, part numbers, maker and quantity.
   * </pre>
   */
  public static final class BomMappingServiceBlockingV2Stub
      extends io.grpc.stub.AbstractBlockingStub<BomMappingServiceBlockingV2Stub> {
    private BomMappingServiceBlockingV2Stub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected BomMappingServiceBlockingV2Stub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new BomMappingServiceBlockingV2Stub(channel, callOptions);
    }

    /**
     * <pre>
     * GetBomMapping returns a library's BOM mapping. A library that maps no BOM answers an empty mapping.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LibraryBomMapping getBomMapping(io.github.panyam.agni.v1.webapi.GetBomMappingRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetBomMappingMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchGetBomMappings returns the BOM mappings of several libraries, in the order of names. A name
     * whose library does not exist fails the batch with NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchGetBomMappingsResponse batchGetBomMappings(io.github.panyam.agni.v1.webapi.BatchGetBomMappingsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getBatchGetBomMappingsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateBomMapping writes the fields update_mask names into the draft, such as
     * "mapping.quantity_column", and answers the mapping as the draft now leaves it. An empty mask
     * replaces the whole mapping.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LibraryBomMapping updateBomMapping(io.github.panyam.agni.v1.webapi.UpdateBomMappingRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getUpdateBomMappingMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do limited synchronous rpc calls to service BomMappingService.
   * <pre>
   * BomMappingService edits the singleton "libraries/{library}/bomMapping": which of a BOM's columns
   * hold the designators, part numbers, maker and quantity.
   * </pre>
   */
  public static final class BomMappingServiceBlockingStub
      extends io.grpc.stub.AbstractBlockingStub<BomMappingServiceBlockingStub> {
    private BomMappingServiceBlockingStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected BomMappingServiceBlockingStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new BomMappingServiceBlockingStub(channel, callOptions);
    }

    /**
     * <pre>
     * GetBomMapping returns a library's BOM mapping. A library that maps no BOM answers an empty mapping.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LibraryBomMapping getBomMapping(io.github.panyam.agni.v1.webapi.GetBomMappingRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetBomMappingMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchGetBomMappings returns the BOM mappings of several libraries, in the order of names. A name
     * whose library does not exist fails the batch with NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchGetBomMappingsResponse batchGetBomMappings(io.github.panyam.agni.v1.webapi.BatchGetBomMappingsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getBatchGetBomMappingsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateBomMapping writes the fields update_mask names into the draft, such as
     * "mapping.quantity_column", and answers the mapping as the draft now leaves it. An empty mask
     * replaces the whole mapping.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LibraryBomMapping updateBomMapping(io.github.panyam.agni.v1.webapi.UpdateBomMappingRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getUpdateBomMappingMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do ListenableFuture-style rpc calls to service BomMappingService.
   * <pre>
   * BomMappingService edits the singleton "libraries/{library}/bomMapping": which of a BOM's columns
   * hold the designators, part numbers, maker and quantity.
   * </pre>
   */
  public static final class BomMappingServiceFutureStub
      extends io.grpc.stub.AbstractFutureStub<BomMappingServiceFutureStub> {
    private BomMappingServiceFutureStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected BomMappingServiceFutureStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new BomMappingServiceFutureStub(channel, callOptions);
    }

    /**
     * <pre>
     * GetBomMapping returns a library's BOM mapping. A library that maps no BOM answers an empty mapping.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.LibraryBomMapping> getBomMapping(
        io.github.panyam.agni.v1.webapi.GetBomMappingRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetBomMappingMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * BatchGetBomMappings returns the BOM mappings of several libraries, in the order of names. A name
     * whose library does not exist fails the batch with NOT_FOUND.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.BatchGetBomMappingsResponse> batchGetBomMappings(
        io.github.panyam.agni.v1.webapi.BatchGetBomMappingsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getBatchGetBomMappingsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * UpdateBomMapping writes the fields update_mask names into the draft, such as
     * "mapping.quantity_column", and answers the mapping as the draft now leaves it. An empty mask
     * replaces the whole mapping.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.LibraryBomMapping> updateBomMapping(
        io.github.panyam.agni.v1.webapi.UpdateBomMappingRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getUpdateBomMappingMethod(), getCallOptions()), request);
    }
  }

  private static final int METHODID_GET_BOM_MAPPING = 0;
  private static final int METHODID_BATCH_GET_BOM_MAPPINGS = 1;
  private static final int METHODID_UPDATE_BOM_MAPPING = 2;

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
        case METHODID_GET_BOM_MAPPING:
          serviceImpl.getBomMapping((io.github.panyam.agni.v1.webapi.GetBomMappingRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryBomMapping>) responseObserver);
          break;
        case METHODID_BATCH_GET_BOM_MAPPINGS:
          serviceImpl.batchGetBomMappings((io.github.panyam.agni.v1.webapi.BatchGetBomMappingsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetBomMappingsResponse>) responseObserver);
          break;
        case METHODID_UPDATE_BOM_MAPPING:
          serviceImpl.updateBomMapping((io.github.panyam.agni.v1.webapi.UpdateBomMappingRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryBomMapping>) responseObserver);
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
          getGetBomMappingMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetBomMappingRequest,
              io.github.panyam.agni.v1.webapi.LibraryBomMapping>(
                service, METHODID_GET_BOM_MAPPING)))
        .addMethod(
          getBatchGetBomMappingsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.BatchGetBomMappingsRequest,
              io.github.panyam.agni.v1.webapi.BatchGetBomMappingsResponse>(
                service, METHODID_BATCH_GET_BOM_MAPPINGS)))
        .addMethod(
          getUpdateBomMappingMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.UpdateBomMappingRequest,
              io.github.panyam.agni.v1.webapi.LibraryBomMapping>(
                service, METHODID_UPDATE_BOM_MAPPING)))
        .build();
  }

  private static abstract class BomMappingServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoFileDescriptorSupplier, io.grpc.protobuf.ProtoServiceDescriptorSupplier {
    BomMappingServiceBaseDescriptorSupplier() {}

    @java.lang.Override
    public com.google.protobuf.Descriptors.FileDescriptor getFileDescriptor() {
      return io.github.panyam.agni.v1.webapi.LibrarySectionsProto.getDescriptor();
    }

    @java.lang.Override
    public com.google.protobuf.Descriptors.ServiceDescriptor getServiceDescriptor() {
      return getFileDescriptor().findServiceByName("BomMappingService");
    }
  }

  private static final class BomMappingServiceFileDescriptorSupplier
      extends BomMappingServiceBaseDescriptorSupplier {
    BomMappingServiceFileDescriptorSupplier() {}
  }

  private static final class BomMappingServiceMethodDescriptorSupplier
      extends BomMappingServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoMethodDescriptorSupplier {
    private final java.lang.String methodName;

    BomMappingServiceMethodDescriptorSupplier(java.lang.String methodName) {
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
      synchronized (BomMappingServiceGrpc.class) {
        result = serviceDescriptor;
        if (result == null) {
          serviceDescriptor = result = io.grpc.ServiceDescriptor.newBuilder(SERVICE_NAME)
              .setSchemaDescriptor(new BomMappingServiceFileDescriptorSupplier())
              .addMethod(getGetBomMappingMethod())
              .addMethod(getBatchGetBomMappingsMethod())
              .addMethod(getUpdateBomMappingMethod())
              .build();
        }
      }
    }
    return result;
  }
}
