package io.github.panyam.agni.v1.webapi;

import static io.grpc.MethodDescriptor.generateFullMethodName;

/**
 * <pre>
 * ModuleService keeps "modules/{module}".
 * </pre>
 */
@io.grpc.stub.annotations.GrpcGenerated
public final class ModuleServiceGrpc {

  private ModuleServiceGrpc() {}

  public static final java.lang.String SERVICE_NAME = "agni.v1.webapi.ModuleService";

  // Static method descriptors that strictly reflect the proto.
  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateModuleRequest,
      io.github.panyam.agni.v1.webapi.Module> getCreateModuleMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "CreateModule",
      requestType = io.github.panyam.agni.v1.webapi.CreateModuleRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Module.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateModuleRequest,
      io.github.panyam.agni.v1.webapi.Module> getCreateModuleMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateModuleRequest, io.github.panyam.agni.v1.webapi.Module> getCreateModuleMethod;
    if ((getCreateModuleMethod = ModuleServiceGrpc.getCreateModuleMethod) == null) {
      synchronized (ModuleServiceGrpc.class) {
        if ((getCreateModuleMethod = ModuleServiceGrpc.getCreateModuleMethod) == null) {
          ModuleServiceGrpc.getCreateModuleMethod = getCreateModuleMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.CreateModuleRequest, io.github.panyam.agni.v1.webapi.Module>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "CreateModule"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.CreateModuleRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Module.getDefaultInstance()))
              .setSchemaDescriptor(new ModuleServiceMethodDescriptorSupplier("CreateModule"))
              .build();
        }
      }
    }
    return getCreateModuleMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetModuleRequest,
      io.github.panyam.agni.v1.webapi.Module> getGetModuleMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetModule",
      requestType = io.github.panyam.agni.v1.webapi.GetModuleRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Module.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetModuleRequest,
      io.github.panyam.agni.v1.webapi.Module> getGetModuleMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetModuleRequest, io.github.panyam.agni.v1.webapi.Module> getGetModuleMethod;
    if ((getGetModuleMethod = ModuleServiceGrpc.getGetModuleMethod) == null) {
      synchronized (ModuleServiceGrpc.class) {
        if ((getGetModuleMethod = ModuleServiceGrpc.getGetModuleMethod) == null) {
          ModuleServiceGrpc.getGetModuleMethod = getGetModuleMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetModuleRequest, io.github.panyam.agni.v1.webapi.Module>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetModule"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetModuleRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Module.getDefaultInstance()))
              .setSchemaDescriptor(new ModuleServiceMethodDescriptorSupplier("GetModule"))
              .build();
        }
      }
    }
    return getGetModuleMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListModulesRequest,
      io.github.panyam.agni.v1.webapi.ListModulesResponse> getListModulesMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListModules",
      requestType = io.github.panyam.agni.v1.webapi.ListModulesRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListModulesResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListModulesRequest,
      io.github.panyam.agni.v1.webapi.ListModulesResponse> getListModulesMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListModulesRequest, io.github.panyam.agni.v1.webapi.ListModulesResponse> getListModulesMethod;
    if ((getListModulesMethod = ModuleServiceGrpc.getListModulesMethod) == null) {
      synchronized (ModuleServiceGrpc.class) {
        if ((getListModulesMethod = ModuleServiceGrpc.getListModulesMethod) == null) {
          ModuleServiceGrpc.getListModulesMethod = getListModulesMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListModulesRequest, io.github.panyam.agni.v1.webapi.ListModulesResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListModules"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListModulesRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListModulesResponse.getDefaultInstance()))
              .setSchemaDescriptor(new ModuleServiceMethodDescriptorSupplier("ListModules"))
              .build();
        }
      }
    }
    return getListModulesMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetModulesRequest,
      io.github.panyam.agni.v1.webapi.BatchGetModulesResponse> getBatchGetModulesMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "BatchGetModules",
      requestType = io.github.panyam.agni.v1.webapi.BatchGetModulesRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.BatchGetModulesResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetModulesRequest,
      io.github.panyam.agni.v1.webapi.BatchGetModulesResponse> getBatchGetModulesMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetModulesRequest, io.github.panyam.agni.v1.webapi.BatchGetModulesResponse> getBatchGetModulesMethod;
    if ((getBatchGetModulesMethod = ModuleServiceGrpc.getBatchGetModulesMethod) == null) {
      synchronized (ModuleServiceGrpc.class) {
        if ((getBatchGetModulesMethod = ModuleServiceGrpc.getBatchGetModulesMethod) == null) {
          ModuleServiceGrpc.getBatchGetModulesMethod = getBatchGetModulesMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.BatchGetModulesRequest, io.github.panyam.agni.v1.webapi.BatchGetModulesResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "BatchGetModules"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchGetModulesRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchGetModulesResponse.getDefaultInstance()))
              .setSchemaDescriptor(new ModuleServiceMethodDescriptorSupplier("BatchGetModules"))
              .build();
        }
      }
    }
    return getBatchGetModulesMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateModuleRequest,
      io.github.panyam.agni.v1.webapi.Module> getUpdateModuleMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "UpdateModule",
      requestType = io.github.panyam.agni.v1.webapi.UpdateModuleRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Module.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateModuleRequest,
      io.github.panyam.agni.v1.webapi.Module> getUpdateModuleMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateModuleRequest, io.github.panyam.agni.v1.webapi.Module> getUpdateModuleMethod;
    if ((getUpdateModuleMethod = ModuleServiceGrpc.getUpdateModuleMethod) == null) {
      synchronized (ModuleServiceGrpc.class) {
        if ((getUpdateModuleMethod = ModuleServiceGrpc.getUpdateModuleMethod) == null) {
          ModuleServiceGrpc.getUpdateModuleMethod = getUpdateModuleMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.UpdateModuleRequest, io.github.panyam.agni.v1.webapi.Module>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "UpdateModule"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.UpdateModuleRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Module.getDefaultInstance()))
              .setSchemaDescriptor(new ModuleServiceMethodDescriptorSupplier("UpdateModule"))
              .build();
        }
      }
    }
    return getUpdateModuleMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteModuleRequest,
      com.google.protobuf.Empty> getDeleteModuleMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "DeleteModule",
      requestType = io.github.panyam.agni.v1.webapi.DeleteModuleRequest.class,
      responseType = com.google.protobuf.Empty.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteModuleRequest,
      com.google.protobuf.Empty> getDeleteModuleMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteModuleRequest, com.google.protobuf.Empty> getDeleteModuleMethod;
    if ((getDeleteModuleMethod = ModuleServiceGrpc.getDeleteModuleMethod) == null) {
      synchronized (ModuleServiceGrpc.class) {
        if ((getDeleteModuleMethod = ModuleServiceGrpc.getDeleteModuleMethod) == null) {
          ModuleServiceGrpc.getDeleteModuleMethod = getDeleteModuleMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.DeleteModuleRequest, com.google.protobuf.Empty>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "DeleteModule"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.DeleteModuleRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  com.google.protobuf.Empty.getDefaultInstance()))
              .setSchemaDescriptor(new ModuleServiceMethodDescriptorSupplier("DeleteModule"))
              .build();
        }
      }
    }
    return getDeleteModuleMethod;
  }

  /**
   * Creates a new async stub that supports all call types for the service
   */
  public static ModuleServiceStub newStub(io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<ModuleServiceStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<ModuleServiceStub>() {
        @java.lang.Override
        public ModuleServiceStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new ModuleServiceStub(channel, callOptions);
        }
      };
    return ModuleServiceStub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports all types of calls on the service
   */
  public static ModuleServiceBlockingV2Stub newBlockingV2Stub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<ModuleServiceBlockingV2Stub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<ModuleServiceBlockingV2Stub>() {
        @java.lang.Override
        public ModuleServiceBlockingV2Stub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new ModuleServiceBlockingV2Stub(channel, callOptions);
        }
      };
    return ModuleServiceBlockingV2Stub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports unary and streaming output calls on the service
   */
  public static ModuleServiceBlockingStub newBlockingStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<ModuleServiceBlockingStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<ModuleServiceBlockingStub>() {
        @java.lang.Override
        public ModuleServiceBlockingStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new ModuleServiceBlockingStub(channel, callOptions);
        }
      };
    return ModuleServiceBlockingStub.newStub(factory, channel);
  }

  /**
   * Creates a new ListenableFuture-style stub that supports unary calls on the service
   */
  public static ModuleServiceFutureStub newFutureStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<ModuleServiceFutureStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<ModuleServiceFutureStub>() {
        @java.lang.Override
        public ModuleServiceFutureStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new ModuleServiceFutureStub(channel, callOptions);
        }
      };
    return ModuleServiceFutureStub.newStub(factory, channel);
  }

  /**
   * <pre>
   * ModuleService keeps "modules/{module}".
   * </pre>
   */
  public interface AsyncService {

    /**
     * <pre>
     * CreateModule keeps a new module. Text that does not parse is INVALID_ARGUMENT, naming the line.
     * </pre>
     */
    default void createModule(io.github.panyam.agni.v1.webapi.CreateModuleRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Module> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getCreateModuleMethod(), responseObserver);
    }

    /**
     * <pre>
     * GetModule returns one module, as a draft leaves it when one is named.
     * </pre>
     */
    default void getModule(io.github.panyam.agni.v1.webapi.GetModuleRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Module> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetModuleMethod(), responseObserver);
    }

    /**
     * <pre>
     * ListModules lists the server's modules by name.
     * </pre>
     */
    default void listModules(io.github.panyam.agni.v1.webapi.ListModulesRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListModulesResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListModulesMethod(), responseObserver);
    }

    /**
     * <pre>
     * BatchGetModules returns the modules names lists, in that order. One the server lacks fails the
     * batch with NOT_FOUND.
     * </pre>
     */
    default void batchGetModules(io.github.panyam.agni.v1.webapi.BatchGetModulesRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetModulesResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getBatchGetModulesMethod(), responseObserver);
    }

    /**
     * <pre>
     * UpdateModule writes the fields update_mask names into the draft. An empty mask replaces the
     * whole config. Text that does not parse is INVALID_ARGUMENT.
     * </pre>
     */
    default void updateModule(io.github.panyam.agni.v1.webapi.UpdateModuleRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Module> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getUpdateModuleMethod(), responseObserver);
    }

    /**
     * <pre>
     * DeleteModule removes a module and its drafts.
     * </pre>
     */
    default void deleteModule(io.github.panyam.agni.v1.webapi.DeleteModuleRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getDeleteModuleMethod(), responseObserver);
    }
  }

  /**
   * Base class for the server implementation of the service ModuleService.
   * <pre>
   * ModuleService keeps "modules/{module}".
   * </pre>
   */
  public static abstract class ModuleServiceImplBase
      implements io.grpc.BindableService, AsyncService {

    @java.lang.Override public final io.grpc.ServerServiceDefinition bindService() {
      return ModuleServiceGrpc.bindService(this);
    }
  }

  /**
   * A stub to allow clients to do asynchronous rpc calls to service ModuleService.
   * <pre>
   * ModuleService keeps "modules/{module}".
   * </pre>
   */
  public static final class ModuleServiceStub
      extends io.grpc.stub.AbstractAsyncStub<ModuleServiceStub> {
    private ModuleServiceStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected ModuleServiceStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new ModuleServiceStub(channel, callOptions);
    }

    /**
     * <pre>
     * CreateModule keeps a new module. Text that does not parse is INVALID_ARGUMENT, naming the line.
     * </pre>
     */
    public void createModule(io.github.panyam.agni.v1.webapi.CreateModuleRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Module> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getCreateModuleMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * GetModule returns one module, as a draft leaves it when one is named.
     * </pre>
     */
    public void getModule(io.github.panyam.agni.v1.webapi.GetModuleRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Module> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetModuleMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ListModules lists the server's modules by name.
     * </pre>
     */
    public void listModules(io.github.panyam.agni.v1.webapi.ListModulesRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListModulesResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListModulesMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * BatchGetModules returns the modules names lists, in that order. One the server lacks fails the
     * batch with NOT_FOUND.
     * </pre>
     */
    public void batchGetModules(io.github.panyam.agni.v1.webapi.BatchGetModulesRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetModulesResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getBatchGetModulesMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * UpdateModule writes the fields update_mask names into the draft. An empty mask replaces the
     * whole config. Text that does not parse is INVALID_ARGUMENT.
     * </pre>
     */
    public void updateModule(io.github.panyam.agni.v1.webapi.UpdateModuleRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Module> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getUpdateModuleMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * DeleteModule removes a module and its drafts.
     * </pre>
     */
    public void deleteModule(io.github.panyam.agni.v1.webapi.DeleteModuleRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getDeleteModuleMethod(), getCallOptions()), request, responseObserver);
    }
  }

  /**
   * A stub to allow clients to do synchronous rpc calls to service ModuleService.
   * <pre>
   * ModuleService keeps "modules/{module}".
   * </pre>
   */
  public static final class ModuleServiceBlockingV2Stub
      extends io.grpc.stub.AbstractBlockingStub<ModuleServiceBlockingV2Stub> {
    private ModuleServiceBlockingV2Stub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected ModuleServiceBlockingV2Stub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new ModuleServiceBlockingV2Stub(channel, callOptions);
    }

    /**
     * <pre>
     * CreateModule keeps a new module. Text that does not parse is INVALID_ARGUMENT, naming the line.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Module createModule(io.github.panyam.agni.v1.webapi.CreateModuleRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getCreateModuleMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetModule returns one module, as a draft leaves it when one is named.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Module getModule(io.github.panyam.agni.v1.webapi.GetModuleRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetModuleMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListModules lists the server's modules by name.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListModulesResponse listModules(io.github.panyam.agni.v1.webapi.ListModulesRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListModulesMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchGetModules returns the modules names lists, in that order. One the server lacks fails the
     * batch with NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchGetModulesResponse batchGetModules(io.github.panyam.agni.v1.webapi.BatchGetModulesRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getBatchGetModulesMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateModule writes the fields update_mask names into the draft. An empty mask replaces the
     * whole config. Text that does not parse is INVALID_ARGUMENT.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Module updateModule(io.github.panyam.agni.v1.webapi.UpdateModuleRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getUpdateModuleMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteModule removes a module and its drafts.
     * </pre>
     */
    public com.google.protobuf.Empty deleteModule(io.github.panyam.agni.v1.webapi.DeleteModuleRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getDeleteModuleMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do limited synchronous rpc calls to service ModuleService.
   * <pre>
   * ModuleService keeps "modules/{module}".
   * </pre>
   */
  public static final class ModuleServiceBlockingStub
      extends io.grpc.stub.AbstractBlockingStub<ModuleServiceBlockingStub> {
    private ModuleServiceBlockingStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected ModuleServiceBlockingStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new ModuleServiceBlockingStub(channel, callOptions);
    }

    /**
     * <pre>
     * CreateModule keeps a new module. Text that does not parse is INVALID_ARGUMENT, naming the line.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Module createModule(io.github.panyam.agni.v1.webapi.CreateModuleRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getCreateModuleMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetModule returns one module, as a draft leaves it when one is named.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Module getModule(io.github.panyam.agni.v1.webapi.GetModuleRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetModuleMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListModules lists the server's modules by name.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListModulesResponse listModules(io.github.panyam.agni.v1.webapi.ListModulesRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListModulesMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchGetModules returns the modules names lists, in that order. One the server lacks fails the
     * batch with NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchGetModulesResponse batchGetModules(io.github.panyam.agni.v1.webapi.BatchGetModulesRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getBatchGetModulesMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateModule writes the fields update_mask names into the draft. An empty mask replaces the
     * whole config. Text that does not parse is INVALID_ARGUMENT.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Module updateModule(io.github.panyam.agni.v1.webapi.UpdateModuleRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getUpdateModuleMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteModule removes a module and its drafts.
     * </pre>
     */
    public com.google.protobuf.Empty deleteModule(io.github.panyam.agni.v1.webapi.DeleteModuleRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getDeleteModuleMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do ListenableFuture-style rpc calls to service ModuleService.
   * <pre>
   * ModuleService keeps "modules/{module}".
   * </pre>
   */
  public static final class ModuleServiceFutureStub
      extends io.grpc.stub.AbstractFutureStub<ModuleServiceFutureStub> {
    private ModuleServiceFutureStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected ModuleServiceFutureStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new ModuleServiceFutureStub(channel, callOptions);
    }

    /**
     * <pre>
     * CreateModule keeps a new module. Text that does not parse is INVALID_ARGUMENT, naming the line.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Module> createModule(
        io.github.panyam.agni.v1.webapi.CreateModuleRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getCreateModuleMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * GetModule returns one module, as a draft leaves it when one is named.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Module> getModule(
        io.github.panyam.agni.v1.webapi.GetModuleRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetModuleMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ListModules lists the server's modules by name.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListModulesResponse> listModules(
        io.github.panyam.agni.v1.webapi.ListModulesRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListModulesMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * BatchGetModules returns the modules names lists, in that order. One the server lacks fails the
     * batch with NOT_FOUND.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.BatchGetModulesResponse> batchGetModules(
        io.github.panyam.agni.v1.webapi.BatchGetModulesRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getBatchGetModulesMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * UpdateModule writes the fields update_mask names into the draft. An empty mask replaces the
     * whole config. Text that does not parse is INVALID_ARGUMENT.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Module> updateModule(
        io.github.panyam.agni.v1.webapi.UpdateModuleRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getUpdateModuleMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * DeleteModule removes a module and its drafts.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<com.google.protobuf.Empty> deleteModule(
        io.github.panyam.agni.v1.webapi.DeleteModuleRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getDeleteModuleMethod(), getCallOptions()), request);
    }
  }

  private static final int METHODID_CREATE_MODULE = 0;
  private static final int METHODID_GET_MODULE = 1;
  private static final int METHODID_LIST_MODULES = 2;
  private static final int METHODID_BATCH_GET_MODULES = 3;
  private static final int METHODID_UPDATE_MODULE = 4;
  private static final int METHODID_DELETE_MODULE = 5;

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
        case METHODID_CREATE_MODULE:
          serviceImpl.createModule((io.github.panyam.agni.v1.webapi.CreateModuleRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Module>) responseObserver);
          break;
        case METHODID_GET_MODULE:
          serviceImpl.getModule((io.github.panyam.agni.v1.webapi.GetModuleRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Module>) responseObserver);
          break;
        case METHODID_LIST_MODULES:
          serviceImpl.listModules((io.github.panyam.agni.v1.webapi.ListModulesRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListModulesResponse>) responseObserver);
          break;
        case METHODID_BATCH_GET_MODULES:
          serviceImpl.batchGetModules((io.github.panyam.agni.v1.webapi.BatchGetModulesRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetModulesResponse>) responseObserver);
          break;
        case METHODID_UPDATE_MODULE:
          serviceImpl.updateModule((io.github.panyam.agni.v1.webapi.UpdateModuleRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Module>) responseObserver);
          break;
        case METHODID_DELETE_MODULE:
          serviceImpl.deleteModule((io.github.panyam.agni.v1.webapi.DeleteModuleRequest) request,
              (io.grpc.stub.StreamObserver<com.google.protobuf.Empty>) responseObserver);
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
          getCreateModuleMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.CreateModuleRequest,
              io.github.panyam.agni.v1.webapi.Module>(
                service, METHODID_CREATE_MODULE)))
        .addMethod(
          getGetModuleMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetModuleRequest,
              io.github.panyam.agni.v1.webapi.Module>(
                service, METHODID_GET_MODULE)))
        .addMethod(
          getListModulesMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListModulesRequest,
              io.github.panyam.agni.v1.webapi.ListModulesResponse>(
                service, METHODID_LIST_MODULES)))
        .addMethod(
          getBatchGetModulesMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.BatchGetModulesRequest,
              io.github.panyam.agni.v1.webapi.BatchGetModulesResponse>(
                service, METHODID_BATCH_GET_MODULES)))
        .addMethod(
          getUpdateModuleMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.UpdateModuleRequest,
              io.github.panyam.agni.v1.webapi.Module>(
                service, METHODID_UPDATE_MODULE)))
        .addMethod(
          getDeleteModuleMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.DeleteModuleRequest,
              com.google.protobuf.Empty>(
                service, METHODID_DELETE_MODULE)))
        .build();
  }

  private static abstract class ModuleServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoFileDescriptorSupplier, io.grpc.protobuf.ProtoServiceDescriptorSupplier {
    ModuleServiceBaseDescriptorSupplier() {}

    @java.lang.Override
    public com.google.protobuf.Descriptors.FileDescriptor getFileDescriptor() {
      return io.github.panyam.agni.v1.webapi.ModulesProto.getDescriptor();
    }

    @java.lang.Override
    public com.google.protobuf.Descriptors.ServiceDescriptor getServiceDescriptor() {
      return getFileDescriptor().findServiceByName("ModuleService");
    }
  }

  private static final class ModuleServiceFileDescriptorSupplier
      extends ModuleServiceBaseDescriptorSupplier {
    ModuleServiceFileDescriptorSupplier() {}
  }

  private static final class ModuleServiceMethodDescriptorSupplier
      extends ModuleServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoMethodDescriptorSupplier {
    private final java.lang.String methodName;

    ModuleServiceMethodDescriptorSupplier(java.lang.String methodName) {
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
      synchronized (ModuleServiceGrpc.class) {
        result = serviceDescriptor;
        if (result == null) {
          serviceDescriptor = result = io.grpc.ServiceDescriptor.newBuilder(SERVICE_NAME)
              .setSchemaDescriptor(new ModuleServiceFileDescriptorSupplier())
              .addMethod(getCreateModuleMethod())
              .addMethod(getGetModuleMethod())
              .addMethod(getListModulesMethod())
              .addMethod(getBatchGetModulesMethod())
              .addMethod(getUpdateModuleMethod())
              .addMethod(getDeleteModuleMethod())
              .build();
        }
      }
    }
    return result;
  }
}
