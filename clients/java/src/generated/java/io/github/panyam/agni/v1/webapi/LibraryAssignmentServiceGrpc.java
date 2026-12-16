package io.github.panyam.agni.v1.webapi;

import static io.grpc.MethodDescriptor.generateFullMethodName;

/**
 * <pre>
 * LibraryAssignmentService edits "libraries/{library}/assignments/{assignment}": the assignments of a
 * library's lexicon, which stamp properties on the nets they select. A list keeps the lexicon's own
 * order, since an earlier assignment's claims come first.
 * </pre>
 */
@io.grpc.stub.annotations.GrpcGenerated
public final class LibraryAssignmentServiceGrpc {

  private LibraryAssignmentServiceGrpc() {}

  public static final java.lang.String SERVICE_NAME = "agni.v1.webapi.LibraryAssignmentService";

  // Static method descriptors that strictly reflect the proto.
  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetLibraryAssignmentRequest,
      io.github.panyam.agni.v1.webapi.LibraryAssignment> getGetLibraryAssignmentMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetLibraryAssignment",
      requestType = io.github.panyam.agni.v1.webapi.GetLibraryAssignmentRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.LibraryAssignment.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetLibraryAssignmentRequest,
      io.github.panyam.agni.v1.webapi.LibraryAssignment> getGetLibraryAssignmentMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetLibraryAssignmentRequest, io.github.panyam.agni.v1.webapi.LibraryAssignment> getGetLibraryAssignmentMethod;
    if ((getGetLibraryAssignmentMethod = LibraryAssignmentServiceGrpc.getGetLibraryAssignmentMethod) == null) {
      synchronized (LibraryAssignmentServiceGrpc.class) {
        if ((getGetLibraryAssignmentMethod = LibraryAssignmentServiceGrpc.getGetLibraryAssignmentMethod) == null) {
          LibraryAssignmentServiceGrpc.getGetLibraryAssignmentMethod = getGetLibraryAssignmentMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetLibraryAssignmentRequest, io.github.panyam.agni.v1.webapi.LibraryAssignment>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetLibraryAssignment"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetLibraryAssignmentRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.LibraryAssignment.getDefaultInstance()))
              .setSchemaDescriptor(new LibraryAssignmentServiceMethodDescriptorSupplier("GetLibraryAssignment"))
              .build();
        }
      }
    }
    return getGetLibraryAssignmentMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsRequest,
      io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsResponse> getListLibraryAssignmentsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListLibraryAssignments",
      requestType = io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsRequest,
      io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsResponse> getListLibraryAssignmentsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsRequest, io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsResponse> getListLibraryAssignmentsMethod;
    if ((getListLibraryAssignmentsMethod = LibraryAssignmentServiceGrpc.getListLibraryAssignmentsMethod) == null) {
      synchronized (LibraryAssignmentServiceGrpc.class) {
        if ((getListLibraryAssignmentsMethod = LibraryAssignmentServiceGrpc.getListLibraryAssignmentsMethod) == null) {
          LibraryAssignmentServiceGrpc.getListLibraryAssignmentsMethod = getListLibraryAssignmentsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsRequest, io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListLibraryAssignments"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new LibraryAssignmentServiceMethodDescriptorSupplier("ListLibraryAssignments"))
              .build();
        }
      }
    }
    return getListLibraryAssignmentsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetLibraryAssignmentsRequest,
      io.github.panyam.agni.v1.webapi.BatchGetLibraryAssignmentsResponse> getBatchGetLibraryAssignmentsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "BatchGetLibraryAssignments",
      requestType = io.github.panyam.agni.v1.webapi.BatchGetLibraryAssignmentsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.BatchGetLibraryAssignmentsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetLibraryAssignmentsRequest,
      io.github.panyam.agni.v1.webapi.BatchGetLibraryAssignmentsResponse> getBatchGetLibraryAssignmentsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetLibraryAssignmentsRequest, io.github.panyam.agni.v1.webapi.BatchGetLibraryAssignmentsResponse> getBatchGetLibraryAssignmentsMethod;
    if ((getBatchGetLibraryAssignmentsMethod = LibraryAssignmentServiceGrpc.getBatchGetLibraryAssignmentsMethod) == null) {
      synchronized (LibraryAssignmentServiceGrpc.class) {
        if ((getBatchGetLibraryAssignmentsMethod = LibraryAssignmentServiceGrpc.getBatchGetLibraryAssignmentsMethod) == null) {
          LibraryAssignmentServiceGrpc.getBatchGetLibraryAssignmentsMethod = getBatchGetLibraryAssignmentsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.BatchGetLibraryAssignmentsRequest, io.github.panyam.agni.v1.webapi.BatchGetLibraryAssignmentsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "BatchGetLibraryAssignments"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchGetLibraryAssignmentsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchGetLibraryAssignmentsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new LibraryAssignmentServiceMethodDescriptorSupplier("BatchGetLibraryAssignments"))
              .build();
        }
      }
    }
    return getBatchGetLibraryAssignmentsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateLibraryAssignmentRequest,
      io.github.panyam.agni.v1.webapi.LibraryAssignment> getCreateLibraryAssignmentMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "CreateLibraryAssignment",
      requestType = io.github.panyam.agni.v1.webapi.CreateLibraryAssignmentRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.LibraryAssignment.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateLibraryAssignmentRequest,
      io.github.panyam.agni.v1.webapi.LibraryAssignment> getCreateLibraryAssignmentMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateLibraryAssignmentRequest, io.github.panyam.agni.v1.webapi.LibraryAssignment> getCreateLibraryAssignmentMethod;
    if ((getCreateLibraryAssignmentMethod = LibraryAssignmentServiceGrpc.getCreateLibraryAssignmentMethod) == null) {
      synchronized (LibraryAssignmentServiceGrpc.class) {
        if ((getCreateLibraryAssignmentMethod = LibraryAssignmentServiceGrpc.getCreateLibraryAssignmentMethod) == null) {
          LibraryAssignmentServiceGrpc.getCreateLibraryAssignmentMethod = getCreateLibraryAssignmentMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.CreateLibraryAssignmentRequest, io.github.panyam.agni.v1.webapi.LibraryAssignment>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "CreateLibraryAssignment"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.CreateLibraryAssignmentRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.LibraryAssignment.getDefaultInstance()))
              .setSchemaDescriptor(new LibraryAssignmentServiceMethodDescriptorSupplier("CreateLibraryAssignment"))
              .build();
        }
      }
    }
    return getCreateLibraryAssignmentMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateLibraryAssignmentRequest,
      io.github.panyam.agni.v1.webapi.LibraryAssignment> getUpdateLibraryAssignmentMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "UpdateLibraryAssignment",
      requestType = io.github.panyam.agni.v1.webapi.UpdateLibraryAssignmentRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.LibraryAssignment.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateLibraryAssignmentRequest,
      io.github.panyam.agni.v1.webapi.LibraryAssignment> getUpdateLibraryAssignmentMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateLibraryAssignmentRequest, io.github.panyam.agni.v1.webapi.LibraryAssignment> getUpdateLibraryAssignmentMethod;
    if ((getUpdateLibraryAssignmentMethod = LibraryAssignmentServiceGrpc.getUpdateLibraryAssignmentMethod) == null) {
      synchronized (LibraryAssignmentServiceGrpc.class) {
        if ((getUpdateLibraryAssignmentMethod = LibraryAssignmentServiceGrpc.getUpdateLibraryAssignmentMethod) == null) {
          LibraryAssignmentServiceGrpc.getUpdateLibraryAssignmentMethod = getUpdateLibraryAssignmentMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.UpdateLibraryAssignmentRequest, io.github.panyam.agni.v1.webapi.LibraryAssignment>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "UpdateLibraryAssignment"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.UpdateLibraryAssignmentRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.LibraryAssignment.getDefaultInstance()))
              .setSchemaDescriptor(new LibraryAssignmentServiceMethodDescriptorSupplier("UpdateLibraryAssignment"))
              .build();
        }
      }
    }
    return getUpdateLibraryAssignmentMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteLibraryAssignmentRequest,
      com.google.protobuf.Empty> getDeleteLibraryAssignmentMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "DeleteLibraryAssignment",
      requestType = io.github.panyam.agni.v1.webapi.DeleteLibraryAssignmentRequest.class,
      responseType = com.google.protobuf.Empty.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteLibraryAssignmentRequest,
      com.google.protobuf.Empty> getDeleteLibraryAssignmentMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteLibraryAssignmentRequest, com.google.protobuf.Empty> getDeleteLibraryAssignmentMethod;
    if ((getDeleteLibraryAssignmentMethod = LibraryAssignmentServiceGrpc.getDeleteLibraryAssignmentMethod) == null) {
      synchronized (LibraryAssignmentServiceGrpc.class) {
        if ((getDeleteLibraryAssignmentMethod = LibraryAssignmentServiceGrpc.getDeleteLibraryAssignmentMethod) == null) {
          LibraryAssignmentServiceGrpc.getDeleteLibraryAssignmentMethod = getDeleteLibraryAssignmentMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.DeleteLibraryAssignmentRequest, com.google.protobuf.Empty>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "DeleteLibraryAssignment"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.DeleteLibraryAssignmentRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  com.google.protobuf.Empty.getDefaultInstance()))
              .setSchemaDescriptor(new LibraryAssignmentServiceMethodDescriptorSupplier("DeleteLibraryAssignment"))
              .build();
        }
      }
    }
    return getDeleteLibraryAssignmentMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateLibraryAssignmentsRequest,
      io.github.panyam.agni.v1.webapi.BatchUpdateLibraryAssignmentsResponse> getBatchUpdateLibraryAssignmentsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "BatchUpdateLibraryAssignments",
      requestType = io.github.panyam.agni.v1.webapi.BatchUpdateLibraryAssignmentsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.BatchUpdateLibraryAssignmentsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateLibraryAssignmentsRequest,
      io.github.panyam.agni.v1.webapi.BatchUpdateLibraryAssignmentsResponse> getBatchUpdateLibraryAssignmentsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateLibraryAssignmentsRequest, io.github.panyam.agni.v1.webapi.BatchUpdateLibraryAssignmentsResponse> getBatchUpdateLibraryAssignmentsMethod;
    if ((getBatchUpdateLibraryAssignmentsMethod = LibraryAssignmentServiceGrpc.getBatchUpdateLibraryAssignmentsMethod) == null) {
      synchronized (LibraryAssignmentServiceGrpc.class) {
        if ((getBatchUpdateLibraryAssignmentsMethod = LibraryAssignmentServiceGrpc.getBatchUpdateLibraryAssignmentsMethod) == null) {
          LibraryAssignmentServiceGrpc.getBatchUpdateLibraryAssignmentsMethod = getBatchUpdateLibraryAssignmentsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.BatchUpdateLibraryAssignmentsRequest, io.github.panyam.agni.v1.webapi.BatchUpdateLibraryAssignmentsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "BatchUpdateLibraryAssignments"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchUpdateLibraryAssignmentsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchUpdateLibraryAssignmentsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new LibraryAssignmentServiceMethodDescriptorSupplier("BatchUpdateLibraryAssignments"))
              .build();
        }
      }
    }
    return getBatchUpdateLibraryAssignmentsMethod;
  }

  /**
   * Creates a new async stub that supports all call types for the service
   */
  public static LibraryAssignmentServiceStub newStub(io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<LibraryAssignmentServiceStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<LibraryAssignmentServiceStub>() {
        @java.lang.Override
        public LibraryAssignmentServiceStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new LibraryAssignmentServiceStub(channel, callOptions);
        }
      };
    return LibraryAssignmentServiceStub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports all types of calls on the service
   */
  public static LibraryAssignmentServiceBlockingV2Stub newBlockingV2Stub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<LibraryAssignmentServiceBlockingV2Stub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<LibraryAssignmentServiceBlockingV2Stub>() {
        @java.lang.Override
        public LibraryAssignmentServiceBlockingV2Stub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new LibraryAssignmentServiceBlockingV2Stub(channel, callOptions);
        }
      };
    return LibraryAssignmentServiceBlockingV2Stub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports unary and streaming output calls on the service
   */
  public static LibraryAssignmentServiceBlockingStub newBlockingStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<LibraryAssignmentServiceBlockingStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<LibraryAssignmentServiceBlockingStub>() {
        @java.lang.Override
        public LibraryAssignmentServiceBlockingStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new LibraryAssignmentServiceBlockingStub(channel, callOptions);
        }
      };
    return LibraryAssignmentServiceBlockingStub.newStub(factory, channel);
  }

  /**
   * Creates a new ListenableFuture-style stub that supports unary calls on the service
   */
  public static LibraryAssignmentServiceFutureStub newFutureStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<LibraryAssignmentServiceFutureStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<LibraryAssignmentServiceFutureStub>() {
        @java.lang.Override
        public LibraryAssignmentServiceFutureStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new LibraryAssignmentServiceFutureStub(channel, callOptions);
        }
      };
    return LibraryAssignmentServiceFutureStub.newStub(factory, channel);
  }

  /**
   * <pre>
   * LibraryAssignmentService edits "libraries/{library}/assignments/{assignment}": the assignments of a
   * library's lexicon, which stamp properties on the nets they select. A list keeps the lexicon's own
   * order, since an earlier assignment's claims come first.
   * </pre>
   */
  public interface AsyncService {

    /**
     * <pre>
     * GetLibraryAssignment returns one assignment. One the library does not have is NOT_FOUND.
     * </pre>
     */
    default void getLibraryAssignment(io.github.panyam.agni.v1.webapi.GetLibraryAssignmentRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryAssignment> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetLibraryAssignmentMethod(), responseObserver);
    }

    /**
     * <pre>
     * ListLibraryAssignments lists a library's assignments in its lexicon's order.
     * </pre>
     */
    default void listLibraryAssignments(io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListLibraryAssignmentsMethod(), responseObserver);
    }

    /**
     * <pre>
     * BatchGetLibraryAssignments returns the assignments names lists, in that order. A name the library
     * does not have fails the batch with NOT_FOUND.
     * </pre>
     */
    default void batchGetLibraryAssignments(io.github.panyam.agni.v1.webapi.BatchGetLibraryAssignmentsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetLibraryAssignmentsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getBatchGetLibraryAssignmentsMethod(), responseObserver);
    }

    /**
     * <pre>
     * CreateLibraryAssignment adds an assignment at the end of the lexicon, in the draft. An
     * assignment_id the draft's library already has is ALREADY_EXISTS.
     * </pre>
     */
    default void createLibraryAssignment(io.github.panyam.agni.v1.webapi.CreateLibraryAssignmentRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryAssignment> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getCreateLibraryAssignmentMethod(), responseObserver);
    }

    /**
     * <pre>
     * UpdateLibraryAssignment writes the fields update_mask names, in the draft, keeping the
     * assignment's place in the lexicon. An empty mask replaces the whole assignment. An assignment the
     * draft's library does not have is NOT_FOUND, unless allow_missing adds it at the end.
     * </pre>
     */
    default void updateLibraryAssignment(io.github.panyam.agni.v1.webapi.UpdateLibraryAssignmentRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryAssignment> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getUpdateLibraryAssignmentMethod(), responseObserver);
    }

    /**
     * <pre>
     * DeleteLibraryAssignment removes an assignment, in the draft. One the draft's library does not have
     * is NOT_FOUND.
     * </pre>
     */
    default void deleteLibraryAssignment(io.github.panyam.agni.v1.webapi.DeleteLibraryAssignmentRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getDeleteLibraryAssignmentMethod(), responseObserver);
    }

    /**
     * <pre>
     * BatchUpdateLibraryAssignments applies several updates to one draft, in order, as one write.
     * </pre>
     */
    default void batchUpdateLibraryAssignments(io.github.panyam.agni.v1.webapi.BatchUpdateLibraryAssignmentsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchUpdateLibraryAssignmentsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getBatchUpdateLibraryAssignmentsMethod(), responseObserver);
    }
  }

  /**
   * Base class for the server implementation of the service LibraryAssignmentService.
   * <pre>
   * LibraryAssignmentService edits "libraries/{library}/assignments/{assignment}": the assignments of a
   * library's lexicon, which stamp properties on the nets they select. A list keeps the lexicon's own
   * order, since an earlier assignment's claims come first.
   * </pre>
   */
  public static abstract class LibraryAssignmentServiceImplBase
      implements io.grpc.BindableService, AsyncService {

    @java.lang.Override public final io.grpc.ServerServiceDefinition bindService() {
      return LibraryAssignmentServiceGrpc.bindService(this);
    }
  }

  /**
   * A stub to allow clients to do asynchronous rpc calls to service LibraryAssignmentService.
   * <pre>
   * LibraryAssignmentService edits "libraries/{library}/assignments/{assignment}": the assignments of a
   * library's lexicon, which stamp properties on the nets they select. A list keeps the lexicon's own
   * order, since an earlier assignment's claims come first.
   * </pre>
   */
  public static final class LibraryAssignmentServiceStub
      extends io.grpc.stub.AbstractAsyncStub<LibraryAssignmentServiceStub> {
    private LibraryAssignmentServiceStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected LibraryAssignmentServiceStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new LibraryAssignmentServiceStub(channel, callOptions);
    }

    /**
     * <pre>
     * GetLibraryAssignment returns one assignment. One the library does not have is NOT_FOUND.
     * </pre>
     */
    public void getLibraryAssignment(io.github.panyam.agni.v1.webapi.GetLibraryAssignmentRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryAssignment> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetLibraryAssignmentMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ListLibraryAssignments lists a library's assignments in its lexicon's order.
     * </pre>
     */
    public void listLibraryAssignments(io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListLibraryAssignmentsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * BatchGetLibraryAssignments returns the assignments names lists, in that order. A name the library
     * does not have fails the batch with NOT_FOUND.
     * </pre>
     */
    public void batchGetLibraryAssignments(io.github.panyam.agni.v1.webapi.BatchGetLibraryAssignmentsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetLibraryAssignmentsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getBatchGetLibraryAssignmentsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * CreateLibraryAssignment adds an assignment at the end of the lexicon, in the draft. An
     * assignment_id the draft's library already has is ALREADY_EXISTS.
     * </pre>
     */
    public void createLibraryAssignment(io.github.panyam.agni.v1.webapi.CreateLibraryAssignmentRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryAssignment> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getCreateLibraryAssignmentMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * UpdateLibraryAssignment writes the fields update_mask names, in the draft, keeping the
     * assignment's place in the lexicon. An empty mask replaces the whole assignment. An assignment the
     * draft's library does not have is NOT_FOUND, unless allow_missing adds it at the end.
     * </pre>
     */
    public void updateLibraryAssignment(io.github.panyam.agni.v1.webapi.UpdateLibraryAssignmentRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryAssignment> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getUpdateLibraryAssignmentMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * DeleteLibraryAssignment removes an assignment, in the draft. One the draft's library does not have
     * is NOT_FOUND.
     * </pre>
     */
    public void deleteLibraryAssignment(io.github.panyam.agni.v1.webapi.DeleteLibraryAssignmentRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getDeleteLibraryAssignmentMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * BatchUpdateLibraryAssignments applies several updates to one draft, in order, as one write.
     * </pre>
     */
    public void batchUpdateLibraryAssignments(io.github.panyam.agni.v1.webapi.BatchUpdateLibraryAssignmentsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchUpdateLibraryAssignmentsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getBatchUpdateLibraryAssignmentsMethod(), getCallOptions()), request, responseObserver);
    }
  }

  /**
   * A stub to allow clients to do synchronous rpc calls to service LibraryAssignmentService.
   * <pre>
   * LibraryAssignmentService edits "libraries/{library}/assignments/{assignment}": the assignments of a
   * library's lexicon, which stamp properties on the nets they select. A list keeps the lexicon's own
   * order, since an earlier assignment's claims come first.
   * </pre>
   */
  public static final class LibraryAssignmentServiceBlockingV2Stub
      extends io.grpc.stub.AbstractBlockingStub<LibraryAssignmentServiceBlockingV2Stub> {
    private LibraryAssignmentServiceBlockingV2Stub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected LibraryAssignmentServiceBlockingV2Stub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new LibraryAssignmentServiceBlockingV2Stub(channel, callOptions);
    }

    /**
     * <pre>
     * GetLibraryAssignment returns one assignment. One the library does not have is NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LibraryAssignment getLibraryAssignment(io.github.panyam.agni.v1.webapi.GetLibraryAssignmentRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetLibraryAssignmentMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListLibraryAssignments lists a library's assignments in its lexicon's order.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsResponse listLibraryAssignments(io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListLibraryAssignmentsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchGetLibraryAssignments returns the assignments names lists, in that order. A name the library
     * does not have fails the batch with NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchGetLibraryAssignmentsResponse batchGetLibraryAssignments(io.github.panyam.agni.v1.webapi.BatchGetLibraryAssignmentsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getBatchGetLibraryAssignmentsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * CreateLibraryAssignment adds an assignment at the end of the lexicon, in the draft. An
     * assignment_id the draft's library already has is ALREADY_EXISTS.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LibraryAssignment createLibraryAssignment(io.github.panyam.agni.v1.webapi.CreateLibraryAssignmentRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getCreateLibraryAssignmentMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateLibraryAssignment writes the fields update_mask names, in the draft, keeping the
     * assignment's place in the lexicon. An empty mask replaces the whole assignment. An assignment the
     * draft's library does not have is NOT_FOUND, unless allow_missing adds it at the end.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LibraryAssignment updateLibraryAssignment(io.github.panyam.agni.v1.webapi.UpdateLibraryAssignmentRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getUpdateLibraryAssignmentMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteLibraryAssignment removes an assignment, in the draft. One the draft's library does not have
     * is NOT_FOUND.
     * </pre>
     */
    public com.google.protobuf.Empty deleteLibraryAssignment(io.github.panyam.agni.v1.webapi.DeleteLibraryAssignmentRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getDeleteLibraryAssignmentMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchUpdateLibraryAssignments applies several updates to one draft, in order, as one write.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchUpdateLibraryAssignmentsResponse batchUpdateLibraryAssignments(io.github.panyam.agni.v1.webapi.BatchUpdateLibraryAssignmentsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getBatchUpdateLibraryAssignmentsMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do limited synchronous rpc calls to service LibraryAssignmentService.
   * <pre>
   * LibraryAssignmentService edits "libraries/{library}/assignments/{assignment}": the assignments of a
   * library's lexicon, which stamp properties on the nets they select. A list keeps the lexicon's own
   * order, since an earlier assignment's claims come first.
   * </pre>
   */
  public static final class LibraryAssignmentServiceBlockingStub
      extends io.grpc.stub.AbstractBlockingStub<LibraryAssignmentServiceBlockingStub> {
    private LibraryAssignmentServiceBlockingStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected LibraryAssignmentServiceBlockingStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new LibraryAssignmentServiceBlockingStub(channel, callOptions);
    }

    /**
     * <pre>
     * GetLibraryAssignment returns one assignment. One the library does not have is NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LibraryAssignment getLibraryAssignment(io.github.panyam.agni.v1.webapi.GetLibraryAssignmentRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetLibraryAssignmentMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListLibraryAssignments lists a library's assignments in its lexicon's order.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsResponse listLibraryAssignments(io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListLibraryAssignmentsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchGetLibraryAssignments returns the assignments names lists, in that order. A name the library
     * does not have fails the batch with NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchGetLibraryAssignmentsResponse batchGetLibraryAssignments(io.github.panyam.agni.v1.webapi.BatchGetLibraryAssignmentsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getBatchGetLibraryAssignmentsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * CreateLibraryAssignment adds an assignment at the end of the lexicon, in the draft. An
     * assignment_id the draft's library already has is ALREADY_EXISTS.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LibraryAssignment createLibraryAssignment(io.github.panyam.agni.v1.webapi.CreateLibraryAssignmentRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getCreateLibraryAssignmentMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateLibraryAssignment writes the fields update_mask names, in the draft, keeping the
     * assignment's place in the lexicon. An empty mask replaces the whole assignment. An assignment the
     * draft's library does not have is NOT_FOUND, unless allow_missing adds it at the end.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LibraryAssignment updateLibraryAssignment(io.github.panyam.agni.v1.webapi.UpdateLibraryAssignmentRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getUpdateLibraryAssignmentMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteLibraryAssignment removes an assignment, in the draft. One the draft's library does not have
     * is NOT_FOUND.
     * </pre>
     */
    public com.google.protobuf.Empty deleteLibraryAssignment(io.github.panyam.agni.v1.webapi.DeleteLibraryAssignmentRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getDeleteLibraryAssignmentMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchUpdateLibraryAssignments applies several updates to one draft, in order, as one write.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchUpdateLibraryAssignmentsResponse batchUpdateLibraryAssignments(io.github.panyam.agni.v1.webapi.BatchUpdateLibraryAssignmentsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getBatchUpdateLibraryAssignmentsMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do ListenableFuture-style rpc calls to service LibraryAssignmentService.
   * <pre>
   * LibraryAssignmentService edits "libraries/{library}/assignments/{assignment}": the assignments of a
   * library's lexicon, which stamp properties on the nets they select. A list keeps the lexicon's own
   * order, since an earlier assignment's claims come first.
   * </pre>
   */
  public static final class LibraryAssignmentServiceFutureStub
      extends io.grpc.stub.AbstractFutureStub<LibraryAssignmentServiceFutureStub> {
    private LibraryAssignmentServiceFutureStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected LibraryAssignmentServiceFutureStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new LibraryAssignmentServiceFutureStub(channel, callOptions);
    }

    /**
     * <pre>
     * GetLibraryAssignment returns one assignment. One the library does not have is NOT_FOUND.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.LibraryAssignment> getLibraryAssignment(
        io.github.panyam.agni.v1.webapi.GetLibraryAssignmentRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetLibraryAssignmentMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ListLibraryAssignments lists a library's assignments in its lexicon's order.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsResponse> listLibraryAssignments(
        io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListLibraryAssignmentsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * BatchGetLibraryAssignments returns the assignments names lists, in that order. A name the library
     * does not have fails the batch with NOT_FOUND.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.BatchGetLibraryAssignmentsResponse> batchGetLibraryAssignments(
        io.github.panyam.agni.v1.webapi.BatchGetLibraryAssignmentsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getBatchGetLibraryAssignmentsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * CreateLibraryAssignment adds an assignment at the end of the lexicon, in the draft. An
     * assignment_id the draft's library already has is ALREADY_EXISTS.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.LibraryAssignment> createLibraryAssignment(
        io.github.panyam.agni.v1.webapi.CreateLibraryAssignmentRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getCreateLibraryAssignmentMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * UpdateLibraryAssignment writes the fields update_mask names, in the draft, keeping the
     * assignment's place in the lexicon. An empty mask replaces the whole assignment. An assignment the
     * draft's library does not have is NOT_FOUND, unless allow_missing adds it at the end.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.LibraryAssignment> updateLibraryAssignment(
        io.github.panyam.agni.v1.webapi.UpdateLibraryAssignmentRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getUpdateLibraryAssignmentMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * DeleteLibraryAssignment removes an assignment, in the draft. One the draft's library does not have
     * is NOT_FOUND.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<com.google.protobuf.Empty> deleteLibraryAssignment(
        io.github.panyam.agni.v1.webapi.DeleteLibraryAssignmentRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getDeleteLibraryAssignmentMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * BatchUpdateLibraryAssignments applies several updates to one draft, in order, as one write.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.BatchUpdateLibraryAssignmentsResponse> batchUpdateLibraryAssignments(
        io.github.panyam.agni.v1.webapi.BatchUpdateLibraryAssignmentsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getBatchUpdateLibraryAssignmentsMethod(), getCallOptions()), request);
    }
  }

  private static final int METHODID_GET_LIBRARY_ASSIGNMENT = 0;
  private static final int METHODID_LIST_LIBRARY_ASSIGNMENTS = 1;
  private static final int METHODID_BATCH_GET_LIBRARY_ASSIGNMENTS = 2;
  private static final int METHODID_CREATE_LIBRARY_ASSIGNMENT = 3;
  private static final int METHODID_UPDATE_LIBRARY_ASSIGNMENT = 4;
  private static final int METHODID_DELETE_LIBRARY_ASSIGNMENT = 5;
  private static final int METHODID_BATCH_UPDATE_LIBRARY_ASSIGNMENTS = 6;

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
        case METHODID_GET_LIBRARY_ASSIGNMENT:
          serviceImpl.getLibraryAssignment((io.github.panyam.agni.v1.webapi.GetLibraryAssignmentRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryAssignment>) responseObserver);
          break;
        case METHODID_LIST_LIBRARY_ASSIGNMENTS:
          serviceImpl.listLibraryAssignments((io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsResponse>) responseObserver);
          break;
        case METHODID_BATCH_GET_LIBRARY_ASSIGNMENTS:
          serviceImpl.batchGetLibraryAssignments((io.github.panyam.agni.v1.webapi.BatchGetLibraryAssignmentsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetLibraryAssignmentsResponse>) responseObserver);
          break;
        case METHODID_CREATE_LIBRARY_ASSIGNMENT:
          serviceImpl.createLibraryAssignment((io.github.panyam.agni.v1.webapi.CreateLibraryAssignmentRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryAssignment>) responseObserver);
          break;
        case METHODID_UPDATE_LIBRARY_ASSIGNMENT:
          serviceImpl.updateLibraryAssignment((io.github.panyam.agni.v1.webapi.UpdateLibraryAssignmentRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryAssignment>) responseObserver);
          break;
        case METHODID_DELETE_LIBRARY_ASSIGNMENT:
          serviceImpl.deleteLibraryAssignment((io.github.panyam.agni.v1.webapi.DeleteLibraryAssignmentRequest) request,
              (io.grpc.stub.StreamObserver<com.google.protobuf.Empty>) responseObserver);
          break;
        case METHODID_BATCH_UPDATE_LIBRARY_ASSIGNMENTS:
          serviceImpl.batchUpdateLibraryAssignments((io.github.panyam.agni.v1.webapi.BatchUpdateLibraryAssignmentsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchUpdateLibraryAssignmentsResponse>) responseObserver);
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
          getGetLibraryAssignmentMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetLibraryAssignmentRequest,
              io.github.panyam.agni.v1.webapi.LibraryAssignment>(
                service, METHODID_GET_LIBRARY_ASSIGNMENT)))
        .addMethod(
          getListLibraryAssignmentsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsRequest,
              io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsResponse>(
                service, METHODID_LIST_LIBRARY_ASSIGNMENTS)))
        .addMethod(
          getBatchGetLibraryAssignmentsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.BatchGetLibraryAssignmentsRequest,
              io.github.panyam.agni.v1.webapi.BatchGetLibraryAssignmentsResponse>(
                service, METHODID_BATCH_GET_LIBRARY_ASSIGNMENTS)))
        .addMethod(
          getCreateLibraryAssignmentMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.CreateLibraryAssignmentRequest,
              io.github.panyam.agni.v1.webapi.LibraryAssignment>(
                service, METHODID_CREATE_LIBRARY_ASSIGNMENT)))
        .addMethod(
          getUpdateLibraryAssignmentMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.UpdateLibraryAssignmentRequest,
              io.github.panyam.agni.v1.webapi.LibraryAssignment>(
                service, METHODID_UPDATE_LIBRARY_ASSIGNMENT)))
        .addMethod(
          getDeleteLibraryAssignmentMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.DeleteLibraryAssignmentRequest,
              com.google.protobuf.Empty>(
                service, METHODID_DELETE_LIBRARY_ASSIGNMENT)))
        .addMethod(
          getBatchUpdateLibraryAssignmentsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.BatchUpdateLibraryAssignmentsRequest,
              io.github.panyam.agni.v1.webapi.BatchUpdateLibraryAssignmentsResponse>(
                service, METHODID_BATCH_UPDATE_LIBRARY_ASSIGNMENTS)))
        .build();
  }

  private static abstract class LibraryAssignmentServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoFileDescriptorSupplier, io.grpc.protobuf.ProtoServiceDescriptorSupplier {
    LibraryAssignmentServiceBaseDescriptorSupplier() {}

    @java.lang.Override
    public com.google.protobuf.Descriptors.FileDescriptor getFileDescriptor() {
      return io.github.panyam.agni.v1.webapi.LibrarySectionsProto.getDescriptor();
    }

    @java.lang.Override
    public com.google.protobuf.Descriptors.ServiceDescriptor getServiceDescriptor() {
      return getFileDescriptor().findServiceByName("LibraryAssignmentService");
    }
  }

  private static final class LibraryAssignmentServiceFileDescriptorSupplier
      extends LibraryAssignmentServiceBaseDescriptorSupplier {
    LibraryAssignmentServiceFileDescriptorSupplier() {}
  }

  private static final class LibraryAssignmentServiceMethodDescriptorSupplier
      extends LibraryAssignmentServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoMethodDescriptorSupplier {
    private final java.lang.String methodName;

    LibraryAssignmentServiceMethodDescriptorSupplier(java.lang.String methodName) {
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
      synchronized (LibraryAssignmentServiceGrpc.class) {
        result = serviceDescriptor;
        if (result == null) {
          serviceDescriptor = result = io.grpc.ServiceDescriptor.newBuilder(SERVICE_NAME)
              .setSchemaDescriptor(new LibraryAssignmentServiceFileDescriptorSupplier())
              .addMethod(getGetLibraryAssignmentMethod())
              .addMethod(getListLibraryAssignmentsMethod())
              .addMethod(getBatchGetLibraryAssignmentsMethod())
              .addMethod(getCreateLibraryAssignmentMethod())
              .addMethod(getUpdateLibraryAssignmentMethod())
              .addMethod(getDeleteLibraryAssignmentMethod())
              .addMethod(getBatchUpdateLibraryAssignmentsMethod())
              .build();
        }
      }
    }
    return result;
  }
}
