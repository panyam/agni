package io.github.panyam.agni.v1.param;

import static io.grpc.MethodDescriptor.generateFullMethodName;

/**
 * <pre>
 * DatasheetListingService answers which document covers a part (agni issue 2516). It reads the
 * corpus's index.yaml, one row per document, which the corpus tooling writes. A team's read pods
 * (`agnids params serve`) and the workbench (`agnids serve`) both serve it from the same corpus, so a
 * part with no published spec can still be named with its datasheet.
 * A part matches a row by one of the row's ordering codes (variants), exactly, as
 * param.ParamSet.Lookup matches an MPN. A row's covers, the designations printed on the sheet, never
 * match, since a near-miss part number is a different part.
 * </pre>
 */
@io.grpc.stub.annotations.GrpcGenerated
public final class DatasheetListingServiceGrpc {

  private DatasheetListingServiceGrpc() {}

  public static final java.lang.String SERVICE_NAME = "agni.v1.param.DatasheetListingService";

  // Static method descriptors that strictly reflect the proto.
  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.param.ListDatasheetsRequest,
      io.github.panyam.agni.v1.param.ListDatasheetsResponse> getListDatasheetsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListDatasheets",
      requestType = io.github.panyam.agni.v1.param.ListDatasheetsRequest.class,
      responseType = io.github.panyam.agni.v1.param.ListDatasheetsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.param.ListDatasheetsRequest,
      io.github.panyam.agni.v1.param.ListDatasheetsResponse> getListDatasheetsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.param.ListDatasheetsRequest, io.github.panyam.agni.v1.param.ListDatasheetsResponse> getListDatasheetsMethod;
    if ((getListDatasheetsMethod = DatasheetListingServiceGrpc.getListDatasheetsMethod) == null) {
      synchronized (DatasheetListingServiceGrpc.class) {
        if ((getListDatasheetsMethod = DatasheetListingServiceGrpc.getListDatasheetsMethod) == null) {
          DatasheetListingServiceGrpc.getListDatasheetsMethod = getListDatasheetsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.param.ListDatasheetsRequest, io.github.panyam.agni.v1.param.ListDatasheetsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListDatasheets"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.param.ListDatasheetsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.param.ListDatasheetsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new DatasheetListingServiceMethodDescriptorSupplier("ListDatasheets"))
              .build();
        }
      }
    }
    return getListDatasheetsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.param.GetDatasheetRequest,
      io.github.panyam.agni.v1.param.Datasheet> getGetDatasheetMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetDatasheet",
      requestType = io.github.panyam.agni.v1.param.GetDatasheetRequest.class,
      responseType = io.github.panyam.agni.v1.param.Datasheet.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.param.GetDatasheetRequest,
      io.github.panyam.agni.v1.param.Datasheet> getGetDatasheetMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.param.GetDatasheetRequest, io.github.panyam.agni.v1.param.Datasheet> getGetDatasheetMethod;
    if ((getGetDatasheetMethod = DatasheetListingServiceGrpc.getGetDatasheetMethod) == null) {
      synchronized (DatasheetListingServiceGrpc.class) {
        if ((getGetDatasheetMethod = DatasheetListingServiceGrpc.getGetDatasheetMethod) == null) {
          DatasheetListingServiceGrpc.getGetDatasheetMethod = getGetDatasheetMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.param.GetDatasheetRequest, io.github.panyam.agni.v1.param.Datasheet>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetDatasheet"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.param.GetDatasheetRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.param.Datasheet.getDefaultInstance()))
              .setSchemaDescriptor(new DatasheetListingServiceMethodDescriptorSupplier("GetDatasheet"))
              .build();
        }
      }
    }
    return getGetDatasheetMethod;
  }

  /**
   * Creates a new async stub that supports all call types for the service
   */
  public static DatasheetListingServiceStub newStub(io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<DatasheetListingServiceStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<DatasheetListingServiceStub>() {
        @java.lang.Override
        public DatasheetListingServiceStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new DatasheetListingServiceStub(channel, callOptions);
        }
      };
    return DatasheetListingServiceStub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports all types of calls on the service
   */
  public static DatasheetListingServiceBlockingV2Stub newBlockingV2Stub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<DatasheetListingServiceBlockingV2Stub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<DatasheetListingServiceBlockingV2Stub>() {
        @java.lang.Override
        public DatasheetListingServiceBlockingV2Stub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new DatasheetListingServiceBlockingV2Stub(channel, callOptions);
        }
      };
    return DatasheetListingServiceBlockingV2Stub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports unary and streaming output calls on the service
   */
  public static DatasheetListingServiceBlockingStub newBlockingStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<DatasheetListingServiceBlockingStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<DatasheetListingServiceBlockingStub>() {
        @java.lang.Override
        public DatasheetListingServiceBlockingStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new DatasheetListingServiceBlockingStub(channel, callOptions);
        }
      };
    return DatasheetListingServiceBlockingStub.newStub(factory, channel);
  }

  /**
   * Creates a new ListenableFuture-style stub that supports unary calls on the service
   */
  public static DatasheetListingServiceFutureStub newFutureStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<DatasheetListingServiceFutureStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<DatasheetListingServiceFutureStub>() {
        @java.lang.Override
        public DatasheetListingServiceFutureStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new DatasheetListingServiceFutureStub(channel, callOptions);
        }
      };
    return DatasheetListingServiceFutureStub.newStub(factory, channel);
  }

  /**
   * <pre>
   * DatasheetListingService answers which document covers a part (agni issue 2516). It reads the
   * corpus's index.yaml, one row per document, which the corpus tooling writes. A team's read pods
   * (`agnids params serve`) and the workbench (`agnids serve`) both serve it from the same corpus, so a
   * part with no published spec can still be named with its datasheet.
   * A part matches a row by one of the row's ordering codes (variants), exactly, as
   * param.ParamSet.Lookup matches an MPN. A row's covers, the designations printed on the sheet, never
   * match, since a near-miss part number is a different part.
   * </pre>
   */
  public interface AsyncService {

    /**
     * <pre>
     * ListDatasheets returns the rows that list the request's ordering code among their variants. An
     * empty variant lists every row. A corpus with no index answers no rows.
     * </pre>
     */
    default void listDatasheets(io.github.panyam.agni.v1.param.ListDatasheetsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.param.ListDatasheetsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListDatasheetsMethod(), responseObserver);
    }

    /**
     * <pre>
     * GetDatasheet returns the row for one document, by its pdf path. A path no row has is NOT_FOUND.
     * </pre>
     */
    default void getDatasheet(io.github.panyam.agni.v1.param.GetDatasheetRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.param.Datasheet> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetDatasheetMethod(), responseObserver);
    }
  }

  /**
   * Base class for the server implementation of the service DatasheetListingService.
   * <pre>
   * DatasheetListingService answers which document covers a part (agni issue 2516). It reads the
   * corpus's index.yaml, one row per document, which the corpus tooling writes. A team's read pods
   * (`agnids params serve`) and the workbench (`agnids serve`) both serve it from the same corpus, so a
   * part with no published spec can still be named with its datasheet.
   * A part matches a row by one of the row's ordering codes (variants), exactly, as
   * param.ParamSet.Lookup matches an MPN. A row's covers, the designations printed on the sheet, never
   * match, since a near-miss part number is a different part.
   * </pre>
   */
  public static abstract class DatasheetListingServiceImplBase
      implements io.grpc.BindableService, AsyncService {

    @java.lang.Override public final io.grpc.ServerServiceDefinition bindService() {
      return DatasheetListingServiceGrpc.bindService(this);
    }
  }

  /**
   * A stub to allow clients to do asynchronous rpc calls to service DatasheetListingService.
   * <pre>
   * DatasheetListingService answers which document covers a part (agni issue 2516). It reads the
   * corpus's index.yaml, one row per document, which the corpus tooling writes. A team's read pods
   * (`agnids params serve`) and the workbench (`agnids serve`) both serve it from the same corpus, so a
   * part with no published spec can still be named with its datasheet.
   * A part matches a row by one of the row's ordering codes (variants), exactly, as
   * param.ParamSet.Lookup matches an MPN. A row's covers, the designations printed on the sheet, never
   * match, since a near-miss part number is a different part.
   * </pre>
   */
  public static final class DatasheetListingServiceStub
      extends io.grpc.stub.AbstractAsyncStub<DatasheetListingServiceStub> {
    private DatasheetListingServiceStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected DatasheetListingServiceStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new DatasheetListingServiceStub(channel, callOptions);
    }

    /**
     * <pre>
     * ListDatasheets returns the rows that list the request's ordering code among their variants. An
     * empty variant lists every row. A corpus with no index answers no rows.
     * </pre>
     */
    public void listDatasheets(io.github.panyam.agni.v1.param.ListDatasheetsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.param.ListDatasheetsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListDatasheetsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * GetDatasheet returns the row for one document, by its pdf path. A path no row has is NOT_FOUND.
     * </pre>
     */
    public void getDatasheet(io.github.panyam.agni.v1.param.GetDatasheetRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.param.Datasheet> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetDatasheetMethod(), getCallOptions()), request, responseObserver);
    }
  }

  /**
   * A stub to allow clients to do synchronous rpc calls to service DatasheetListingService.
   * <pre>
   * DatasheetListingService answers which document covers a part (agni issue 2516). It reads the
   * corpus's index.yaml, one row per document, which the corpus tooling writes. A team's read pods
   * (`agnids params serve`) and the workbench (`agnids serve`) both serve it from the same corpus, so a
   * part with no published spec can still be named with its datasheet.
   * A part matches a row by one of the row's ordering codes (variants), exactly, as
   * param.ParamSet.Lookup matches an MPN. A row's covers, the designations printed on the sheet, never
   * match, since a near-miss part number is a different part.
   * </pre>
   */
  public static final class DatasheetListingServiceBlockingV2Stub
      extends io.grpc.stub.AbstractBlockingStub<DatasheetListingServiceBlockingV2Stub> {
    private DatasheetListingServiceBlockingV2Stub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected DatasheetListingServiceBlockingV2Stub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new DatasheetListingServiceBlockingV2Stub(channel, callOptions);
    }

    /**
     * <pre>
     * ListDatasheets returns the rows that list the request's ordering code among their variants. An
     * empty variant lists every row. A corpus with no index answers no rows.
     * </pre>
     */
    public io.github.panyam.agni.v1.param.ListDatasheetsResponse listDatasheets(io.github.panyam.agni.v1.param.ListDatasheetsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListDatasheetsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetDatasheet returns the row for one document, by its pdf path. A path no row has is NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.param.Datasheet getDatasheet(io.github.panyam.agni.v1.param.GetDatasheetRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetDatasheetMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do limited synchronous rpc calls to service DatasheetListingService.
   * <pre>
   * DatasheetListingService answers which document covers a part (agni issue 2516). It reads the
   * corpus's index.yaml, one row per document, which the corpus tooling writes. A team's read pods
   * (`agnids params serve`) and the workbench (`agnids serve`) both serve it from the same corpus, so a
   * part with no published spec can still be named with its datasheet.
   * A part matches a row by one of the row's ordering codes (variants), exactly, as
   * param.ParamSet.Lookup matches an MPN. A row's covers, the designations printed on the sheet, never
   * match, since a near-miss part number is a different part.
   * </pre>
   */
  public static final class DatasheetListingServiceBlockingStub
      extends io.grpc.stub.AbstractBlockingStub<DatasheetListingServiceBlockingStub> {
    private DatasheetListingServiceBlockingStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected DatasheetListingServiceBlockingStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new DatasheetListingServiceBlockingStub(channel, callOptions);
    }

    /**
     * <pre>
     * ListDatasheets returns the rows that list the request's ordering code among their variants. An
     * empty variant lists every row. A corpus with no index answers no rows.
     * </pre>
     */
    public io.github.panyam.agni.v1.param.ListDatasheetsResponse listDatasheets(io.github.panyam.agni.v1.param.ListDatasheetsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListDatasheetsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetDatasheet returns the row for one document, by its pdf path. A path no row has is NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.param.Datasheet getDatasheet(io.github.panyam.agni.v1.param.GetDatasheetRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetDatasheetMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do ListenableFuture-style rpc calls to service DatasheetListingService.
   * <pre>
   * DatasheetListingService answers which document covers a part (agni issue 2516). It reads the
   * corpus's index.yaml, one row per document, which the corpus tooling writes. A team's read pods
   * (`agnids params serve`) and the workbench (`agnids serve`) both serve it from the same corpus, so a
   * part with no published spec can still be named with its datasheet.
   * A part matches a row by one of the row's ordering codes (variants), exactly, as
   * param.ParamSet.Lookup matches an MPN. A row's covers, the designations printed on the sheet, never
   * match, since a near-miss part number is a different part.
   * </pre>
   */
  public static final class DatasheetListingServiceFutureStub
      extends io.grpc.stub.AbstractFutureStub<DatasheetListingServiceFutureStub> {
    private DatasheetListingServiceFutureStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected DatasheetListingServiceFutureStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new DatasheetListingServiceFutureStub(channel, callOptions);
    }

    /**
     * <pre>
     * ListDatasheets returns the rows that list the request's ordering code among their variants. An
     * empty variant lists every row. A corpus with no index answers no rows.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.param.ListDatasheetsResponse> listDatasheets(
        io.github.panyam.agni.v1.param.ListDatasheetsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListDatasheetsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * GetDatasheet returns the row for one document, by its pdf path. A path no row has is NOT_FOUND.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.param.Datasheet> getDatasheet(
        io.github.panyam.agni.v1.param.GetDatasheetRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetDatasheetMethod(), getCallOptions()), request);
    }
  }

  private static final int METHODID_LIST_DATASHEETS = 0;
  private static final int METHODID_GET_DATASHEET = 1;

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
        case METHODID_LIST_DATASHEETS:
          serviceImpl.listDatasheets((io.github.panyam.agni.v1.param.ListDatasheetsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.param.ListDatasheetsResponse>) responseObserver);
          break;
        case METHODID_GET_DATASHEET:
          serviceImpl.getDatasheet((io.github.panyam.agni.v1.param.GetDatasheetRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.param.Datasheet>) responseObserver);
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
          getListDatasheetsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.param.ListDatasheetsRequest,
              io.github.panyam.agni.v1.param.ListDatasheetsResponse>(
                service, METHODID_LIST_DATASHEETS)))
        .addMethod(
          getGetDatasheetMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.param.GetDatasheetRequest,
              io.github.panyam.agni.v1.param.Datasheet>(
                service, METHODID_GET_DATASHEET)))
        .build();
  }

  private static abstract class DatasheetListingServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoFileDescriptorSupplier, io.grpc.protobuf.ProtoServiceDescriptorSupplier {
    DatasheetListingServiceBaseDescriptorSupplier() {}

    @java.lang.Override
    public com.google.protobuf.Descriptors.FileDescriptor getFileDescriptor() {
      return io.github.panyam.agni.v1.param.ListingProto.getDescriptor();
    }

    @java.lang.Override
    public com.google.protobuf.Descriptors.ServiceDescriptor getServiceDescriptor() {
      return getFileDescriptor().findServiceByName("DatasheetListingService");
    }
  }

  private static final class DatasheetListingServiceFileDescriptorSupplier
      extends DatasheetListingServiceBaseDescriptorSupplier {
    DatasheetListingServiceFileDescriptorSupplier() {}
  }

  private static final class DatasheetListingServiceMethodDescriptorSupplier
      extends DatasheetListingServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoMethodDescriptorSupplier {
    private final java.lang.String methodName;

    DatasheetListingServiceMethodDescriptorSupplier(java.lang.String methodName) {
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
      synchronized (DatasheetListingServiceGrpc.class) {
        result = serviceDescriptor;
        if (result == null) {
          serviceDescriptor = result = io.grpc.ServiceDescriptor.newBuilder(SERVICE_NAME)
              .setSchemaDescriptor(new DatasheetListingServiceFileDescriptorSupplier())
              .addMethod(getListDatasheetsMethod())
              .addMethod(getGetDatasheetMethod())
              .build();
        }
      }
    }
    return result;
  }
}
