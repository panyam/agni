package io.github.panyam.agni.v1.webapi;

import static io.grpc.MethodDescriptor.generateFullMethodName;

/**
 * <pre>
 * ApprovedPartService edits "libraries/{library}/approvedParts/{approved_part}": the parts a team
 * approves, each with every maker part it may be built with (agni issue 2645). A part's id defaults to
 * its part number, path-escaped, so SST26VF064B-104I/SM is "approvedParts/SST26VF064B-104I%2FSM". A
 * list is in the library's order.
 * </pre>
 */
@io.grpc.stub.annotations.GrpcGenerated
public final class ApprovedPartServiceGrpc {

  private ApprovedPartServiceGrpc() {}

  public static final java.lang.String SERVICE_NAME = "agni.v1.webapi.ApprovedPartService";

  // Static method descriptors that strictly reflect the proto.
  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetApprovedPartRequest,
      io.github.panyam.agni.v1.webapi.LibraryApprovedPart> getGetApprovedPartMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetApprovedPart",
      requestType = io.github.panyam.agni.v1.webapi.GetApprovedPartRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.LibraryApprovedPart.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetApprovedPartRequest,
      io.github.panyam.agni.v1.webapi.LibraryApprovedPart> getGetApprovedPartMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetApprovedPartRequest, io.github.panyam.agni.v1.webapi.LibraryApprovedPart> getGetApprovedPartMethod;
    if ((getGetApprovedPartMethod = ApprovedPartServiceGrpc.getGetApprovedPartMethod) == null) {
      synchronized (ApprovedPartServiceGrpc.class) {
        if ((getGetApprovedPartMethod = ApprovedPartServiceGrpc.getGetApprovedPartMethod) == null) {
          ApprovedPartServiceGrpc.getGetApprovedPartMethod = getGetApprovedPartMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetApprovedPartRequest, io.github.panyam.agni.v1.webapi.LibraryApprovedPart>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetApprovedPart"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetApprovedPartRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.LibraryApprovedPart.getDefaultInstance()))
              .setSchemaDescriptor(new ApprovedPartServiceMethodDescriptorSupplier("GetApprovedPart"))
              .build();
        }
      }
    }
    return getGetApprovedPartMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListApprovedPartsRequest,
      io.github.panyam.agni.v1.webapi.ListApprovedPartsResponse> getListApprovedPartsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListApprovedParts",
      requestType = io.github.panyam.agni.v1.webapi.ListApprovedPartsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListApprovedPartsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListApprovedPartsRequest,
      io.github.panyam.agni.v1.webapi.ListApprovedPartsResponse> getListApprovedPartsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListApprovedPartsRequest, io.github.panyam.agni.v1.webapi.ListApprovedPartsResponse> getListApprovedPartsMethod;
    if ((getListApprovedPartsMethod = ApprovedPartServiceGrpc.getListApprovedPartsMethod) == null) {
      synchronized (ApprovedPartServiceGrpc.class) {
        if ((getListApprovedPartsMethod = ApprovedPartServiceGrpc.getListApprovedPartsMethod) == null) {
          ApprovedPartServiceGrpc.getListApprovedPartsMethod = getListApprovedPartsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListApprovedPartsRequest, io.github.panyam.agni.v1.webapi.ListApprovedPartsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListApprovedParts"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListApprovedPartsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListApprovedPartsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new ApprovedPartServiceMethodDescriptorSupplier("ListApprovedParts"))
              .build();
        }
      }
    }
    return getListApprovedPartsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsRequest,
      io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsResponse> getBatchGetApprovedPartsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "BatchGetApprovedParts",
      requestType = io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsRequest,
      io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsResponse> getBatchGetApprovedPartsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsRequest, io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsResponse> getBatchGetApprovedPartsMethod;
    if ((getBatchGetApprovedPartsMethod = ApprovedPartServiceGrpc.getBatchGetApprovedPartsMethod) == null) {
      synchronized (ApprovedPartServiceGrpc.class) {
        if ((getBatchGetApprovedPartsMethod = ApprovedPartServiceGrpc.getBatchGetApprovedPartsMethod) == null) {
          ApprovedPartServiceGrpc.getBatchGetApprovedPartsMethod = getBatchGetApprovedPartsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsRequest, io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "BatchGetApprovedParts"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new ApprovedPartServiceMethodDescriptorSupplier("BatchGetApprovedParts"))
              .build();
        }
      }
    }
    return getBatchGetApprovedPartsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateApprovedPartRequest,
      io.github.panyam.agni.v1.webapi.LibraryApprovedPart> getCreateApprovedPartMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "CreateApprovedPart",
      requestType = io.github.panyam.agni.v1.webapi.CreateApprovedPartRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.LibraryApprovedPart.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateApprovedPartRequest,
      io.github.panyam.agni.v1.webapi.LibraryApprovedPart> getCreateApprovedPartMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateApprovedPartRequest, io.github.panyam.agni.v1.webapi.LibraryApprovedPart> getCreateApprovedPartMethod;
    if ((getCreateApprovedPartMethod = ApprovedPartServiceGrpc.getCreateApprovedPartMethod) == null) {
      synchronized (ApprovedPartServiceGrpc.class) {
        if ((getCreateApprovedPartMethod = ApprovedPartServiceGrpc.getCreateApprovedPartMethod) == null) {
          ApprovedPartServiceGrpc.getCreateApprovedPartMethod = getCreateApprovedPartMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.CreateApprovedPartRequest, io.github.panyam.agni.v1.webapi.LibraryApprovedPart>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "CreateApprovedPart"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.CreateApprovedPartRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.LibraryApprovedPart.getDefaultInstance()))
              .setSchemaDescriptor(new ApprovedPartServiceMethodDescriptorSupplier("CreateApprovedPart"))
              .build();
        }
      }
    }
    return getCreateApprovedPartMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateApprovedPartRequest,
      io.github.panyam.agni.v1.webapi.LibraryApprovedPart> getUpdateApprovedPartMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "UpdateApprovedPart",
      requestType = io.github.panyam.agni.v1.webapi.UpdateApprovedPartRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.LibraryApprovedPart.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateApprovedPartRequest,
      io.github.panyam.agni.v1.webapi.LibraryApprovedPart> getUpdateApprovedPartMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateApprovedPartRequest, io.github.panyam.agni.v1.webapi.LibraryApprovedPart> getUpdateApprovedPartMethod;
    if ((getUpdateApprovedPartMethod = ApprovedPartServiceGrpc.getUpdateApprovedPartMethod) == null) {
      synchronized (ApprovedPartServiceGrpc.class) {
        if ((getUpdateApprovedPartMethod = ApprovedPartServiceGrpc.getUpdateApprovedPartMethod) == null) {
          ApprovedPartServiceGrpc.getUpdateApprovedPartMethod = getUpdateApprovedPartMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.UpdateApprovedPartRequest, io.github.panyam.agni.v1.webapi.LibraryApprovedPart>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "UpdateApprovedPart"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.UpdateApprovedPartRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.LibraryApprovedPart.getDefaultInstance()))
              .setSchemaDescriptor(new ApprovedPartServiceMethodDescriptorSupplier("UpdateApprovedPart"))
              .build();
        }
      }
    }
    return getUpdateApprovedPartMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteApprovedPartRequest,
      com.google.protobuf.Empty> getDeleteApprovedPartMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "DeleteApprovedPart",
      requestType = io.github.panyam.agni.v1.webapi.DeleteApprovedPartRequest.class,
      responseType = com.google.protobuf.Empty.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteApprovedPartRequest,
      com.google.protobuf.Empty> getDeleteApprovedPartMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteApprovedPartRequest, com.google.protobuf.Empty> getDeleteApprovedPartMethod;
    if ((getDeleteApprovedPartMethod = ApprovedPartServiceGrpc.getDeleteApprovedPartMethod) == null) {
      synchronized (ApprovedPartServiceGrpc.class) {
        if ((getDeleteApprovedPartMethod = ApprovedPartServiceGrpc.getDeleteApprovedPartMethod) == null) {
          ApprovedPartServiceGrpc.getDeleteApprovedPartMethod = getDeleteApprovedPartMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.DeleteApprovedPartRequest, com.google.protobuf.Empty>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "DeleteApprovedPart"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.DeleteApprovedPartRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  com.google.protobuf.Empty.getDefaultInstance()))
              .setSchemaDescriptor(new ApprovedPartServiceMethodDescriptorSupplier("DeleteApprovedPart"))
              .build();
        }
      }
    }
    return getDeleteApprovedPartMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsRequest,
      io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsResponse> getBatchUpdateApprovedPartsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "BatchUpdateApprovedParts",
      requestType = io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsRequest,
      io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsResponse> getBatchUpdateApprovedPartsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsRequest, io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsResponse> getBatchUpdateApprovedPartsMethod;
    if ((getBatchUpdateApprovedPartsMethod = ApprovedPartServiceGrpc.getBatchUpdateApprovedPartsMethod) == null) {
      synchronized (ApprovedPartServiceGrpc.class) {
        if ((getBatchUpdateApprovedPartsMethod = ApprovedPartServiceGrpc.getBatchUpdateApprovedPartsMethod) == null) {
          ApprovedPartServiceGrpc.getBatchUpdateApprovedPartsMethod = getBatchUpdateApprovedPartsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsRequest, io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "BatchUpdateApprovedParts"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new ApprovedPartServiceMethodDescriptorSupplier("BatchUpdateApprovedParts"))
              .build();
        }
      }
    }
    return getBatchUpdateApprovedPartsMethod;
  }

  /**
   * Creates a new async stub that supports all call types for the service
   */
  public static ApprovedPartServiceStub newStub(io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<ApprovedPartServiceStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<ApprovedPartServiceStub>() {
        @java.lang.Override
        public ApprovedPartServiceStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new ApprovedPartServiceStub(channel, callOptions);
        }
      };
    return ApprovedPartServiceStub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports all types of calls on the service
   */
  public static ApprovedPartServiceBlockingV2Stub newBlockingV2Stub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<ApprovedPartServiceBlockingV2Stub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<ApprovedPartServiceBlockingV2Stub>() {
        @java.lang.Override
        public ApprovedPartServiceBlockingV2Stub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new ApprovedPartServiceBlockingV2Stub(channel, callOptions);
        }
      };
    return ApprovedPartServiceBlockingV2Stub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports unary and streaming output calls on the service
   */
  public static ApprovedPartServiceBlockingStub newBlockingStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<ApprovedPartServiceBlockingStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<ApprovedPartServiceBlockingStub>() {
        @java.lang.Override
        public ApprovedPartServiceBlockingStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new ApprovedPartServiceBlockingStub(channel, callOptions);
        }
      };
    return ApprovedPartServiceBlockingStub.newStub(factory, channel);
  }

  /**
   * Creates a new ListenableFuture-style stub that supports unary calls on the service
   */
  public static ApprovedPartServiceFutureStub newFutureStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<ApprovedPartServiceFutureStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<ApprovedPartServiceFutureStub>() {
        @java.lang.Override
        public ApprovedPartServiceFutureStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new ApprovedPartServiceFutureStub(channel, callOptions);
        }
      };
    return ApprovedPartServiceFutureStub.newStub(factory, channel);
  }

  /**
   * <pre>
   * ApprovedPartService edits "libraries/{library}/approvedParts/{approved_part}": the parts a team
   * approves, each with every maker part it may be built with (agni issue 2645). A part's id defaults to
   * its part number, path-escaped, so SST26VF064B-104I/SM is "approvedParts/SST26VF064B-104I%2FSM". A
   * list is in the library's order.
   * </pre>
   */
  public interface AsyncService {

    /**
     * <pre>
     * GetApprovedPart returns one approved part. One the library does not approve is NOT_FOUND.
     * </pre>
     */
    default void getApprovedPart(io.github.panyam.agni.v1.webapi.GetApprovedPartRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryApprovedPart> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetApprovedPartMethod(), responseObserver);
    }

    /**
     * <pre>
     * ListApprovedParts lists a library's approved parts in its order.
     * </pre>
     */
    default void listApprovedParts(io.github.panyam.agni.v1.webapi.ListApprovedPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListApprovedPartsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListApprovedPartsMethod(), responseObserver);
    }

    /**
     * <pre>
     * BatchGetApprovedParts returns the parts names lists, in that order. A part the library does not
     * approve fails the batch with NOT_FOUND.
     * </pre>
     */
    default void batchGetApprovedParts(io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getBatchGetApprovedPartsMethod(), responseObserver);
    }

    /**
     * <pre>
     * CreateApprovedPart approves a part, in the draft, at the end of the library's list. An id or a
     * part number the draft's library already approves is ALREADY_EXISTS.
     * </pre>
     */
    default void createApprovedPart(io.github.panyam.agni.v1.webapi.CreateApprovedPartRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryApprovedPart> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getCreateApprovedPartMethod(), responseObserver);
    }

    /**
     * <pre>
     * UpdateApprovedPart writes the fields update_mask names, in the draft. An empty mask replaces the
     * whole part. The id stays when the part number changes. A part the draft's library does not
     * approve is NOT_FOUND, unless allow_missing approves it.
     * </pre>
     */
    default void updateApprovedPart(io.github.panyam.agni.v1.webapi.UpdateApprovedPartRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryApprovedPart> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getUpdateApprovedPartMethod(), responseObserver);
    }

    /**
     * <pre>
     * DeleteApprovedPart removes an approved part, in the draft. One the draft's library does not
     * approve is NOT_FOUND.
     * </pre>
     */
    default void deleteApprovedPart(io.github.panyam.agni.v1.webapi.DeleteApprovedPartRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getDeleteApprovedPartMethod(), responseObserver);
    }

    /**
     * <pre>
     * BatchUpdateApprovedParts applies several updates to one draft, in order, as one write.
     * </pre>
     */
    default void batchUpdateApprovedParts(io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getBatchUpdateApprovedPartsMethod(), responseObserver);
    }
  }

  /**
   * Base class for the server implementation of the service ApprovedPartService.
   * <pre>
   * ApprovedPartService edits "libraries/{library}/approvedParts/{approved_part}": the parts a team
   * approves, each with every maker part it may be built with (agni issue 2645). A part's id defaults to
   * its part number, path-escaped, so SST26VF064B-104I/SM is "approvedParts/SST26VF064B-104I%2FSM". A
   * list is in the library's order.
   * </pre>
   */
  public static abstract class ApprovedPartServiceImplBase
      implements io.grpc.BindableService, AsyncService {

    @java.lang.Override public final io.grpc.ServerServiceDefinition bindService() {
      return ApprovedPartServiceGrpc.bindService(this);
    }
  }

  /**
   * A stub to allow clients to do asynchronous rpc calls to service ApprovedPartService.
   * <pre>
   * ApprovedPartService edits "libraries/{library}/approvedParts/{approved_part}": the parts a team
   * approves, each with every maker part it may be built with (agni issue 2645). A part's id defaults to
   * its part number, path-escaped, so SST26VF064B-104I/SM is "approvedParts/SST26VF064B-104I%2FSM". A
   * list is in the library's order.
   * </pre>
   */
  public static final class ApprovedPartServiceStub
      extends io.grpc.stub.AbstractAsyncStub<ApprovedPartServiceStub> {
    private ApprovedPartServiceStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected ApprovedPartServiceStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new ApprovedPartServiceStub(channel, callOptions);
    }

    /**
     * <pre>
     * GetApprovedPart returns one approved part. One the library does not approve is NOT_FOUND.
     * </pre>
     */
    public void getApprovedPart(io.github.panyam.agni.v1.webapi.GetApprovedPartRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryApprovedPart> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetApprovedPartMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ListApprovedParts lists a library's approved parts in its order.
     * </pre>
     */
    public void listApprovedParts(io.github.panyam.agni.v1.webapi.ListApprovedPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListApprovedPartsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListApprovedPartsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * BatchGetApprovedParts returns the parts names lists, in that order. A part the library does not
     * approve fails the batch with NOT_FOUND.
     * </pre>
     */
    public void batchGetApprovedParts(io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getBatchGetApprovedPartsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * CreateApprovedPart approves a part, in the draft, at the end of the library's list. An id or a
     * part number the draft's library already approves is ALREADY_EXISTS.
     * </pre>
     */
    public void createApprovedPart(io.github.panyam.agni.v1.webapi.CreateApprovedPartRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryApprovedPart> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getCreateApprovedPartMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * UpdateApprovedPart writes the fields update_mask names, in the draft. An empty mask replaces the
     * whole part. The id stays when the part number changes. A part the draft's library does not
     * approve is NOT_FOUND, unless allow_missing approves it.
     * </pre>
     */
    public void updateApprovedPart(io.github.panyam.agni.v1.webapi.UpdateApprovedPartRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryApprovedPart> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getUpdateApprovedPartMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * DeleteApprovedPart removes an approved part, in the draft. One the draft's library does not
     * approve is NOT_FOUND.
     * </pre>
     */
    public void deleteApprovedPart(io.github.panyam.agni.v1.webapi.DeleteApprovedPartRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getDeleteApprovedPartMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * BatchUpdateApprovedParts applies several updates to one draft, in order, as one write.
     * </pre>
     */
    public void batchUpdateApprovedParts(io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getBatchUpdateApprovedPartsMethod(), getCallOptions()), request, responseObserver);
    }
  }

  /**
   * A stub to allow clients to do synchronous rpc calls to service ApprovedPartService.
   * <pre>
   * ApprovedPartService edits "libraries/{library}/approvedParts/{approved_part}": the parts a team
   * approves, each with every maker part it may be built with (agni issue 2645). A part's id defaults to
   * its part number, path-escaped, so SST26VF064B-104I/SM is "approvedParts/SST26VF064B-104I%2FSM". A
   * list is in the library's order.
   * </pre>
   */
  public static final class ApprovedPartServiceBlockingV2Stub
      extends io.grpc.stub.AbstractBlockingStub<ApprovedPartServiceBlockingV2Stub> {
    private ApprovedPartServiceBlockingV2Stub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected ApprovedPartServiceBlockingV2Stub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new ApprovedPartServiceBlockingV2Stub(channel, callOptions);
    }

    /**
     * <pre>
     * GetApprovedPart returns one approved part. One the library does not approve is NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LibraryApprovedPart getApprovedPart(io.github.panyam.agni.v1.webapi.GetApprovedPartRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetApprovedPartMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListApprovedParts lists a library's approved parts in its order.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListApprovedPartsResponse listApprovedParts(io.github.panyam.agni.v1.webapi.ListApprovedPartsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListApprovedPartsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchGetApprovedParts returns the parts names lists, in that order. A part the library does not
     * approve fails the batch with NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsResponse batchGetApprovedParts(io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getBatchGetApprovedPartsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * CreateApprovedPart approves a part, in the draft, at the end of the library's list. An id or a
     * part number the draft's library already approves is ALREADY_EXISTS.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LibraryApprovedPart createApprovedPart(io.github.panyam.agni.v1.webapi.CreateApprovedPartRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getCreateApprovedPartMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateApprovedPart writes the fields update_mask names, in the draft. An empty mask replaces the
     * whole part. The id stays when the part number changes. A part the draft's library does not
     * approve is NOT_FOUND, unless allow_missing approves it.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LibraryApprovedPart updateApprovedPart(io.github.panyam.agni.v1.webapi.UpdateApprovedPartRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getUpdateApprovedPartMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteApprovedPart removes an approved part, in the draft. One the draft's library does not
     * approve is NOT_FOUND.
     * </pre>
     */
    public com.google.protobuf.Empty deleteApprovedPart(io.github.panyam.agni.v1.webapi.DeleteApprovedPartRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getDeleteApprovedPartMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchUpdateApprovedParts applies several updates to one draft, in order, as one write.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsResponse batchUpdateApprovedParts(io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getBatchUpdateApprovedPartsMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do limited synchronous rpc calls to service ApprovedPartService.
   * <pre>
   * ApprovedPartService edits "libraries/{library}/approvedParts/{approved_part}": the parts a team
   * approves, each with every maker part it may be built with (agni issue 2645). A part's id defaults to
   * its part number, path-escaped, so SST26VF064B-104I/SM is "approvedParts/SST26VF064B-104I%2FSM". A
   * list is in the library's order.
   * </pre>
   */
  public static final class ApprovedPartServiceBlockingStub
      extends io.grpc.stub.AbstractBlockingStub<ApprovedPartServiceBlockingStub> {
    private ApprovedPartServiceBlockingStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected ApprovedPartServiceBlockingStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new ApprovedPartServiceBlockingStub(channel, callOptions);
    }

    /**
     * <pre>
     * GetApprovedPart returns one approved part. One the library does not approve is NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LibraryApprovedPart getApprovedPart(io.github.panyam.agni.v1.webapi.GetApprovedPartRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetApprovedPartMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListApprovedParts lists a library's approved parts in its order.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListApprovedPartsResponse listApprovedParts(io.github.panyam.agni.v1.webapi.ListApprovedPartsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListApprovedPartsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchGetApprovedParts returns the parts names lists, in that order. A part the library does not
     * approve fails the batch with NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsResponse batchGetApprovedParts(io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getBatchGetApprovedPartsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * CreateApprovedPart approves a part, in the draft, at the end of the library's list. An id or a
     * part number the draft's library already approves is ALREADY_EXISTS.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LibraryApprovedPart createApprovedPart(io.github.panyam.agni.v1.webapi.CreateApprovedPartRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getCreateApprovedPartMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateApprovedPart writes the fields update_mask names, in the draft. An empty mask replaces the
     * whole part. The id stays when the part number changes. A part the draft's library does not
     * approve is NOT_FOUND, unless allow_missing approves it.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LibraryApprovedPart updateApprovedPart(io.github.panyam.agni.v1.webapi.UpdateApprovedPartRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getUpdateApprovedPartMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteApprovedPart removes an approved part, in the draft. One the draft's library does not
     * approve is NOT_FOUND.
     * </pre>
     */
    public com.google.protobuf.Empty deleteApprovedPart(io.github.panyam.agni.v1.webapi.DeleteApprovedPartRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getDeleteApprovedPartMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchUpdateApprovedParts applies several updates to one draft, in order, as one write.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsResponse batchUpdateApprovedParts(io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getBatchUpdateApprovedPartsMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do ListenableFuture-style rpc calls to service ApprovedPartService.
   * <pre>
   * ApprovedPartService edits "libraries/{library}/approvedParts/{approved_part}": the parts a team
   * approves, each with every maker part it may be built with (agni issue 2645). A part's id defaults to
   * its part number, path-escaped, so SST26VF064B-104I/SM is "approvedParts/SST26VF064B-104I%2FSM". A
   * list is in the library's order.
   * </pre>
   */
  public static final class ApprovedPartServiceFutureStub
      extends io.grpc.stub.AbstractFutureStub<ApprovedPartServiceFutureStub> {
    private ApprovedPartServiceFutureStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected ApprovedPartServiceFutureStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new ApprovedPartServiceFutureStub(channel, callOptions);
    }

    /**
     * <pre>
     * GetApprovedPart returns one approved part. One the library does not approve is NOT_FOUND.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.LibraryApprovedPart> getApprovedPart(
        io.github.panyam.agni.v1.webapi.GetApprovedPartRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetApprovedPartMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ListApprovedParts lists a library's approved parts in its order.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListApprovedPartsResponse> listApprovedParts(
        io.github.panyam.agni.v1.webapi.ListApprovedPartsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListApprovedPartsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * BatchGetApprovedParts returns the parts names lists, in that order. A part the library does not
     * approve fails the batch with NOT_FOUND.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsResponse> batchGetApprovedParts(
        io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getBatchGetApprovedPartsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * CreateApprovedPart approves a part, in the draft, at the end of the library's list. An id or a
     * part number the draft's library already approves is ALREADY_EXISTS.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.LibraryApprovedPart> createApprovedPart(
        io.github.panyam.agni.v1.webapi.CreateApprovedPartRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getCreateApprovedPartMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * UpdateApprovedPart writes the fields update_mask names, in the draft. An empty mask replaces the
     * whole part. The id stays when the part number changes. A part the draft's library does not
     * approve is NOT_FOUND, unless allow_missing approves it.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.LibraryApprovedPart> updateApprovedPart(
        io.github.panyam.agni.v1.webapi.UpdateApprovedPartRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getUpdateApprovedPartMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * DeleteApprovedPart removes an approved part, in the draft. One the draft's library does not
     * approve is NOT_FOUND.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<com.google.protobuf.Empty> deleteApprovedPart(
        io.github.panyam.agni.v1.webapi.DeleteApprovedPartRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getDeleteApprovedPartMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * BatchUpdateApprovedParts applies several updates to one draft, in order, as one write.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsResponse> batchUpdateApprovedParts(
        io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getBatchUpdateApprovedPartsMethod(), getCallOptions()), request);
    }
  }

  private static final int METHODID_GET_APPROVED_PART = 0;
  private static final int METHODID_LIST_APPROVED_PARTS = 1;
  private static final int METHODID_BATCH_GET_APPROVED_PARTS = 2;
  private static final int METHODID_CREATE_APPROVED_PART = 3;
  private static final int METHODID_UPDATE_APPROVED_PART = 4;
  private static final int METHODID_DELETE_APPROVED_PART = 5;
  private static final int METHODID_BATCH_UPDATE_APPROVED_PARTS = 6;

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
        case METHODID_GET_APPROVED_PART:
          serviceImpl.getApprovedPart((io.github.panyam.agni.v1.webapi.GetApprovedPartRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryApprovedPart>) responseObserver);
          break;
        case METHODID_LIST_APPROVED_PARTS:
          serviceImpl.listApprovedParts((io.github.panyam.agni.v1.webapi.ListApprovedPartsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListApprovedPartsResponse>) responseObserver);
          break;
        case METHODID_BATCH_GET_APPROVED_PARTS:
          serviceImpl.batchGetApprovedParts((io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsResponse>) responseObserver);
          break;
        case METHODID_CREATE_APPROVED_PART:
          serviceImpl.createApprovedPart((io.github.panyam.agni.v1.webapi.CreateApprovedPartRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryApprovedPart>) responseObserver);
          break;
        case METHODID_UPDATE_APPROVED_PART:
          serviceImpl.updateApprovedPart((io.github.panyam.agni.v1.webapi.UpdateApprovedPartRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryApprovedPart>) responseObserver);
          break;
        case METHODID_DELETE_APPROVED_PART:
          serviceImpl.deleteApprovedPart((io.github.panyam.agni.v1.webapi.DeleteApprovedPartRequest) request,
              (io.grpc.stub.StreamObserver<com.google.protobuf.Empty>) responseObserver);
          break;
        case METHODID_BATCH_UPDATE_APPROVED_PARTS:
          serviceImpl.batchUpdateApprovedParts((io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsResponse>) responseObserver);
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
          getGetApprovedPartMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetApprovedPartRequest,
              io.github.panyam.agni.v1.webapi.LibraryApprovedPart>(
                service, METHODID_GET_APPROVED_PART)))
        .addMethod(
          getListApprovedPartsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListApprovedPartsRequest,
              io.github.panyam.agni.v1.webapi.ListApprovedPartsResponse>(
                service, METHODID_LIST_APPROVED_PARTS)))
        .addMethod(
          getBatchGetApprovedPartsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsRequest,
              io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsResponse>(
                service, METHODID_BATCH_GET_APPROVED_PARTS)))
        .addMethod(
          getCreateApprovedPartMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.CreateApprovedPartRequest,
              io.github.panyam.agni.v1.webapi.LibraryApprovedPart>(
                service, METHODID_CREATE_APPROVED_PART)))
        .addMethod(
          getUpdateApprovedPartMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.UpdateApprovedPartRequest,
              io.github.panyam.agni.v1.webapi.LibraryApprovedPart>(
                service, METHODID_UPDATE_APPROVED_PART)))
        .addMethod(
          getDeleteApprovedPartMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.DeleteApprovedPartRequest,
              com.google.protobuf.Empty>(
                service, METHODID_DELETE_APPROVED_PART)))
        .addMethod(
          getBatchUpdateApprovedPartsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsRequest,
              io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsResponse>(
                service, METHODID_BATCH_UPDATE_APPROVED_PARTS)))
        .build();
  }

  private static abstract class ApprovedPartServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoFileDescriptorSupplier, io.grpc.protobuf.ProtoServiceDescriptorSupplier {
    ApprovedPartServiceBaseDescriptorSupplier() {}

    @java.lang.Override
    public com.google.protobuf.Descriptors.FileDescriptor getFileDescriptor() {
      return io.github.panyam.agni.v1.webapi.LibrarySectionsProto.getDescriptor();
    }

    @java.lang.Override
    public com.google.protobuf.Descriptors.ServiceDescriptor getServiceDescriptor() {
      return getFileDescriptor().findServiceByName("ApprovedPartService");
    }
  }

  private static final class ApprovedPartServiceFileDescriptorSupplier
      extends ApprovedPartServiceBaseDescriptorSupplier {
    ApprovedPartServiceFileDescriptorSupplier() {}
  }

  private static final class ApprovedPartServiceMethodDescriptorSupplier
      extends ApprovedPartServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoMethodDescriptorSupplier {
    private final java.lang.String methodName;

    ApprovedPartServiceMethodDescriptorSupplier(java.lang.String methodName) {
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
      synchronized (ApprovedPartServiceGrpc.class) {
        result = serviceDescriptor;
        if (result == null) {
          serviceDescriptor = result = io.grpc.ServiceDescriptor.newBuilder(SERVICE_NAME)
              .setSchemaDescriptor(new ApprovedPartServiceFileDescriptorSupplier())
              .addMethod(getGetApprovedPartMethod())
              .addMethod(getListApprovedPartsMethod())
              .addMethod(getBatchGetApprovedPartsMethod())
              .addMethod(getCreateApprovedPartMethod())
              .addMethod(getUpdateApprovedPartMethod())
              .addMethod(getDeleteApprovedPartMethod())
              .addMethod(getBatchUpdateApprovedPartsMethod())
              .build();
        }
      }
    }
    return result;
  }
}
