package io.github.panyam.agni.v1.webapi;

import static io.grpc.MethodDescriptor.generateFullMethodName;

/**
 * <pre>
 * PropertyService answers questions about the claims a snapshot was read with.
 * </pre>
 */
@io.grpc.stub.annotations.GrpcGenerated
public final class PropertyServiceGrpc {

  private PropertyServiceGrpc() {}

  public static final java.lang.String SERVICE_NAME = "agni.v1.webapi.PropertyService";

  // Static method descriptors that strictly reflect the proto.
  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ExplainEntityRequest,
      io.github.panyam.agni.v1.webapi.ExplainEntityResponse> getExplainEntityMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ExplainEntity",
      requestType = io.github.panyam.agni.v1.webapi.ExplainEntityRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ExplainEntityResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ExplainEntityRequest,
      io.github.panyam.agni.v1.webapi.ExplainEntityResponse> getExplainEntityMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ExplainEntityRequest, io.github.panyam.agni.v1.webapi.ExplainEntityResponse> getExplainEntityMethod;
    if ((getExplainEntityMethod = PropertyServiceGrpc.getExplainEntityMethod) == null) {
      synchronized (PropertyServiceGrpc.class) {
        if ((getExplainEntityMethod = PropertyServiceGrpc.getExplainEntityMethod) == null) {
          PropertyServiceGrpc.getExplainEntityMethod = getExplainEntityMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ExplainEntityRequest, io.github.panyam.agni.v1.webapi.ExplainEntityResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ExplainEntity"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ExplainEntityRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ExplainEntityResponse.getDefaultInstance()))
              .setSchemaDescriptor(new PropertyServiceMethodDescriptorSupplier("ExplainEntity"))
              .build();
        }
      }
    }
    return getExplainEntityMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListClaimsRequest,
      io.github.panyam.agni.v1.webapi.ListClaimsResponse> getListClaimsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListClaims",
      requestType = io.github.panyam.agni.v1.webapi.ListClaimsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListClaimsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListClaimsRequest,
      io.github.panyam.agni.v1.webapi.ListClaimsResponse> getListClaimsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListClaimsRequest, io.github.panyam.agni.v1.webapi.ListClaimsResponse> getListClaimsMethod;
    if ((getListClaimsMethod = PropertyServiceGrpc.getListClaimsMethod) == null) {
      synchronized (PropertyServiceGrpc.class) {
        if ((getListClaimsMethod = PropertyServiceGrpc.getListClaimsMethod) == null) {
          PropertyServiceGrpc.getListClaimsMethod = getListClaimsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListClaimsRequest, io.github.panyam.agni.v1.webapi.ListClaimsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListClaims"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListClaimsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListClaimsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new PropertyServiceMethodDescriptorSupplier("ListClaims"))
              .build();
        }
      }
    }
    return getListClaimsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CompareAssignmentsRequest,
      io.github.panyam.agni.v1.webapi.CompareAssignmentsResponse> getCompareAssignmentsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "CompareAssignments",
      requestType = io.github.panyam.agni.v1.webapi.CompareAssignmentsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.CompareAssignmentsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CompareAssignmentsRequest,
      io.github.panyam.agni.v1.webapi.CompareAssignmentsResponse> getCompareAssignmentsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CompareAssignmentsRequest, io.github.panyam.agni.v1.webapi.CompareAssignmentsResponse> getCompareAssignmentsMethod;
    if ((getCompareAssignmentsMethod = PropertyServiceGrpc.getCompareAssignmentsMethod) == null) {
      synchronized (PropertyServiceGrpc.class) {
        if ((getCompareAssignmentsMethod = PropertyServiceGrpc.getCompareAssignmentsMethod) == null) {
          PropertyServiceGrpc.getCompareAssignmentsMethod = getCompareAssignmentsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.CompareAssignmentsRequest, io.github.panyam.agni.v1.webapi.CompareAssignmentsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "CompareAssignments"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.CompareAssignmentsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.CompareAssignmentsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new PropertyServiceMethodDescriptorSupplier("CompareAssignments"))
              .build();
        }
      }
    }
    return getCompareAssignmentsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetAssignmentRequest,
      io.github.panyam.agni.v1.webapi.EffectiveAssignment> getGetAssignmentMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetAssignment",
      requestType = io.github.panyam.agni.v1.webapi.GetAssignmentRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.EffectiveAssignment.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetAssignmentRequest,
      io.github.panyam.agni.v1.webapi.EffectiveAssignment> getGetAssignmentMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetAssignmentRequest, io.github.panyam.agni.v1.webapi.EffectiveAssignment> getGetAssignmentMethod;
    if ((getGetAssignmentMethod = PropertyServiceGrpc.getGetAssignmentMethod) == null) {
      synchronized (PropertyServiceGrpc.class) {
        if ((getGetAssignmentMethod = PropertyServiceGrpc.getGetAssignmentMethod) == null) {
          PropertyServiceGrpc.getGetAssignmentMethod = getGetAssignmentMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetAssignmentRequest, io.github.panyam.agni.v1.webapi.EffectiveAssignment>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetAssignment"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetAssignmentRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.EffectiveAssignment.getDefaultInstance()))
              .setSchemaDescriptor(new PropertyServiceMethodDescriptorSupplier("GetAssignment"))
              .build();
        }
      }
    }
    return getGetAssignmentMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListAssignmentsRequest,
      io.github.panyam.agni.v1.webapi.ListAssignmentsResponse> getListAssignmentsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListAssignments",
      requestType = io.github.panyam.agni.v1.webapi.ListAssignmentsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListAssignmentsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListAssignmentsRequest,
      io.github.panyam.agni.v1.webapi.ListAssignmentsResponse> getListAssignmentsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListAssignmentsRequest, io.github.panyam.agni.v1.webapi.ListAssignmentsResponse> getListAssignmentsMethod;
    if ((getListAssignmentsMethod = PropertyServiceGrpc.getListAssignmentsMethod) == null) {
      synchronized (PropertyServiceGrpc.class) {
        if ((getListAssignmentsMethod = PropertyServiceGrpc.getListAssignmentsMethod) == null) {
          PropertyServiceGrpc.getListAssignmentsMethod = getListAssignmentsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListAssignmentsRequest, io.github.panyam.agni.v1.webapi.ListAssignmentsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListAssignments"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListAssignmentsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListAssignmentsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new PropertyServiceMethodDescriptorSupplier("ListAssignments"))
              .build();
        }
      }
    }
    return getListAssignmentsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListLensKeysRequest,
      io.github.panyam.agni.v1.webapi.ListLensKeysResponse> getListLensKeysMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListLensKeys",
      requestType = io.github.panyam.agni.v1.webapi.ListLensKeysRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListLensKeysResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListLensKeysRequest,
      io.github.panyam.agni.v1.webapi.ListLensKeysResponse> getListLensKeysMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListLensKeysRequest, io.github.panyam.agni.v1.webapi.ListLensKeysResponse> getListLensKeysMethod;
    if ((getListLensKeysMethod = PropertyServiceGrpc.getListLensKeysMethod) == null) {
      synchronized (PropertyServiceGrpc.class) {
        if ((getListLensKeysMethod = PropertyServiceGrpc.getListLensKeysMethod) == null) {
          PropertyServiceGrpc.getListLensKeysMethod = getListLensKeysMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListLensKeysRequest, io.github.panyam.agni.v1.webapi.ListLensKeysResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListLensKeys"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListLensKeysRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListLensKeysResponse.getDefaultInstance()))
              .setSchemaDescriptor(new PropertyServiceMethodDescriptorSupplier("ListLensKeys"))
              .build();
        }
      }
    }
    return getListLensKeysMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListKeyValuesRequest,
      io.github.panyam.agni.v1.webapi.ListKeyValuesResponse> getListKeyValuesMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListKeyValues",
      requestType = io.github.panyam.agni.v1.webapi.ListKeyValuesRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListKeyValuesResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListKeyValuesRequest,
      io.github.panyam.agni.v1.webapi.ListKeyValuesResponse> getListKeyValuesMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListKeyValuesRequest, io.github.panyam.agni.v1.webapi.ListKeyValuesResponse> getListKeyValuesMethod;
    if ((getListKeyValuesMethod = PropertyServiceGrpc.getListKeyValuesMethod) == null) {
      synchronized (PropertyServiceGrpc.class) {
        if ((getListKeyValuesMethod = PropertyServiceGrpc.getListKeyValuesMethod) == null) {
          PropertyServiceGrpc.getListKeyValuesMethod = getListKeyValuesMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListKeyValuesRequest, io.github.panyam.agni.v1.webapi.ListKeyValuesResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListKeyValues"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListKeyValuesRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListKeyValuesResponse.getDefaultInstance()))
              .setSchemaDescriptor(new PropertyServiceMethodDescriptorSupplier("ListKeyValues"))
              .build();
        }
      }
    }
    return getListKeyValuesMethod;
  }

  /**
   * Creates a new async stub that supports all call types for the service
   */
  public static PropertyServiceStub newStub(io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<PropertyServiceStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<PropertyServiceStub>() {
        @java.lang.Override
        public PropertyServiceStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new PropertyServiceStub(channel, callOptions);
        }
      };
    return PropertyServiceStub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports all types of calls on the service
   */
  public static PropertyServiceBlockingV2Stub newBlockingV2Stub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<PropertyServiceBlockingV2Stub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<PropertyServiceBlockingV2Stub>() {
        @java.lang.Override
        public PropertyServiceBlockingV2Stub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new PropertyServiceBlockingV2Stub(channel, callOptions);
        }
      };
    return PropertyServiceBlockingV2Stub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports unary and streaming output calls on the service
   */
  public static PropertyServiceBlockingStub newBlockingStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<PropertyServiceBlockingStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<PropertyServiceBlockingStub>() {
        @java.lang.Override
        public PropertyServiceBlockingStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new PropertyServiceBlockingStub(channel, callOptions);
        }
      };
    return PropertyServiceBlockingStub.newStub(factory, channel);
  }

  /**
   * Creates a new ListenableFuture-style stub that supports unary calls on the service
   */
  public static PropertyServiceFutureStub newFutureStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<PropertyServiceFutureStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<PropertyServiceFutureStub>() {
        @java.lang.Override
        public PropertyServiceFutureStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new PropertyServiceFutureStub(channel, callOptions);
        }
      };
    return PropertyServiceFutureStub.newStub(factory, channel);
  }

  /**
   * <pre>
   * PropertyService answers questions about the claims a snapshot was read with.
   * </pre>
   */
  public interface AsyncService {

    /**
     * <pre>
     * ExplainEntity returns every claim on one net, pin or component, with its source and layer, and
     * the agreement between its claims of different kinds. An entity missing from the design is
     * NOT_FOUND.
     * </pre>
     */
    default void explainEntity(io.github.panyam.agni.v1.webapi.ExplainEntityRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ExplainEntityResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getExplainEntityMethod(), responseObserver);
    }

    /**
     * <pre>
     * ListClaims returns the claims of every entity in the snapshot, one row each, filtered and paged.
     * A filter that does not parse, or names a field it does not know, is INVALID_ARGUMENT.
     * </pre>
     */
    default void listClaims(io.github.panyam.agni.v1.webapi.ListClaimsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListClaimsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListClaimsMethod(), responseObserver);
    }

    /**
     * <pre>
     * CompareAssignments reads each snapshot again with a change to its assignments, runs the rule
     * catalog over both reads, and returns the claims, roles and findings that change. The change is a
     * value, so nothing is stored, and it runs in the browser engine as on a server.
     * </pre>
     */
    default void compareAssignments(io.github.panyam.agni.v1.webapi.CompareAssignmentsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.CompareAssignmentsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getCompareAssignmentsMethod(), responseObserver);
    }

    /**
     * <pre>
     * GetAssignment returns one assignment in effect on a snapshot, the one a claim's assignment field
     * names, with the layer it is defined in and the layer of each of its patterns (agni 2421). It
     * answers for every layer, the default pack's included, so it works in the browser engine as on a
     * server. An assignment the snapshot does not have is NOT_FOUND.
     * </pre>
     */
    default void getAssignment(io.github.panyam.agni.v1.webapi.GetAssignmentRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.EffectiveAssignment> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetAssignmentMethod(), responseObserver);
    }

    /**
     * <pre>
     * ListAssignments returns every assignment in effect on a snapshot, the default pack's first, in
     * the order the read applies them.
     * </pre>
     */
    default void listAssignments(io.github.panyam.agni.v1.webapi.ListAssignmentsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListAssignmentsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListAssignmentsMethod(), responseObserver);
    }

    /**
     * <pre>
     * ListLensKeys returns the keys the colour-by lens offers on a snapshot: every key a net has a
     * counting claim for, except a voltage or a current, with how many nets carry it and how many
     * values they take (agni issue 2425).
     * </pre>
     */
    default void listLensKeys(io.github.panyam.agni.v1.webapi.ListLensKeysRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListLensKeysResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListLensKeysMethod(), responseObserver);
    }

    /**
     * <pre>
     * ListKeyValues returns every net of a snapshot with its effective value of one key, the one
     * ReadProperty's effective reading takes, and whether its claims disagree. A net with no counting
     * claim for the key has an empty value. A key the lens does not offer, such as volts, is
     * INVALID_ARGUMENT.
     * </pre>
     */
    default void listKeyValues(io.github.panyam.agni.v1.webapi.ListKeyValuesRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListKeyValuesResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListKeyValuesMethod(), responseObserver);
    }
  }

  /**
   * Base class for the server implementation of the service PropertyService.
   * <pre>
   * PropertyService answers questions about the claims a snapshot was read with.
   * </pre>
   */
  public static abstract class PropertyServiceImplBase
      implements io.grpc.BindableService, AsyncService {

    @java.lang.Override public final io.grpc.ServerServiceDefinition bindService() {
      return PropertyServiceGrpc.bindService(this);
    }
  }

  /**
   * A stub to allow clients to do asynchronous rpc calls to service PropertyService.
   * <pre>
   * PropertyService answers questions about the claims a snapshot was read with.
   * </pre>
   */
  public static final class PropertyServiceStub
      extends io.grpc.stub.AbstractAsyncStub<PropertyServiceStub> {
    private PropertyServiceStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected PropertyServiceStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new PropertyServiceStub(channel, callOptions);
    }

    /**
     * <pre>
     * ExplainEntity returns every claim on one net, pin or component, with its source and layer, and
     * the agreement between its claims of different kinds. An entity missing from the design is
     * NOT_FOUND.
     * </pre>
     */
    public void explainEntity(io.github.panyam.agni.v1.webapi.ExplainEntityRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ExplainEntityResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getExplainEntityMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ListClaims returns the claims of every entity in the snapshot, one row each, filtered and paged.
     * A filter that does not parse, or names a field it does not know, is INVALID_ARGUMENT.
     * </pre>
     */
    public void listClaims(io.github.panyam.agni.v1.webapi.ListClaimsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListClaimsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListClaimsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * CompareAssignments reads each snapshot again with a change to its assignments, runs the rule
     * catalog over both reads, and returns the claims, roles and findings that change. The change is a
     * value, so nothing is stored, and it runs in the browser engine as on a server.
     * </pre>
     */
    public void compareAssignments(io.github.panyam.agni.v1.webapi.CompareAssignmentsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.CompareAssignmentsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getCompareAssignmentsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * GetAssignment returns one assignment in effect on a snapshot, the one a claim's assignment field
     * names, with the layer it is defined in and the layer of each of its patterns (agni 2421). It
     * answers for every layer, the default pack's included, so it works in the browser engine as on a
     * server. An assignment the snapshot does not have is NOT_FOUND.
     * </pre>
     */
    public void getAssignment(io.github.panyam.agni.v1.webapi.GetAssignmentRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.EffectiveAssignment> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetAssignmentMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ListAssignments returns every assignment in effect on a snapshot, the default pack's first, in
     * the order the read applies them.
     * </pre>
     */
    public void listAssignments(io.github.panyam.agni.v1.webapi.ListAssignmentsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListAssignmentsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListAssignmentsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ListLensKeys returns the keys the colour-by lens offers on a snapshot: every key a net has a
     * counting claim for, except a voltage or a current, with how many nets carry it and how many
     * values they take (agni issue 2425).
     * </pre>
     */
    public void listLensKeys(io.github.panyam.agni.v1.webapi.ListLensKeysRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListLensKeysResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListLensKeysMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ListKeyValues returns every net of a snapshot with its effective value of one key, the one
     * ReadProperty's effective reading takes, and whether its claims disagree. A net with no counting
     * claim for the key has an empty value. A key the lens does not offer, such as volts, is
     * INVALID_ARGUMENT.
     * </pre>
     */
    public void listKeyValues(io.github.panyam.agni.v1.webapi.ListKeyValuesRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListKeyValuesResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListKeyValuesMethod(), getCallOptions()), request, responseObserver);
    }
  }

  /**
   * A stub to allow clients to do synchronous rpc calls to service PropertyService.
   * <pre>
   * PropertyService answers questions about the claims a snapshot was read with.
   * </pre>
   */
  public static final class PropertyServiceBlockingV2Stub
      extends io.grpc.stub.AbstractBlockingStub<PropertyServiceBlockingV2Stub> {
    private PropertyServiceBlockingV2Stub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected PropertyServiceBlockingV2Stub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new PropertyServiceBlockingV2Stub(channel, callOptions);
    }

    /**
     * <pre>
     * ExplainEntity returns every claim on one net, pin or component, with its source and layer, and
     * the agreement between its claims of different kinds. An entity missing from the design is
     * NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ExplainEntityResponse explainEntity(io.github.panyam.agni.v1.webapi.ExplainEntityRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getExplainEntityMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListClaims returns the claims of every entity in the snapshot, one row each, filtered and paged.
     * A filter that does not parse, or names a field it does not know, is INVALID_ARGUMENT.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListClaimsResponse listClaims(io.github.panyam.agni.v1.webapi.ListClaimsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListClaimsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * CompareAssignments reads each snapshot again with a change to its assignments, runs the rule
     * catalog over both reads, and returns the claims, roles and findings that change. The change is a
     * value, so nothing is stored, and it runs in the browser engine as on a server.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.CompareAssignmentsResponse compareAssignments(io.github.panyam.agni.v1.webapi.CompareAssignmentsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getCompareAssignmentsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetAssignment returns one assignment in effect on a snapshot, the one a claim's assignment field
     * names, with the layer it is defined in and the layer of each of its patterns (agni 2421). It
     * answers for every layer, the default pack's included, so it works in the browser engine as on a
     * server. An assignment the snapshot does not have is NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.EffectiveAssignment getAssignment(io.github.panyam.agni.v1.webapi.GetAssignmentRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetAssignmentMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListAssignments returns every assignment in effect on a snapshot, the default pack's first, in
     * the order the read applies them.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListAssignmentsResponse listAssignments(io.github.panyam.agni.v1.webapi.ListAssignmentsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListAssignmentsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListLensKeys returns the keys the colour-by lens offers on a snapshot: every key a net has a
     * counting claim for, except a voltage or a current, with how many nets carry it and how many
     * values they take (agni issue 2425).
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListLensKeysResponse listLensKeys(io.github.panyam.agni.v1.webapi.ListLensKeysRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListLensKeysMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListKeyValues returns every net of a snapshot with its effective value of one key, the one
     * ReadProperty's effective reading takes, and whether its claims disagree. A net with no counting
     * claim for the key has an empty value. A key the lens does not offer, such as volts, is
     * INVALID_ARGUMENT.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListKeyValuesResponse listKeyValues(io.github.panyam.agni.v1.webapi.ListKeyValuesRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListKeyValuesMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do limited synchronous rpc calls to service PropertyService.
   * <pre>
   * PropertyService answers questions about the claims a snapshot was read with.
   * </pre>
   */
  public static final class PropertyServiceBlockingStub
      extends io.grpc.stub.AbstractBlockingStub<PropertyServiceBlockingStub> {
    private PropertyServiceBlockingStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected PropertyServiceBlockingStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new PropertyServiceBlockingStub(channel, callOptions);
    }

    /**
     * <pre>
     * ExplainEntity returns every claim on one net, pin or component, with its source and layer, and
     * the agreement between its claims of different kinds. An entity missing from the design is
     * NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ExplainEntityResponse explainEntity(io.github.panyam.agni.v1.webapi.ExplainEntityRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getExplainEntityMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListClaims returns the claims of every entity in the snapshot, one row each, filtered and paged.
     * A filter that does not parse, or names a field it does not know, is INVALID_ARGUMENT.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListClaimsResponse listClaims(io.github.panyam.agni.v1.webapi.ListClaimsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListClaimsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * CompareAssignments reads each snapshot again with a change to its assignments, runs the rule
     * catalog over both reads, and returns the claims, roles and findings that change. The change is a
     * value, so nothing is stored, and it runs in the browser engine as on a server.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.CompareAssignmentsResponse compareAssignments(io.github.panyam.agni.v1.webapi.CompareAssignmentsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getCompareAssignmentsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetAssignment returns one assignment in effect on a snapshot, the one a claim's assignment field
     * names, with the layer it is defined in and the layer of each of its patterns (agni 2421). It
     * answers for every layer, the default pack's included, so it works in the browser engine as on a
     * server. An assignment the snapshot does not have is NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.EffectiveAssignment getAssignment(io.github.panyam.agni.v1.webapi.GetAssignmentRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetAssignmentMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListAssignments returns every assignment in effect on a snapshot, the default pack's first, in
     * the order the read applies them.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListAssignmentsResponse listAssignments(io.github.panyam.agni.v1.webapi.ListAssignmentsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListAssignmentsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListLensKeys returns the keys the colour-by lens offers on a snapshot: every key a net has a
     * counting claim for, except a voltage or a current, with how many nets carry it and how many
     * values they take (agni issue 2425).
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListLensKeysResponse listLensKeys(io.github.panyam.agni.v1.webapi.ListLensKeysRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListLensKeysMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListKeyValues returns every net of a snapshot with its effective value of one key, the one
     * ReadProperty's effective reading takes, and whether its claims disagree. A net with no counting
     * claim for the key has an empty value. A key the lens does not offer, such as volts, is
     * INVALID_ARGUMENT.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListKeyValuesResponse listKeyValues(io.github.panyam.agni.v1.webapi.ListKeyValuesRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListKeyValuesMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do ListenableFuture-style rpc calls to service PropertyService.
   * <pre>
   * PropertyService answers questions about the claims a snapshot was read with.
   * </pre>
   */
  public static final class PropertyServiceFutureStub
      extends io.grpc.stub.AbstractFutureStub<PropertyServiceFutureStub> {
    private PropertyServiceFutureStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected PropertyServiceFutureStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new PropertyServiceFutureStub(channel, callOptions);
    }

    /**
     * <pre>
     * ExplainEntity returns every claim on one net, pin or component, with its source and layer, and
     * the agreement between its claims of different kinds. An entity missing from the design is
     * NOT_FOUND.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ExplainEntityResponse> explainEntity(
        io.github.panyam.agni.v1.webapi.ExplainEntityRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getExplainEntityMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ListClaims returns the claims of every entity in the snapshot, one row each, filtered and paged.
     * A filter that does not parse, or names a field it does not know, is INVALID_ARGUMENT.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListClaimsResponse> listClaims(
        io.github.panyam.agni.v1.webapi.ListClaimsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListClaimsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * CompareAssignments reads each snapshot again with a change to its assignments, runs the rule
     * catalog over both reads, and returns the claims, roles and findings that change. The change is a
     * value, so nothing is stored, and it runs in the browser engine as on a server.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.CompareAssignmentsResponse> compareAssignments(
        io.github.panyam.agni.v1.webapi.CompareAssignmentsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getCompareAssignmentsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * GetAssignment returns one assignment in effect on a snapshot, the one a claim's assignment field
     * names, with the layer it is defined in and the layer of each of its patterns (agni 2421). It
     * answers for every layer, the default pack's included, so it works in the browser engine as on a
     * server. An assignment the snapshot does not have is NOT_FOUND.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.EffectiveAssignment> getAssignment(
        io.github.panyam.agni.v1.webapi.GetAssignmentRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetAssignmentMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ListAssignments returns every assignment in effect on a snapshot, the default pack's first, in
     * the order the read applies them.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListAssignmentsResponse> listAssignments(
        io.github.panyam.agni.v1.webapi.ListAssignmentsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListAssignmentsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ListLensKeys returns the keys the colour-by lens offers on a snapshot: every key a net has a
     * counting claim for, except a voltage or a current, with how many nets carry it and how many
     * values they take (agni issue 2425).
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListLensKeysResponse> listLensKeys(
        io.github.panyam.agni.v1.webapi.ListLensKeysRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListLensKeysMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ListKeyValues returns every net of a snapshot with its effective value of one key, the one
     * ReadProperty's effective reading takes, and whether its claims disagree. A net with no counting
     * claim for the key has an empty value. A key the lens does not offer, such as volts, is
     * INVALID_ARGUMENT.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListKeyValuesResponse> listKeyValues(
        io.github.panyam.agni.v1.webapi.ListKeyValuesRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListKeyValuesMethod(), getCallOptions()), request);
    }
  }

  private static final int METHODID_EXPLAIN_ENTITY = 0;
  private static final int METHODID_LIST_CLAIMS = 1;
  private static final int METHODID_COMPARE_ASSIGNMENTS = 2;
  private static final int METHODID_GET_ASSIGNMENT = 3;
  private static final int METHODID_LIST_ASSIGNMENTS = 4;
  private static final int METHODID_LIST_LENS_KEYS = 5;
  private static final int METHODID_LIST_KEY_VALUES = 6;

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
        case METHODID_EXPLAIN_ENTITY:
          serviceImpl.explainEntity((io.github.panyam.agni.v1.webapi.ExplainEntityRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ExplainEntityResponse>) responseObserver);
          break;
        case METHODID_LIST_CLAIMS:
          serviceImpl.listClaims((io.github.panyam.agni.v1.webapi.ListClaimsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListClaimsResponse>) responseObserver);
          break;
        case METHODID_COMPARE_ASSIGNMENTS:
          serviceImpl.compareAssignments((io.github.panyam.agni.v1.webapi.CompareAssignmentsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.CompareAssignmentsResponse>) responseObserver);
          break;
        case METHODID_GET_ASSIGNMENT:
          serviceImpl.getAssignment((io.github.panyam.agni.v1.webapi.GetAssignmentRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.EffectiveAssignment>) responseObserver);
          break;
        case METHODID_LIST_ASSIGNMENTS:
          serviceImpl.listAssignments((io.github.panyam.agni.v1.webapi.ListAssignmentsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListAssignmentsResponse>) responseObserver);
          break;
        case METHODID_LIST_LENS_KEYS:
          serviceImpl.listLensKeys((io.github.panyam.agni.v1.webapi.ListLensKeysRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListLensKeysResponse>) responseObserver);
          break;
        case METHODID_LIST_KEY_VALUES:
          serviceImpl.listKeyValues((io.github.panyam.agni.v1.webapi.ListKeyValuesRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListKeyValuesResponse>) responseObserver);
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
          getExplainEntityMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ExplainEntityRequest,
              io.github.panyam.agni.v1.webapi.ExplainEntityResponse>(
                service, METHODID_EXPLAIN_ENTITY)))
        .addMethod(
          getListClaimsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListClaimsRequest,
              io.github.panyam.agni.v1.webapi.ListClaimsResponse>(
                service, METHODID_LIST_CLAIMS)))
        .addMethod(
          getCompareAssignmentsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.CompareAssignmentsRequest,
              io.github.panyam.agni.v1.webapi.CompareAssignmentsResponse>(
                service, METHODID_COMPARE_ASSIGNMENTS)))
        .addMethod(
          getGetAssignmentMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetAssignmentRequest,
              io.github.panyam.agni.v1.webapi.EffectiveAssignment>(
                service, METHODID_GET_ASSIGNMENT)))
        .addMethod(
          getListAssignmentsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListAssignmentsRequest,
              io.github.panyam.agni.v1.webapi.ListAssignmentsResponse>(
                service, METHODID_LIST_ASSIGNMENTS)))
        .addMethod(
          getListLensKeysMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListLensKeysRequest,
              io.github.panyam.agni.v1.webapi.ListLensKeysResponse>(
                service, METHODID_LIST_LENS_KEYS)))
        .addMethod(
          getListKeyValuesMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListKeyValuesRequest,
              io.github.panyam.agni.v1.webapi.ListKeyValuesResponse>(
                service, METHODID_LIST_KEY_VALUES)))
        .build();
  }

  private static abstract class PropertyServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoFileDescriptorSupplier, io.grpc.protobuf.ProtoServiceDescriptorSupplier {
    PropertyServiceBaseDescriptorSupplier() {}

    @java.lang.Override
    public com.google.protobuf.Descriptors.FileDescriptor getFileDescriptor() {
      return io.github.panyam.agni.v1.webapi.PropertiesProto.getDescriptor();
    }

    @java.lang.Override
    public com.google.protobuf.Descriptors.ServiceDescriptor getServiceDescriptor() {
      return getFileDescriptor().findServiceByName("PropertyService");
    }
  }

  private static final class PropertyServiceFileDescriptorSupplier
      extends PropertyServiceBaseDescriptorSupplier {
    PropertyServiceFileDescriptorSupplier() {}
  }

  private static final class PropertyServiceMethodDescriptorSupplier
      extends PropertyServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoMethodDescriptorSupplier {
    private final java.lang.String methodName;

    PropertyServiceMethodDescriptorSupplier(java.lang.String methodName) {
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
      synchronized (PropertyServiceGrpc.class) {
        result = serviceDescriptor;
        if (result == null) {
          serviceDescriptor = result = io.grpc.ServiceDescriptor.newBuilder(SERVICE_NAME)
              .setSchemaDescriptor(new PropertyServiceFileDescriptorSupplier())
              .addMethod(getExplainEntityMethod())
              .addMethod(getListClaimsMethod())
              .addMethod(getCompareAssignmentsMethod())
              .addMethod(getGetAssignmentMethod())
              .addMethod(getListAssignmentsMethod())
              .addMethod(getListLensKeysMethod())
              .addMethod(getListKeyValuesMethod())
              .build();
        }
      }
    }
    return result;
  }
}
