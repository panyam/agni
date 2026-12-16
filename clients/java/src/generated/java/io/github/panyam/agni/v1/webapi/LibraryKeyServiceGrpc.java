package io.github.panyam.agni.v1.webapi;

import static io.grpc.MethodDescriptor.generateFullMethodName;

/**
 * <pre>
 * LibraryKeyService edits "libraries/{library}/keys/{key}": the property keys a library's lexicon
 * declares, which its assignments may set. A list is in key order.
 * </pre>
 */
@io.grpc.stub.annotations.GrpcGenerated
public final class LibraryKeyServiceGrpc {

  private LibraryKeyServiceGrpc() {}

  public static final java.lang.String SERVICE_NAME = "agni.v1.webapi.LibraryKeyService";

  // Static method descriptors that strictly reflect the proto.
  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetLibraryKeyRequest,
      io.github.panyam.agni.v1.webapi.LibraryKey> getGetLibraryKeyMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetLibraryKey",
      requestType = io.github.panyam.agni.v1.webapi.GetLibraryKeyRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.LibraryKey.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetLibraryKeyRequest,
      io.github.panyam.agni.v1.webapi.LibraryKey> getGetLibraryKeyMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetLibraryKeyRequest, io.github.panyam.agni.v1.webapi.LibraryKey> getGetLibraryKeyMethod;
    if ((getGetLibraryKeyMethod = LibraryKeyServiceGrpc.getGetLibraryKeyMethod) == null) {
      synchronized (LibraryKeyServiceGrpc.class) {
        if ((getGetLibraryKeyMethod = LibraryKeyServiceGrpc.getGetLibraryKeyMethod) == null) {
          LibraryKeyServiceGrpc.getGetLibraryKeyMethod = getGetLibraryKeyMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetLibraryKeyRequest, io.github.panyam.agni.v1.webapi.LibraryKey>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetLibraryKey"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetLibraryKeyRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.LibraryKey.getDefaultInstance()))
              .setSchemaDescriptor(new LibraryKeyServiceMethodDescriptorSupplier("GetLibraryKey"))
              .build();
        }
      }
    }
    return getGetLibraryKeyMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListLibraryKeysRequest,
      io.github.panyam.agni.v1.webapi.ListLibraryKeysResponse> getListLibraryKeysMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListLibraryKeys",
      requestType = io.github.panyam.agni.v1.webapi.ListLibraryKeysRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListLibraryKeysResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListLibraryKeysRequest,
      io.github.panyam.agni.v1.webapi.ListLibraryKeysResponse> getListLibraryKeysMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListLibraryKeysRequest, io.github.panyam.agni.v1.webapi.ListLibraryKeysResponse> getListLibraryKeysMethod;
    if ((getListLibraryKeysMethod = LibraryKeyServiceGrpc.getListLibraryKeysMethod) == null) {
      synchronized (LibraryKeyServiceGrpc.class) {
        if ((getListLibraryKeysMethod = LibraryKeyServiceGrpc.getListLibraryKeysMethod) == null) {
          LibraryKeyServiceGrpc.getListLibraryKeysMethod = getListLibraryKeysMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListLibraryKeysRequest, io.github.panyam.agni.v1.webapi.ListLibraryKeysResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListLibraryKeys"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListLibraryKeysRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListLibraryKeysResponse.getDefaultInstance()))
              .setSchemaDescriptor(new LibraryKeyServiceMethodDescriptorSupplier("ListLibraryKeys"))
              .build();
        }
      }
    }
    return getListLibraryKeysMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetLibraryKeysRequest,
      io.github.panyam.agni.v1.webapi.BatchGetLibraryKeysResponse> getBatchGetLibraryKeysMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "BatchGetLibraryKeys",
      requestType = io.github.panyam.agni.v1.webapi.BatchGetLibraryKeysRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.BatchGetLibraryKeysResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetLibraryKeysRequest,
      io.github.panyam.agni.v1.webapi.BatchGetLibraryKeysResponse> getBatchGetLibraryKeysMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetLibraryKeysRequest, io.github.panyam.agni.v1.webapi.BatchGetLibraryKeysResponse> getBatchGetLibraryKeysMethod;
    if ((getBatchGetLibraryKeysMethod = LibraryKeyServiceGrpc.getBatchGetLibraryKeysMethod) == null) {
      synchronized (LibraryKeyServiceGrpc.class) {
        if ((getBatchGetLibraryKeysMethod = LibraryKeyServiceGrpc.getBatchGetLibraryKeysMethod) == null) {
          LibraryKeyServiceGrpc.getBatchGetLibraryKeysMethod = getBatchGetLibraryKeysMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.BatchGetLibraryKeysRequest, io.github.panyam.agni.v1.webapi.BatchGetLibraryKeysResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "BatchGetLibraryKeys"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchGetLibraryKeysRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchGetLibraryKeysResponse.getDefaultInstance()))
              .setSchemaDescriptor(new LibraryKeyServiceMethodDescriptorSupplier("BatchGetLibraryKeys"))
              .build();
        }
      }
    }
    return getBatchGetLibraryKeysMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateLibraryKeyRequest,
      io.github.panyam.agni.v1.webapi.LibraryKey> getCreateLibraryKeyMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "CreateLibraryKey",
      requestType = io.github.panyam.agni.v1.webapi.CreateLibraryKeyRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.LibraryKey.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateLibraryKeyRequest,
      io.github.panyam.agni.v1.webapi.LibraryKey> getCreateLibraryKeyMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateLibraryKeyRequest, io.github.panyam.agni.v1.webapi.LibraryKey> getCreateLibraryKeyMethod;
    if ((getCreateLibraryKeyMethod = LibraryKeyServiceGrpc.getCreateLibraryKeyMethod) == null) {
      synchronized (LibraryKeyServiceGrpc.class) {
        if ((getCreateLibraryKeyMethod = LibraryKeyServiceGrpc.getCreateLibraryKeyMethod) == null) {
          LibraryKeyServiceGrpc.getCreateLibraryKeyMethod = getCreateLibraryKeyMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.CreateLibraryKeyRequest, io.github.panyam.agni.v1.webapi.LibraryKey>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "CreateLibraryKey"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.CreateLibraryKeyRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.LibraryKey.getDefaultInstance()))
              .setSchemaDescriptor(new LibraryKeyServiceMethodDescriptorSupplier("CreateLibraryKey"))
              .build();
        }
      }
    }
    return getCreateLibraryKeyMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateLibraryKeyRequest,
      io.github.panyam.agni.v1.webapi.LibraryKey> getUpdateLibraryKeyMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "UpdateLibraryKey",
      requestType = io.github.panyam.agni.v1.webapi.UpdateLibraryKeyRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.LibraryKey.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateLibraryKeyRequest,
      io.github.panyam.agni.v1.webapi.LibraryKey> getUpdateLibraryKeyMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateLibraryKeyRequest, io.github.panyam.agni.v1.webapi.LibraryKey> getUpdateLibraryKeyMethod;
    if ((getUpdateLibraryKeyMethod = LibraryKeyServiceGrpc.getUpdateLibraryKeyMethod) == null) {
      synchronized (LibraryKeyServiceGrpc.class) {
        if ((getUpdateLibraryKeyMethod = LibraryKeyServiceGrpc.getUpdateLibraryKeyMethod) == null) {
          LibraryKeyServiceGrpc.getUpdateLibraryKeyMethod = getUpdateLibraryKeyMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.UpdateLibraryKeyRequest, io.github.panyam.agni.v1.webapi.LibraryKey>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "UpdateLibraryKey"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.UpdateLibraryKeyRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.LibraryKey.getDefaultInstance()))
              .setSchemaDescriptor(new LibraryKeyServiceMethodDescriptorSupplier("UpdateLibraryKey"))
              .build();
        }
      }
    }
    return getUpdateLibraryKeyMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteLibraryKeyRequest,
      com.google.protobuf.Empty> getDeleteLibraryKeyMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "DeleteLibraryKey",
      requestType = io.github.panyam.agni.v1.webapi.DeleteLibraryKeyRequest.class,
      responseType = com.google.protobuf.Empty.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteLibraryKeyRequest,
      com.google.protobuf.Empty> getDeleteLibraryKeyMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteLibraryKeyRequest, com.google.protobuf.Empty> getDeleteLibraryKeyMethod;
    if ((getDeleteLibraryKeyMethod = LibraryKeyServiceGrpc.getDeleteLibraryKeyMethod) == null) {
      synchronized (LibraryKeyServiceGrpc.class) {
        if ((getDeleteLibraryKeyMethod = LibraryKeyServiceGrpc.getDeleteLibraryKeyMethod) == null) {
          LibraryKeyServiceGrpc.getDeleteLibraryKeyMethod = getDeleteLibraryKeyMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.DeleteLibraryKeyRequest, com.google.protobuf.Empty>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "DeleteLibraryKey"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.DeleteLibraryKeyRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  com.google.protobuf.Empty.getDefaultInstance()))
              .setSchemaDescriptor(new LibraryKeyServiceMethodDescriptorSupplier("DeleteLibraryKey"))
              .build();
        }
      }
    }
    return getDeleteLibraryKeyMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateLibraryKeysRequest,
      io.github.panyam.agni.v1.webapi.BatchUpdateLibraryKeysResponse> getBatchUpdateLibraryKeysMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "BatchUpdateLibraryKeys",
      requestType = io.github.panyam.agni.v1.webapi.BatchUpdateLibraryKeysRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.BatchUpdateLibraryKeysResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateLibraryKeysRequest,
      io.github.panyam.agni.v1.webapi.BatchUpdateLibraryKeysResponse> getBatchUpdateLibraryKeysMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateLibraryKeysRequest, io.github.panyam.agni.v1.webapi.BatchUpdateLibraryKeysResponse> getBatchUpdateLibraryKeysMethod;
    if ((getBatchUpdateLibraryKeysMethod = LibraryKeyServiceGrpc.getBatchUpdateLibraryKeysMethod) == null) {
      synchronized (LibraryKeyServiceGrpc.class) {
        if ((getBatchUpdateLibraryKeysMethod = LibraryKeyServiceGrpc.getBatchUpdateLibraryKeysMethod) == null) {
          LibraryKeyServiceGrpc.getBatchUpdateLibraryKeysMethod = getBatchUpdateLibraryKeysMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.BatchUpdateLibraryKeysRequest, io.github.panyam.agni.v1.webapi.BatchUpdateLibraryKeysResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "BatchUpdateLibraryKeys"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchUpdateLibraryKeysRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchUpdateLibraryKeysResponse.getDefaultInstance()))
              .setSchemaDescriptor(new LibraryKeyServiceMethodDescriptorSupplier("BatchUpdateLibraryKeys"))
              .build();
        }
      }
    }
    return getBatchUpdateLibraryKeysMethod;
  }

  /**
   * Creates a new async stub that supports all call types for the service
   */
  public static LibraryKeyServiceStub newStub(io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<LibraryKeyServiceStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<LibraryKeyServiceStub>() {
        @java.lang.Override
        public LibraryKeyServiceStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new LibraryKeyServiceStub(channel, callOptions);
        }
      };
    return LibraryKeyServiceStub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports all types of calls on the service
   */
  public static LibraryKeyServiceBlockingV2Stub newBlockingV2Stub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<LibraryKeyServiceBlockingV2Stub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<LibraryKeyServiceBlockingV2Stub>() {
        @java.lang.Override
        public LibraryKeyServiceBlockingV2Stub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new LibraryKeyServiceBlockingV2Stub(channel, callOptions);
        }
      };
    return LibraryKeyServiceBlockingV2Stub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports unary and streaming output calls on the service
   */
  public static LibraryKeyServiceBlockingStub newBlockingStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<LibraryKeyServiceBlockingStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<LibraryKeyServiceBlockingStub>() {
        @java.lang.Override
        public LibraryKeyServiceBlockingStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new LibraryKeyServiceBlockingStub(channel, callOptions);
        }
      };
    return LibraryKeyServiceBlockingStub.newStub(factory, channel);
  }

  /**
   * Creates a new ListenableFuture-style stub that supports unary calls on the service
   */
  public static LibraryKeyServiceFutureStub newFutureStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<LibraryKeyServiceFutureStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<LibraryKeyServiceFutureStub>() {
        @java.lang.Override
        public LibraryKeyServiceFutureStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new LibraryKeyServiceFutureStub(channel, callOptions);
        }
      };
    return LibraryKeyServiceFutureStub.newStub(factory, channel);
  }

  /**
   * <pre>
   * LibraryKeyService edits "libraries/{library}/keys/{key}": the property keys a library's lexicon
   * declares, which its assignments may set. A list is in key order.
   * </pre>
   */
  public interface AsyncService {

    /**
     * <pre>
     * GetLibraryKey returns one key. One the library does not declare is NOT_FOUND.
     * </pre>
     */
    default void getLibraryKey(io.github.panyam.agni.v1.webapi.GetLibraryKeyRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryKey> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetLibraryKeyMethod(), responseObserver);
    }

    /**
     * <pre>
     * ListLibraryKeys lists the keys a library's lexicon declares, by name.
     * </pre>
     */
    default void listLibraryKeys(io.github.panyam.agni.v1.webapi.ListLibraryKeysRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListLibraryKeysResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListLibraryKeysMethod(), responseObserver);
    }

    /**
     * <pre>
     * BatchGetLibraryKeys returns the keys names lists, in that order. A key the library does not declare
     * fails the batch with NOT_FOUND.
     * </pre>
     */
    default void batchGetLibraryKeys(io.github.panyam.agni.v1.webapi.BatchGetLibraryKeysRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetLibraryKeysResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getBatchGetLibraryKeysMethod(), responseObserver);
    }

    /**
     * <pre>
     * CreateLibraryKey declares a key, in the draft. A key_id the draft's library already declares is
     * ALREADY_EXISTS.
     * </pre>
     */
    default void createLibraryKey(io.github.panyam.agni.v1.webapi.CreateLibraryKeyRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryKey> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getCreateLibraryKeyMethod(), responseObserver);
    }

    /**
     * <pre>
     * UpdateLibraryKey writes the fields update_mask names, in the draft. An empty mask replaces the
     * whole key. A key the draft's library does not declare is NOT_FOUND, unless allow_missing declares
     * it.
     * </pre>
     */
    default void updateLibraryKey(io.github.panyam.agni.v1.webapi.UpdateLibraryKeyRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryKey> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getUpdateLibraryKeyMethod(), responseObserver);
    }

    /**
     * <pre>
     * DeleteLibraryKey removes a key, in the draft. One the draft's library does not declare is
     * NOT_FOUND. An assignment that still sets the key makes the write INVALID_ARGUMENT.
     * </pre>
     */
    default void deleteLibraryKey(io.github.panyam.agni.v1.webapi.DeleteLibraryKeyRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getDeleteLibraryKeyMethod(), responseObserver);
    }

    /**
     * <pre>
     * BatchUpdateLibraryKeys applies several updates to one draft, in order, as one write.
     * </pre>
     */
    default void batchUpdateLibraryKeys(io.github.panyam.agni.v1.webapi.BatchUpdateLibraryKeysRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchUpdateLibraryKeysResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getBatchUpdateLibraryKeysMethod(), responseObserver);
    }
  }

  /**
   * Base class for the server implementation of the service LibraryKeyService.
   * <pre>
   * LibraryKeyService edits "libraries/{library}/keys/{key}": the property keys a library's lexicon
   * declares, which its assignments may set. A list is in key order.
   * </pre>
   */
  public static abstract class LibraryKeyServiceImplBase
      implements io.grpc.BindableService, AsyncService {

    @java.lang.Override public final io.grpc.ServerServiceDefinition bindService() {
      return LibraryKeyServiceGrpc.bindService(this);
    }
  }

  /**
   * A stub to allow clients to do asynchronous rpc calls to service LibraryKeyService.
   * <pre>
   * LibraryKeyService edits "libraries/{library}/keys/{key}": the property keys a library's lexicon
   * declares, which its assignments may set. A list is in key order.
   * </pre>
   */
  public static final class LibraryKeyServiceStub
      extends io.grpc.stub.AbstractAsyncStub<LibraryKeyServiceStub> {
    private LibraryKeyServiceStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected LibraryKeyServiceStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new LibraryKeyServiceStub(channel, callOptions);
    }

    /**
     * <pre>
     * GetLibraryKey returns one key. One the library does not declare is NOT_FOUND.
     * </pre>
     */
    public void getLibraryKey(io.github.panyam.agni.v1.webapi.GetLibraryKeyRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryKey> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetLibraryKeyMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ListLibraryKeys lists the keys a library's lexicon declares, by name.
     * </pre>
     */
    public void listLibraryKeys(io.github.panyam.agni.v1.webapi.ListLibraryKeysRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListLibraryKeysResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListLibraryKeysMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * BatchGetLibraryKeys returns the keys names lists, in that order. A key the library does not declare
     * fails the batch with NOT_FOUND.
     * </pre>
     */
    public void batchGetLibraryKeys(io.github.panyam.agni.v1.webapi.BatchGetLibraryKeysRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetLibraryKeysResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getBatchGetLibraryKeysMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * CreateLibraryKey declares a key, in the draft. A key_id the draft's library already declares is
     * ALREADY_EXISTS.
     * </pre>
     */
    public void createLibraryKey(io.github.panyam.agni.v1.webapi.CreateLibraryKeyRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryKey> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getCreateLibraryKeyMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * UpdateLibraryKey writes the fields update_mask names, in the draft. An empty mask replaces the
     * whole key. A key the draft's library does not declare is NOT_FOUND, unless allow_missing declares
     * it.
     * </pre>
     */
    public void updateLibraryKey(io.github.panyam.agni.v1.webapi.UpdateLibraryKeyRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryKey> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getUpdateLibraryKeyMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * DeleteLibraryKey removes a key, in the draft. One the draft's library does not declare is
     * NOT_FOUND. An assignment that still sets the key makes the write INVALID_ARGUMENT.
     * </pre>
     */
    public void deleteLibraryKey(io.github.panyam.agni.v1.webapi.DeleteLibraryKeyRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getDeleteLibraryKeyMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * BatchUpdateLibraryKeys applies several updates to one draft, in order, as one write.
     * </pre>
     */
    public void batchUpdateLibraryKeys(io.github.panyam.agni.v1.webapi.BatchUpdateLibraryKeysRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchUpdateLibraryKeysResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getBatchUpdateLibraryKeysMethod(), getCallOptions()), request, responseObserver);
    }
  }

  /**
   * A stub to allow clients to do synchronous rpc calls to service LibraryKeyService.
   * <pre>
   * LibraryKeyService edits "libraries/{library}/keys/{key}": the property keys a library's lexicon
   * declares, which its assignments may set. A list is in key order.
   * </pre>
   */
  public static final class LibraryKeyServiceBlockingV2Stub
      extends io.grpc.stub.AbstractBlockingStub<LibraryKeyServiceBlockingV2Stub> {
    private LibraryKeyServiceBlockingV2Stub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected LibraryKeyServiceBlockingV2Stub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new LibraryKeyServiceBlockingV2Stub(channel, callOptions);
    }

    /**
     * <pre>
     * GetLibraryKey returns one key. One the library does not declare is NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LibraryKey getLibraryKey(io.github.panyam.agni.v1.webapi.GetLibraryKeyRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetLibraryKeyMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListLibraryKeys lists the keys a library's lexicon declares, by name.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListLibraryKeysResponse listLibraryKeys(io.github.panyam.agni.v1.webapi.ListLibraryKeysRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListLibraryKeysMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchGetLibraryKeys returns the keys names lists, in that order. A key the library does not declare
     * fails the batch with NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchGetLibraryKeysResponse batchGetLibraryKeys(io.github.panyam.agni.v1.webapi.BatchGetLibraryKeysRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getBatchGetLibraryKeysMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * CreateLibraryKey declares a key, in the draft. A key_id the draft's library already declares is
     * ALREADY_EXISTS.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LibraryKey createLibraryKey(io.github.panyam.agni.v1.webapi.CreateLibraryKeyRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getCreateLibraryKeyMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateLibraryKey writes the fields update_mask names, in the draft. An empty mask replaces the
     * whole key. A key the draft's library does not declare is NOT_FOUND, unless allow_missing declares
     * it.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LibraryKey updateLibraryKey(io.github.panyam.agni.v1.webapi.UpdateLibraryKeyRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getUpdateLibraryKeyMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteLibraryKey removes a key, in the draft. One the draft's library does not declare is
     * NOT_FOUND. An assignment that still sets the key makes the write INVALID_ARGUMENT.
     * </pre>
     */
    public com.google.protobuf.Empty deleteLibraryKey(io.github.panyam.agni.v1.webapi.DeleteLibraryKeyRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getDeleteLibraryKeyMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchUpdateLibraryKeys applies several updates to one draft, in order, as one write.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchUpdateLibraryKeysResponse batchUpdateLibraryKeys(io.github.panyam.agni.v1.webapi.BatchUpdateLibraryKeysRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getBatchUpdateLibraryKeysMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do limited synchronous rpc calls to service LibraryKeyService.
   * <pre>
   * LibraryKeyService edits "libraries/{library}/keys/{key}": the property keys a library's lexicon
   * declares, which its assignments may set. A list is in key order.
   * </pre>
   */
  public static final class LibraryKeyServiceBlockingStub
      extends io.grpc.stub.AbstractBlockingStub<LibraryKeyServiceBlockingStub> {
    private LibraryKeyServiceBlockingStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected LibraryKeyServiceBlockingStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new LibraryKeyServiceBlockingStub(channel, callOptions);
    }

    /**
     * <pre>
     * GetLibraryKey returns one key. One the library does not declare is NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LibraryKey getLibraryKey(io.github.panyam.agni.v1.webapi.GetLibraryKeyRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetLibraryKeyMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListLibraryKeys lists the keys a library's lexicon declares, by name.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListLibraryKeysResponse listLibraryKeys(io.github.panyam.agni.v1.webapi.ListLibraryKeysRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListLibraryKeysMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchGetLibraryKeys returns the keys names lists, in that order. A key the library does not declare
     * fails the batch with NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchGetLibraryKeysResponse batchGetLibraryKeys(io.github.panyam.agni.v1.webapi.BatchGetLibraryKeysRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getBatchGetLibraryKeysMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * CreateLibraryKey declares a key, in the draft. A key_id the draft's library already declares is
     * ALREADY_EXISTS.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LibraryKey createLibraryKey(io.github.panyam.agni.v1.webapi.CreateLibraryKeyRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getCreateLibraryKeyMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateLibraryKey writes the fields update_mask names, in the draft. An empty mask replaces the
     * whole key. A key the draft's library does not declare is NOT_FOUND, unless allow_missing declares
     * it.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LibraryKey updateLibraryKey(io.github.panyam.agni.v1.webapi.UpdateLibraryKeyRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getUpdateLibraryKeyMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteLibraryKey removes a key, in the draft. One the draft's library does not declare is
     * NOT_FOUND. An assignment that still sets the key makes the write INVALID_ARGUMENT.
     * </pre>
     */
    public com.google.protobuf.Empty deleteLibraryKey(io.github.panyam.agni.v1.webapi.DeleteLibraryKeyRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getDeleteLibraryKeyMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchUpdateLibraryKeys applies several updates to one draft, in order, as one write.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchUpdateLibraryKeysResponse batchUpdateLibraryKeys(io.github.panyam.agni.v1.webapi.BatchUpdateLibraryKeysRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getBatchUpdateLibraryKeysMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do ListenableFuture-style rpc calls to service LibraryKeyService.
   * <pre>
   * LibraryKeyService edits "libraries/{library}/keys/{key}": the property keys a library's lexicon
   * declares, which its assignments may set. A list is in key order.
   * </pre>
   */
  public static final class LibraryKeyServiceFutureStub
      extends io.grpc.stub.AbstractFutureStub<LibraryKeyServiceFutureStub> {
    private LibraryKeyServiceFutureStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected LibraryKeyServiceFutureStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new LibraryKeyServiceFutureStub(channel, callOptions);
    }

    /**
     * <pre>
     * GetLibraryKey returns one key. One the library does not declare is NOT_FOUND.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.LibraryKey> getLibraryKey(
        io.github.panyam.agni.v1.webapi.GetLibraryKeyRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetLibraryKeyMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ListLibraryKeys lists the keys a library's lexicon declares, by name.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListLibraryKeysResponse> listLibraryKeys(
        io.github.panyam.agni.v1.webapi.ListLibraryKeysRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListLibraryKeysMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * BatchGetLibraryKeys returns the keys names lists, in that order. A key the library does not declare
     * fails the batch with NOT_FOUND.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.BatchGetLibraryKeysResponse> batchGetLibraryKeys(
        io.github.panyam.agni.v1.webapi.BatchGetLibraryKeysRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getBatchGetLibraryKeysMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * CreateLibraryKey declares a key, in the draft. A key_id the draft's library already declares is
     * ALREADY_EXISTS.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.LibraryKey> createLibraryKey(
        io.github.panyam.agni.v1.webapi.CreateLibraryKeyRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getCreateLibraryKeyMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * UpdateLibraryKey writes the fields update_mask names, in the draft. An empty mask replaces the
     * whole key. A key the draft's library does not declare is NOT_FOUND, unless allow_missing declares
     * it.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.LibraryKey> updateLibraryKey(
        io.github.panyam.agni.v1.webapi.UpdateLibraryKeyRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getUpdateLibraryKeyMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * DeleteLibraryKey removes a key, in the draft. One the draft's library does not declare is
     * NOT_FOUND. An assignment that still sets the key makes the write INVALID_ARGUMENT.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<com.google.protobuf.Empty> deleteLibraryKey(
        io.github.panyam.agni.v1.webapi.DeleteLibraryKeyRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getDeleteLibraryKeyMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * BatchUpdateLibraryKeys applies several updates to one draft, in order, as one write.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.BatchUpdateLibraryKeysResponse> batchUpdateLibraryKeys(
        io.github.panyam.agni.v1.webapi.BatchUpdateLibraryKeysRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getBatchUpdateLibraryKeysMethod(), getCallOptions()), request);
    }
  }

  private static final int METHODID_GET_LIBRARY_KEY = 0;
  private static final int METHODID_LIST_LIBRARY_KEYS = 1;
  private static final int METHODID_BATCH_GET_LIBRARY_KEYS = 2;
  private static final int METHODID_CREATE_LIBRARY_KEY = 3;
  private static final int METHODID_UPDATE_LIBRARY_KEY = 4;
  private static final int METHODID_DELETE_LIBRARY_KEY = 5;
  private static final int METHODID_BATCH_UPDATE_LIBRARY_KEYS = 6;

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
        case METHODID_GET_LIBRARY_KEY:
          serviceImpl.getLibraryKey((io.github.panyam.agni.v1.webapi.GetLibraryKeyRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryKey>) responseObserver);
          break;
        case METHODID_LIST_LIBRARY_KEYS:
          serviceImpl.listLibraryKeys((io.github.panyam.agni.v1.webapi.ListLibraryKeysRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListLibraryKeysResponse>) responseObserver);
          break;
        case METHODID_BATCH_GET_LIBRARY_KEYS:
          serviceImpl.batchGetLibraryKeys((io.github.panyam.agni.v1.webapi.BatchGetLibraryKeysRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetLibraryKeysResponse>) responseObserver);
          break;
        case METHODID_CREATE_LIBRARY_KEY:
          serviceImpl.createLibraryKey((io.github.panyam.agni.v1.webapi.CreateLibraryKeyRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryKey>) responseObserver);
          break;
        case METHODID_UPDATE_LIBRARY_KEY:
          serviceImpl.updateLibraryKey((io.github.panyam.agni.v1.webapi.UpdateLibraryKeyRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryKey>) responseObserver);
          break;
        case METHODID_DELETE_LIBRARY_KEY:
          serviceImpl.deleteLibraryKey((io.github.panyam.agni.v1.webapi.DeleteLibraryKeyRequest) request,
              (io.grpc.stub.StreamObserver<com.google.protobuf.Empty>) responseObserver);
          break;
        case METHODID_BATCH_UPDATE_LIBRARY_KEYS:
          serviceImpl.batchUpdateLibraryKeys((io.github.panyam.agni.v1.webapi.BatchUpdateLibraryKeysRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchUpdateLibraryKeysResponse>) responseObserver);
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
          getGetLibraryKeyMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetLibraryKeyRequest,
              io.github.panyam.agni.v1.webapi.LibraryKey>(
                service, METHODID_GET_LIBRARY_KEY)))
        .addMethod(
          getListLibraryKeysMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListLibraryKeysRequest,
              io.github.panyam.agni.v1.webapi.ListLibraryKeysResponse>(
                service, METHODID_LIST_LIBRARY_KEYS)))
        .addMethod(
          getBatchGetLibraryKeysMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.BatchGetLibraryKeysRequest,
              io.github.panyam.agni.v1.webapi.BatchGetLibraryKeysResponse>(
                service, METHODID_BATCH_GET_LIBRARY_KEYS)))
        .addMethod(
          getCreateLibraryKeyMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.CreateLibraryKeyRequest,
              io.github.panyam.agni.v1.webapi.LibraryKey>(
                service, METHODID_CREATE_LIBRARY_KEY)))
        .addMethod(
          getUpdateLibraryKeyMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.UpdateLibraryKeyRequest,
              io.github.panyam.agni.v1.webapi.LibraryKey>(
                service, METHODID_UPDATE_LIBRARY_KEY)))
        .addMethod(
          getDeleteLibraryKeyMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.DeleteLibraryKeyRequest,
              com.google.protobuf.Empty>(
                service, METHODID_DELETE_LIBRARY_KEY)))
        .addMethod(
          getBatchUpdateLibraryKeysMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.BatchUpdateLibraryKeysRequest,
              io.github.panyam.agni.v1.webapi.BatchUpdateLibraryKeysResponse>(
                service, METHODID_BATCH_UPDATE_LIBRARY_KEYS)))
        .build();
  }

  private static abstract class LibraryKeyServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoFileDescriptorSupplier, io.grpc.protobuf.ProtoServiceDescriptorSupplier {
    LibraryKeyServiceBaseDescriptorSupplier() {}

    @java.lang.Override
    public com.google.protobuf.Descriptors.FileDescriptor getFileDescriptor() {
      return io.github.panyam.agni.v1.webapi.LibrarySectionsProto.getDescriptor();
    }

    @java.lang.Override
    public com.google.protobuf.Descriptors.ServiceDescriptor getServiceDescriptor() {
      return getFileDescriptor().findServiceByName("LibraryKeyService");
    }
  }

  private static final class LibraryKeyServiceFileDescriptorSupplier
      extends LibraryKeyServiceBaseDescriptorSupplier {
    LibraryKeyServiceFileDescriptorSupplier() {}
  }

  private static final class LibraryKeyServiceMethodDescriptorSupplier
      extends LibraryKeyServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoMethodDescriptorSupplier {
    private final java.lang.String methodName;

    LibraryKeyServiceMethodDescriptorSupplier(java.lang.String methodName) {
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
      synchronized (LibraryKeyServiceGrpc.class) {
        result = serviceDescriptor;
        if (result == null) {
          serviceDescriptor = result = io.grpc.ServiceDescriptor.newBuilder(SERVICE_NAME)
              .setSchemaDescriptor(new LibraryKeyServiceFileDescriptorSupplier())
              .addMethod(getGetLibraryKeyMethod())
              .addMethod(getListLibraryKeysMethod())
              .addMethod(getBatchGetLibraryKeysMethod())
              .addMethod(getCreateLibraryKeyMethod())
              .addMethod(getUpdateLibraryKeyMethod())
              .addMethod(getDeleteLibraryKeyMethod())
              .addMethod(getBatchUpdateLibraryKeysMethod())
              .build();
        }
      }
    }
    return result;
  }
}
