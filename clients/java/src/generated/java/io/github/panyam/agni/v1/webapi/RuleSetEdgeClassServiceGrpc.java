package io.github.panyam.agni.v1.webapi;

import static io.grpc.MethodDescriptor.generateFullMethodName;

/**
 * <pre>
 * RuleSetEdgeClassService edits a rule set's edge classes: what a path may cross, such as a series
 * resistor, and where it stops. A list is in name order.
 * </pre>
 */
@io.grpc.stub.annotations.GrpcGenerated
public final class RuleSetEdgeClassServiceGrpc {

  private RuleSetEdgeClassServiceGrpc() {}

  public static final java.lang.String SERVICE_NAME = "agni.v1.webapi.RuleSetEdgeClassService";

  // Static method descriptors that strictly reflect the proto.
  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest,
      io.github.panyam.agni.v1.webapi.RuleSetEdgeClass> getGetRuleSetEdgeClassMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetRuleSetEdgeClass",
      requestType = io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.RuleSetEdgeClass.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest,
      io.github.panyam.agni.v1.webapi.RuleSetEdgeClass> getGetRuleSetEdgeClassMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest, io.github.panyam.agni.v1.webapi.RuleSetEdgeClass> getGetRuleSetEdgeClassMethod;
    if ((getGetRuleSetEdgeClassMethod = RuleSetEdgeClassServiceGrpc.getGetRuleSetEdgeClassMethod) == null) {
      synchronized (RuleSetEdgeClassServiceGrpc.class) {
        if ((getGetRuleSetEdgeClassMethod = RuleSetEdgeClassServiceGrpc.getGetRuleSetEdgeClassMethod) == null) {
          RuleSetEdgeClassServiceGrpc.getGetRuleSetEdgeClassMethod = getGetRuleSetEdgeClassMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest, io.github.panyam.agni.v1.webapi.RuleSetEdgeClass>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetRuleSetEdgeClass"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.RuleSetEdgeClass.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetEdgeClassServiceMethodDescriptorSupplier("GetRuleSetEdgeClass"))
              .build();
        }
      }
    }
    return getGetRuleSetEdgeClassMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest,
      io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse> getListRuleSetEdgeClassesMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListRuleSetEdgeClasses",
      requestType = io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest,
      io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse> getListRuleSetEdgeClassesMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest, io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse> getListRuleSetEdgeClassesMethod;
    if ((getListRuleSetEdgeClassesMethod = RuleSetEdgeClassServiceGrpc.getListRuleSetEdgeClassesMethod) == null) {
      synchronized (RuleSetEdgeClassServiceGrpc.class) {
        if ((getListRuleSetEdgeClassesMethod = RuleSetEdgeClassServiceGrpc.getListRuleSetEdgeClassesMethod) == null) {
          RuleSetEdgeClassServiceGrpc.getListRuleSetEdgeClassesMethod = getListRuleSetEdgeClassesMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest, io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListRuleSetEdgeClasses"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetEdgeClassServiceMethodDescriptorSupplier("ListRuleSetEdgeClasses"))
              .build();
        }
      }
    }
    return getListRuleSetEdgeClassesMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest,
      io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse> getBatchGetRuleSetEdgeClassesMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "BatchGetRuleSetEdgeClasses",
      requestType = io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest,
      io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse> getBatchGetRuleSetEdgeClassesMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest, io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse> getBatchGetRuleSetEdgeClassesMethod;
    if ((getBatchGetRuleSetEdgeClassesMethod = RuleSetEdgeClassServiceGrpc.getBatchGetRuleSetEdgeClassesMethod) == null) {
      synchronized (RuleSetEdgeClassServiceGrpc.class) {
        if ((getBatchGetRuleSetEdgeClassesMethod = RuleSetEdgeClassServiceGrpc.getBatchGetRuleSetEdgeClassesMethod) == null) {
          RuleSetEdgeClassServiceGrpc.getBatchGetRuleSetEdgeClassesMethod = getBatchGetRuleSetEdgeClassesMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest, io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "BatchGetRuleSetEdgeClasses"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetEdgeClassServiceMethodDescriptorSupplier("BatchGetRuleSetEdgeClasses"))
              .build();
        }
      }
    }
    return getBatchGetRuleSetEdgeClassesMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateRuleSetEdgeClassRequest,
      io.github.panyam.agni.v1.webapi.RuleSetEdgeClass> getCreateRuleSetEdgeClassMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "CreateRuleSetEdgeClass",
      requestType = io.github.panyam.agni.v1.webapi.CreateRuleSetEdgeClassRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.RuleSetEdgeClass.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateRuleSetEdgeClassRequest,
      io.github.panyam.agni.v1.webapi.RuleSetEdgeClass> getCreateRuleSetEdgeClassMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateRuleSetEdgeClassRequest, io.github.panyam.agni.v1.webapi.RuleSetEdgeClass> getCreateRuleSetEdgeClassMethod;
    if ((getCreateRuleSetEdgeClassMethod = RuleSetEdgeClassServiceGrpc.getCreateRuleSetEdgeClassMethod) == null) {
      synchronized (RuleSetEdgeClassServiceGrpc.class) {
        if ((getCreateRuleSetEdgeClassMethod = RuleSetEdgeClassServiceGrpc.getCreateRuleSetEdgeClassMethod) == null) {
          RuleSetEdgeClassServiceGrpc.getCreateRuleSetEdgeClassMethod = getCreateRuleSetEdgeClassMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.CreateRuleSetEdgeClassRequest, io.github.panyam.agni.v1.webapi.RuleSetEdgeClass>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "CreateRuleSetEdgeClass"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.CreateRuleSetEdgeClassRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.RuleSetEdgeClass.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetEdgeClassServiceMethodDescriptorSupplier("CreateRuleSetEdgeClass"))
              .build();
        }
      }
    }
    return getCreateRuleSetEdgeClassMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateRuleSetEdgeClassRequest,
      io.github.panyam.agni.v1.webapi.RuleSetEdgeClass> getUpdateRuleSetEdgeClassMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "UpdateRuleSetEdgeClass",
      requestType = io.github.panyam.agni.v1.webapi.UpdateRuleSetEdgeClassRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.RuleSetEdgeClass.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateRuleSetEdgeClassRequest,
      io.github.panyam.agni.v1.webapi.RuleSetEdgeClass> getUpdateRuleSetEdgeClassMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateRuleSetEdgeClassRequest, io.github.panyam.agni.v1.webapi.RuleSetEdgeClass> getUpdateRuleSetEdgeClassMethod;
    if ((getUpdateRuleSetEdgeClassMethod = RuleSetEdgeClassServiceGrpc.getUpdateRuleSetEdgeClassMethod) == null) {
      synchronized (RuleSetEdgeClassServiceGrpc.class) {
        if ((getUpdateRuleSetEdgeClassMethod = RuleSetEdgeClassServiceGrpc.getUpdateRuleSetEdgeClassMethod) == null) {
          RuleSetEdgeClassServiceGrpc.getUpdateRuleSetEdgeClassMethod = getUpdateRuleSetEdgeClassMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.UpdateRuleSetEdgeClassRequest, io.github.panyam.agni.v1.webapi.RuleSetEdgeClass>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "UpdateRuleSetEdgeClass"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.UpdateRuleSetEdgeClassRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.RuleSetEdgeClass.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetEdgeClassServiceMethodDescriptorSupplier("UpdateRuleSetEdgeClass"))
              .build();
        }
      }
    }
    return getUpdateRuleSetEdgeClassMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest,
      com.google.protobuf.Empty> getDeleteRuleSetEdgeClassMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "DeleteRuleSetEdgeClass",
      requestType = io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest.class,
      responseType = com.google.protobuf.Empty.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest,
      com.google.protobuf.Empty> getDeleteRuleSetEdgeClassMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest, com.google.protobuf.Empty> getDeleteRuleSetEdgeClassMethod;
    if ((getDeleteRuleSetEdgeClassMethod = RuleSetEdgeClassServiceGrpc.getDeleteRuleSetEdgeClassMethod) == null) {
      synchronized (RuleSetEdgeClassServiceGrpc.class) {
        if ((getDeleteRuleSetEdgeClassMethod = RuleSetEdgeClassServiceGrpc.getDeleteRuleSetEdgeClassMethod) == null) {
          RuleSetEdgeClassServiceGrpc.getDeleteRuleSetEdgeClassMethod = getDeleteRuleSetEdgeClassMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest, com.google.protobuf.Empty>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "DeleteRuleSetEdgeClass"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  com.google.protobuf.Empty.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetEdgeClassServiceMethodDescriptorSupplier("DeleteRuleSetEdgeClass"))
              .build();
        }
      }
    }
    return getDeleteRuleSetEdgeClassMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetEdgeClassesRequest,
      io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse> getBatchUpdateRuleSetEdgeClassesMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "BatchUpdateRuleSetEdgeClasses",
      requestType = io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetEdgeClassesRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetEdgeClassesRequest,
      io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse> getBatchUpdateRuleSetEdgeClassesMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetEdgeClassesRequest, io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse> getBatchUpdateRuleSetEdgeClassesMethod;
    if ((getBatchUpdateRuleSetEdgeClassesMethod = RuleSetEdgeClassServiceGrpc.getBatchUpdateRuleSetEdgeClassesMethod) == null) {
      synchronized (RuleSetEdgeClassServiceGrpc.class) {
        if ((getBatchUpdateRuleSetEdgeClassesMethod = RuleSetEdgeClassServiceGrpc.getBatchUpdateRuleSetEdgeClassesMethod) == null) {
          RuleSetEdgeClassServiceGrpc.getBatchUpdateRuleSetEdgeClassesMethod = getBatchUpdateRuleSetEdgeClassesMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetEdgeClassesRequest, io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "BatchUpdateRuleSetEdgeClasses"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetEdgeClassesRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetEdgeClassServiceMethodDescriptorSupplier("BatchUpdateRuleSetEdgeClasses"))
              .build();
        }
      }
    }
    return getBatchUpdateRuleSetEdgeClassesMethod;
  }

  /**
   * Creates a new async stub that supports all call types for the service
   */
  public static RuleSetEdgeClassServiceStub newStub(io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<RuleSetEdgeClassServiceStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<RuleSetEdgeClassServiceStub>() {
        @java.lang.Override
        public RuleSetEdgeClassServiceStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new RuleSetEdgeClassServiceStub(channel, callOptions);
        }
      };
    return RuleSetEdgeClassServiceStub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports all types of calls on the service
   */
  public static RuleSetEdgeClassServiceBlockingV2Stub newBlockingV2Stub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<RuleSetEdgeClassServiceBlockingV2Stub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<RuleSetEdgeClassServiceBlockingV2Stub>() {
        @java.lang.Override
        public RuleSetEdgeClassServiceBlockingV2Stub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new RuleSetEdgeClassServiceBlockingV2Stub(channel, callOptions);
        }
      };
    return RuleSetEdgeClassServiceBlockingV2Stub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports unary and streaming output calls on the service
   */
  public static RuleSetEdgeClassServiceBlockingStub newBlockingStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<RuleSetEdgeClassServiceBlockingStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<RuleSetEdgeClassServiceBlockingStub>() {
        @java.lang.Override
        public RuleSetEdgeClassServiceBlockingStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new RuleSetEdgeClassServiceBlockingStub(channel, callOptions);
        }
      };
    return RuleSetEdgeClassServiceBlockingStub.newStub(factory, channel);
  }

  /**
   * Creates a new ListenableFuture-style stub that supports unary calls on the service
   */
  public static RuleSetEdgeClassServiceFutureStub newFutureStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<RuleSetEdgeClassServiceFutureStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<RuleSetEdgeClassServiceFutureStub>() {
        @java.lang.Override
        public RuleSetEdgeClassServiceFutureStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new RuleSetEdgeClassServiceFutureStub(channel, callOptions);
        }
      };
    return RuleSetEdgeClassServiceFutureStub.newStub(factory, channel);
  }

  /**
   * <pre>
   * RuleSetEdgeClassService edits a rule set's edge classes: what a path may cross, such as a series
   * resistor, and where it stops. A list is in name order.
   * </pre>
   */
  public interface AsyncService {

    /**
     * <pre>
     * GetRuleSetEdgeClass returns one edge class. One the rule set does not declare is NOT_FOUND.
     * </pre>
     */
    default void getRuleSetEdgeClass(io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetEdgeClass> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetRuleSetEdgeClassMethod(), responseObserver);
    }

    /**
     */
    default void listRuleSetEdgeClasses(io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListRuleSetEdgeClassesMethod(), responseObserver);
    }

    /**
     * <pre>
     * BatchGetRuleSetEdgeClasses returns the edge classes names lists, in that order. One the rule set
     * does not declare fails the batch with NOT_FOUND.
     * </pre>
     */
    default void batchGetRuleSetEdgeClasses(io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getBatchGetRuleSetEdgeClassesMethod(), responseObserver);
    }

    /**
     * <pre>
     * CreateRuleSetEdgeClass declares an edge class, in the draft. An id the draft's rule set already
     * declares is ALREADY_EXISTS.
     * </pre>
     */
    default void createRuleSetEdgeClass(io.github.panyam.agni.v1.webapi.CreateRuleSetEdgeClassRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetEdgeClass> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getCreateRuleSetEdgeClassMethod(), responseObserver);
    }

    /**
     * <pre>
     * UpdateRuleSetEdgeClass writes the fields update_mask names, each "edge_class" or
     * "edge_class.&lt;field&gt;". One the draft's rule set does not declare is NOT_FOUND, unless allow_missing
     * declares it.
     * </pre>
     */
    default void updateRuleSetEdgeClass(io.github.panyam.agni.v1.webapi.UpdateRuleSetEdgeClassRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetEdgeClass> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getUpdateRuleSetEdgeClassMethod(), responseObserver);
    }

    /**
     * <pre>
     * DeleteRuleSetEdgeClass removes an edge class, in the draft. An assert that still names it makes
     * the write INVALID_ARGUMENT.
     * </pre>
     */
    default void deleteRuleSetEdgeClass(io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getDeleteRuleSetEdgeClassMethod(), responseObserver);
    }

    /**
     */
    default void batchUpdateRuleSetEdgeClasses(io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetEdgeClassesRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getBatchUpdateRuleSetEdgeClassesMethod(), responseObserver);
    }
  }

  /**
   * Base class for the server implementation of the service RuleSetEdgeClassService.
   * <pre>
   * RuleSetEdgeClassService edits a rule set's edge classes: what a path may cross, such as a series
   * resistor, and where it stops. A list is in name order.
   * </pre>
   */
  public static abstract class RuleSetEdgeClassServiceImplBase
      implements io.grpc.BindableService, AsyncService {

    @java.lang.Override public final io.grpc.ServerServiceDefinition bindService() {
      return RuleSetEdgeClassServiceGrpc.bindService(this);
    }
  }

  /**
   * A stub to allow clients to do asynchronous rpc calls to service RuleSetEdgeClassService.
   * <pre>
   * RuleSetEdgeClassService edits a rule set's edge classes: what a path may cross, such as a series
   * resistor, and where it stops. A list is in name order.
   * </pre>
   */
  public static final class RuleSetEdgeClassServiceStub
      extends io.grpc.stub.AbstractAsyncStub<RuleSetEdgeClassServiceStub> {
    private RuleSetEdgeClassServiceStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected RuleSetEdgeClassServiceStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new RuleSetEdgeClassServiceStub(channel, callOptions);
    }

    /**
     * <pre>
     * GetRuleSetEdgeClass returns one edge class. One the rule set does not declare is NOT_FOUND.
     * </pre>
     */
    public void getRuleSetEdgeClass(io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetEdgeClass> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetRuleSetEdgeClassMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void listRuleSetEdgeClasses(io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListRuleSetEdgeClassesMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * BatchGetRuleSetEdgeClasses returns the edge classes names lists, in that order. One the rule set
     * does not declare fails the batch with NOT_FOUND.
     * </pre>
     */
    public void batchGetRuleSetEdgeClasses(io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getBatchGetRuleSetEdgeClassesMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * CreateRuleSetEdgeClass declares an edge class, in the draft. An id the draft's rule set already
     * declares is ALREADY_EXISTS.
     * </pre>
     */
    public void createRuleSetEdgeClass(io.github.panyam.agni.v1.webapi.CreateRuleSetEdgeClassRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetEdgeClass> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getCreateRuleSetEdgeClassMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * UpdateRuleSetEdgeClass writes the fields update_mask names, each "edge_class" or
     * "edge_class.&lt;field&gt;". One the draft's rule set does not declare is NOT_FOUND, unless allow_missing
     * declares it.
     * </pre>
     */
    public void updateRuleSetEdgeClass(io.github.panyam.agni.v1.webapi.UpdateRuleSetEdgeClassRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetEdgeClass> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getUpdateRuleSetEdgeClassMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * DeleteRuleSetEdgeClass removes an edge class, in the draft. An assert that still names it makes
     * the write INVALID_ARGUMENT.
     * </pre>
     */
    public void deleteRuleSetEdgeClass(io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getDeleteRuleSetEdgeClassMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void batchUpdateRuleSetEdgeClasses(io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetEdgeClassesRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getBatchUpdateRuleSetEdgeClassesMethod(), getCallOptions()), request, responseObserver);
    }
  }

  /**
   * A stub to allow clients to do synchronous rpc calls to service RuleSetEdgeClassService.
   * <pre>
   * RuleSetEdgeClassService edits a rule set's edge classes: what a path may cross, such as a series
   * resistor, and where it stops. A list is in name order.
   * </pre>
   */
  public static final class RuleSetEdgeClassServiceBlockingV2Stub
      extends io.grpc.stub.AbstractBlockingStub<RuleSetEdgeClassServiceBlockingV2Stub> {
    private RuleSetEdgeClassServiceBlockingV2Stub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected RuleSetEdgeClassServiceBlockingV2Stub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new RuleSetEdgeClassServiceBlockingV2Stub(channel, callOptions);
    }

    /**
     * <pre>
     * GetRuleSetEdgeClass returns one edge class. One the rule set does not declare is NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RuleSetEdgeClass getRuleSetEdgeClass(io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetRuleSetEdgeClassMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse listRuleSetEdgeClasses(io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListRuleSetEdgeClassesMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchGetRuleSetEdgeClasses returns the edge classes names lists, in that order. One the rule set
     * does not declare fails the batch with NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse batchGetRuleSetEdgeClasses(io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getBatchGetRuleSetEdgeClassesMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * CreateRuleSetEdgeClass declares an edge class, in the draft. An id the draft's rule set already
     * declares is ALREADY_EXISTS.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RuleSetEdgeClass createRuleSetEdgeClass(io.github.panyam.agni.v1.webapi.CreateRuleSetEdgeClassRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getCreateRuleSetEdgeClassMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateRuleSetEdgeClass writes the fields update_mask names, each "edge_class" or
     * "edge_class.&lt;field&gt;". One the draft's rule set does not declare is NOT_FOUND, unless allow_missing
     * declares it.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RuleSetEdgeClass updateRuleSetEdgeClass(io.github.panyam.agni.v1.webapi.UpdateRuleSetEdgeClassRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getUpdateRuleSetEdgeClassMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteRuleSetEdgeClass removes an edge class, in the draft. An assert that still names it makes
     * the write INVALID_ARGUMENT.
     * </pre>
     */
    public com.google.protobuf.Empty deleteRuleSetEdgeClass(io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getDeleteRuleSetEdgeClassMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse batchUpdateRuleSetEdgeClasses(io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetEdgeClassesRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getBatchUpdateRuleSetEdgeClassesMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do limited synchronous rpc calls to service RuleSetEdgeClassService.
   * <pre>
   * RuleSetEdgeClassService edits a rule set's edge classes: what a path may cross, such as a series
   * resistor, and where it stops. A list is in name order.
   * </pre>
   */
  public static final class RuleSetEdgeClassServiceBlockingStub
      extends io.grpc.stub.AbstractBlockingStub<RuleSetEdgeClassServiceBlockingStub> {
    private RuleSetEdgeClassServiceBlockingStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected RuleSetEdgeClassServiceBlockingStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new RuleSetEdgeClassServiceBlockingStub(channel, callOptions);
    }

    /**
     * <pre>
     * GetRuleSetEdgeClass returns one edge class. One the rule set does not declare is NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RuleSetEdgeClass getRuleSetEdgeClass(io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetRuleSetEdgeClassMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse listRuleSetEdgeClasses(io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListRuleSetEdgeClassesMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchGetRuleSetEdgeClasses returns the edge classes names lists, in that order. One the rule set
     * does not declare fails the batch with NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse batchGetRuleSetEdgeClasses(io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getBatchGetRuleSetEdgeClassesMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * CreateRuleSetEdgeClass declares an edge class, in the draft. An id the draft's rule set already
     * declares is ALREADY_EXISTS.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RuleSetEdgeClass createRuleSetEdgeClass(io.github.panyam.agni.v1.webapi.CreateRuleSetEdgeClassRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getCreateRuleSetEdgeClassMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateRuleSetEdgeClass writes the fields update_mask names, each "edge_class" or
     * "edge_class.&lt;field&gt;". One the draft's rule set does not declare is NOT_FOUND, unless allow_missing
     * declares it.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RuleSetEdgeClass updateRuleSetEdgeClass(io.github.panyam.agni.v1.webapi.UpdateRuleSetEdgeClassRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getUpdateRuleSetEdgeClassMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteRuleSetEdgeClass removes an edge class, in the draft. An assert that still names it makes
     * the write INVALID_ARGUMENT.
     * </pre>
     */
    public com.google.protobuf.Empty deleteRuleSetEdgeClass(io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getDeleteRuleSetEdgeClassMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse batchUpdateRuleSetEdgeClasses(io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetEdgeClassesRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getBatchUpdateRuleSetEdgeClassesMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do ListenableFuture-style rpc calls to service RuleSetEdgeClassService.
   * <pre>
   * RuleSetEdgeClassService edits a rule set's edge classes: what a path may cross, such as a series
   * resistor, and where it stops. A list is in name order.
   * </pre>
   */
  public static final class RuleSetEdgeClassServiceFutureStub
      extends io.grpc.stub.AbstractFutureStub<RuleSetEdgeClassServiceFutureStub> {
    private RuleSetEdgeClassServiceFutureStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected RuleSetEdgeClassServiceFutureStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new RuleSetEdgeClassServiceFutureStub(channel, callOptions);
    }

    /**
     * <pre>
     * GetRuleSetEdgeClass returns one edge class. One the rule set does not declare is NOT_FOUND.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.RuleSetEdgeClass> getRuleSetEdgeClass(
        io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetRuleSetEdgeClassMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse> listRuleSetEdgeClasses(
        io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListRuleSetEdgeClassesMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * BatchGetRuleSetEdgeClasses returns the edge classes names lists, in that order. One the rule set
     * does not declare fails the batch with NOT_FOUND.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse> batchGetRuleSetEdgeClasses(
        io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getBatchGetRuleSetEdgeClassesMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * CreateRuleSetEdgeClass declares an edge class, in the draft. An id the draft's rule set already
     * declares is ALREADY_EXISTS.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.RuleSetEdgeClass> createRuleSetEdgeClass(
        io.github.panyam.agni.v1.webapi.CreateRuleSetEdgeClassRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getCreateRuleSetEdgeClassMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * UpdateRuleSetEdgeClass writes the fields update_mask names, each "edge_class" or
     * "edge_class.&lt;field&gt;". One the draft's rule set does not declare is NOT_FOUND, unless allow_missing
     * declares it.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.RuleSetEdgeClass> updateRuleSetEdgeClass(
        io.github.panyam.agni.v1.webapi.UpdateRuleSetEdgeClassRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getUpdateRuleSetEdgeClassMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * DeleteRuleSetEdgeClass removes an edge class, in the draft. An assert that still names it makes
     * the write INVALID_ARGUMENT.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<com.google.protobuf.Empty> deleteRuleSetEdgeClass(
        io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getDeleteRuleSetEdgeClassMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse> batchUpdateRuleSetEdgeClasses(
        io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetEdgeClassesRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getBatchUpdateRuleSetEdgeClassesMethod(), getCallOptions()), request);
    }
  }

  private static final int METHODID_GET_RULE_SET_EDGE_CLASS = 0;
  private static final int METHODID_LIST_RULE_SET_EDGE_CLASSES = 1;
  private static final int METHODID_BATCH_GET_RULE_SET_EDGE_CLASSES = 2;
  private static final int METHODID_CREATE_RULE_SET_EDGE_CLASS = 3;
  private static final int METHODID_UPDATE_RULE_SET_EDGE_CLASS = 4;
  private static final int METHODID_DELETE_RULE_SET_EDGE_CLASS = 5;
  private static final int METHODID_BATCH_UPDATE_RULE_SET_EDGE_CLASSES = 6;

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
        case METHODID_GET_RULE_SET_EDGE_CLASS:
          serviceImpl.getRuleSetEdgeClass((io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetEdgeClass>) responseObserver);
          break;
        case METHODID_LIST_RULE_SET_EDGE_CLASSES:
          serviceImpl.listRuleSetEdgeClasses((io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse>) responseObserver);
          break;
        case METHODID_BATCH_GET_RULE_SET_EDGE_CLASSES:
          serviceImpl.batchGetRuleSetEdgeClasses((io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse>) responseObserver);
          break;
        case METHODID_CREATE_RULE_SET_EDGE_CLASS:
          serviceImpl.createRuleSetEdgeClass((io.github.panyam.agni.v1.webapi.CreateRuleSetEdgeClassRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetEdgeClass>) responseObserver);
          break;
        case METHODID_UPDATE_RULE_SET_EDGE_CLASS:
          serviceImpl.updateRuleSetEdgeClass((io.github.panyam.agni.v1.webapi.UpdateRuleSetEdgeClassRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetEdgeClass>) responseObserver);
          break;
        case METHODID_DELETE_RULE_SET_EDGE_CLASS:
          serviceImpl.deleteRuleSetEdgeClass((io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest) request,
              (io.grpc.stub.StreamObserver<com.google.protobuf.Empty>) responseObserver);
          break;
        case METHODID_BATCH_UPDATE_RULE_SET_EDGE_CLASSES:
          serviceImpl.batchUpdateRuleSetEdgeClasses((io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetEdgeClassesRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse>) responseObserver);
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
          getGetRuleSetEdgeClassMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest,
              io.github.panyam.agni.v1.webapi.RuleSetEdgeClass>(
                service, METHODID_GET_RULE_SET_EDGE_CLASS)))
        .addMethod(
          getListRuleSetEdgeClassesMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest,
              io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse>(
                service, METHODID_LIST_RULE_SET_EDGE_CLASSES)))
        .addMethod(
          getBatchGetRuleSetEdgeClassesMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.BatchGetRuleSetPartsRequest,
              io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse>(
                service, METHODID_BATCH_GET_RULE_SET_EDGE_CLASSES)))
        .addMethod(
          getCreateRuleSetEdgeClassMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.CreateRuleSetEdgeClassRequest,
              io.github.panyam.agni.v1.webapi.RuleSetEdgeClass>(
                service, METHODID_CREATE_RULE_SET_EDGE_CLASS)))
        .addMethod(
          getUpdateRuleSetEdgeClassMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.UpdateRuleSetEdgeClassRequest,
              io.github.panyam.agni.v1.webapi.RuleSetEdgeClass>(
                service, METHODID_UPDATE_RULE_SET_EDGE_CLASS)))
        .addMethod(
          getDeleteRuleSetEdgeClassMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.DeleteRuleSetPartRequest,
              com.google.protobuf.Empty>(
                service, METHODID_DELETE_RULE_SET_EDGE_CLASS)))
        .addMethod(
          getBatchUpdateRuleSetEdgeClassesMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.BatchUpdateRuleSetEdgeClassesRequest,
              io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse>(
                service, METHODID_BATCH_UPDATE_RULE_SET_EDGE_CLASSES)))
        .build();
  }

  private static abstract class RuleSetEdgeClassServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoFileDescriptorSupplier, io.grpc.protobuf.ProtoServiceDescriptorSupplier {
    RuleSetEdgeClassServiceBaseDescriptorSupplier() {}

    @java.lang.Override
    public com.google.protobuf.Descriptors.FileDescriptor getFileDescriptor() {
      return io.github.panyam.agni.v1.webapi.RuleSetSectionsProto.getDescriptor();
    }

    @java.lang.Override
    public com.google.protobuf.Descriptors.ServiceDescriptor getServiceDescriptor() {
      return getFileDescriptor().findServiceByName("RuleSetEdgeClassService");
    }
  }

  private static final class RuleSetEdgeClassServiceFileDescriptorSupplier
      extends RuleSetEdgeClassServiceBaseDescriptorSupplier {
    RuleSetEdgeClassServiceFileDescriptorSupplier() {}
  }

  private static final class RuleSetEdgeClassServiceMethodDescriptorSupplier
      extends RuleSetEdgeClassServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoMethodDescriptorSupplier {
    private final java.lang.String methodName;

    RuleSetEdgeClassServiceMethodDescriptorSupplier(java.lang.String methodName) {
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
      synchronized (RuleSetEdgeClassServiceGrpc.class) {
        result = serviceDescriptor;
        if (result == null) {
          serviceDescriptor = result = io.grpc.ServiceDescriptor.newBuilder(SERVICE_NAME)
              .setSchemaDescriptor(new RuleSetEdgeClassServiceFileDescriptorSupplier())
              .addMethod(getGetRuleSetEdgeClassMethod())
              .addMethod(getListRuleSetEdgeClassesMethod())
              .addMethod(getBatchGetRuleSetEdgeClassesMethod())
              .addMethod(getCreateRuleSetEdgeClassMethod())
              .addMethod(getUpdateRuleSetEdgeClassMethod())
              .addMethod(getDeleteRuleSetEdgeClassMethod())
              .addMethod(getBatchUpdateRuleSetEdgeClassesMethod())
              .build();
        }
      }
    }
    return result;
  }
}
