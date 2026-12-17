package io.github.panyam.agni.v1.webapi;

import static io.grpc.MethodDescriptor.generateFullMethodName;

/**
 * <pre>
 * MarkService keeps marks, notes anchored to one place in a design and read again on every revision
 * of the design's series (agni issue 1613, docsite architecture/design-marks.md). An acknowledgement
 * is a mark anchored to a finding, with a reason. It never changes the finding's verdict.
 * Marks are records under agni serve --store. A server with no --store answers FAILED_PRECONDITION
 * for every method.
 * </pre>
 */
@io.grpc.stub.annotations.GrpcGenerated
public final class MarkServiceGrpc {

  private MarkServiceGrpc() {}

  public static final java.lang.String SERVICE_NAME = "agni.v1.webapi.MarkService";

  // Static method descriptors that strictly reflect the proto.
  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListMarksRequest,
      io.github.panyam.agni.v1.webapi.ListMarksResponse> getListMarksMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListMarks",
      requestType = io.github.panyam.agni.v1.webapi.ListMarksRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListMarksResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListMarksRequest,
      io.github.panyam.agni.v1.webapi.ListMarksResponse> getListMarksMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListMarksRequest, io.github.panyam.agni.v1.webapi.ListMarksResponse> getListMarksMethod;
    if ((getListMarksMethod = MarkServiceGrpc.getListMarksMethod) == null) {
      synchronized (MarkServiceGrpc.class) {
        if ((getListMarksMethod = MarkServiceGrpc.getListMarksMethod) == null) {
          MarkServiceGrpc.getListMarksMethod = getListMarksMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListMarksRequest, io.github.panyam.agni.v1.webapi.ListMarksResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListMarks"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListMarksRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListMarksResponse.getDefaultInstance()))
              .setSchemaDescriptor(new MarkServiceMethodDescriptorSupplier("ListMarks"))
              .build();
        }
      }
    }
    return getListMarksMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetMarkRequest,
      io.github.panyam.agni.v1.webapi.Mark> getGetMarkMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetMark",
      requestType = io.github.panyam.agni.v1.webapi.GetMarkRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Mark.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetMarkRequest,
      io.github.panyam.agni.v1.webapi.Mark> getGetMarkMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetMarkRequest, io.github.panyam.agni.v1.webapi.Mark> getGetMarkMethod;
    if ((getGetMarkMethod = MarkServiceGrpc.getGetMarkMethod) == null) {
      synchronized (MarkServiceGrpc.class) {
        if ((getGetMarkMethod = MarkServiceGrpc.getGetMarkMethod) == null) {
          MarkServiceGrpc.getGetMarkMethod = getGetMarkMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetMarkRequest, io.github.panyam.agni.v1.webapi.Mark>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetMark"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetMarkRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Mark.getDefaultInstance()))
              .setSchemaDescriptor(new MarkServiceMethodDescriptorSupplier("GetMark"))
              .build();
        }
      }
    }
    return getGetMarkMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateMarkRequest,
      io.github.panyam.agni.v1.webapi.Mark> getCreateMarkMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "CreateMark",
      requestType = io.github.panyam.agni.v1.webapi.CreateMarkRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Mark.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateMarkRequest,
      io.github.panyam.agni.v1.webapi.Mark> getCreateMarkMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateMarkRequest, io.github.panyam.agni.v1.webapi.Mark> getCreateMarkMethod;
    if ((getCreateMarkMethod = MarkServiceGrpc.getCreateMarkMethod) == null) {
      synchronized (MarkServiceGrpc.class) {
        if ((getCreateMarkMethod = MarkServiceGrpc.getCreateMarkMethod) == null) {
          MarkServiceGrpc.getCreateMarkMethod = getCreateMarkMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.CreateMarkRequest, io.github.panyam.agni.v1.webapi.Mark>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "CreateMark"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.CreateMarkRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Mark.getDefaultInstance()))
              .setSchemaDescriptor(new MarkServiceMethodDescriptorSupplier("CreateMark"))
              .build();
        }
      }
    }
    return getCreateMarkMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchCreateMarksRequest,
      io.github.panyam.agni.v1.webapi.BatchCreateMarksResponse> getBatchCreateMarksMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "BatchCreateMarks",
      requestType = io.github.panyam.agni.v1.webapi.BatchCreateMarksRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.BatchCreateMarksResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchCreateMarksRequest,
      io.github.panyam.agni.v1.webapi.BatchCreateMarksResponse> getBatchCreateMarksMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchCreateMarksRequest, io.github.panyam.agni.v1.webapi.BatchCreateMarksResponse> getBatchCreateMarksMethod;
    if ((getBatchCreateMarksMethod = MarkServiceGrpc.getBatchCreateMarksMethod) == null) {
      synchronized (MarkServiceGrpc.class) {
        if ((getBatchCreateMarksMethod = MarkServiceGrpc.getBatchCreateMarksMethod) == null) {
          MarkServiceGrpc.getBatchCreateMarksMethod = getBatchCreateMarksMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.BatchCreateMarksRequest, io.github.panyam.agni.v1.webapi.BatchCreateMarksResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "BatchCreateMarks"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchCreateMarksRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchCreateMarksResponse.getDefaultInstance()))
              .setSchemaDescriptor(new MarkServiceMethodDescriptorSupplier("BatchCreateMarks"))
              .build();
        }
      }
    }
    return getBatchCreateMarksMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.RenameMarkListRequest,
      io.github.panyam.agni.v1.webapi.RenameMarkListResponse> getRenameMarkListMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "RenameMarkList",
      requestType = io.github.panyam.agni.v1.webapi.RenameMarkListRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.RenameMarkListResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.RenameMarkListRequest,
      io.github.panyam.agni.v1.webapi.RenameMarkListResponse> getRenameMarkListMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.RenameMarkListRequest, io.github.panyam.agni.v1.webapi.RenameMarkListResponse> getRenameMarkListMethod;
    if ((getRenameMarkListMethod = MarkServiceGrpc.getRenameMarkListMethod) == null) {
      synchronized (MarkServiceGrpc.class) {
        if ((getRenameMarkListMethod = MarkServiceGrpc.getRenameMarkListMethod) == null) {
          MarkServiceGrpc.getRenameMarkListMethod = getRenameMarkListMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.RenameMarkListRequest, io.github.panyam.agni.v1.webapi.RenameMarkListResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "RenameMarkList"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.RenameMarkListRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.RenameMarkListResponse.getDefaultInstance()))
              .setSchemaDescriptor(new MarkServiceMethodDescriptorSupplier("RenameMarkList"))
              .build();
        }
      }
    }
    return getRenameMarkListMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteMarkListRequest,
      io.github.panyam.agni.v1.webapi.DeleteMarkListResponse> getDeleteMarkListMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "DeleteMarkList",
      requestType = io.github.panyam.agni.v1.webapi.DeleteMarkListRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.DeleteMarkListResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteMarkListRequest,
      io.github.panyam.agni.v1.webapi.DeleteMarkListResponse> getDeleteMarkListMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteMarkListRequest, io.github.panyam.agni.v1.webapi.DeleteMarkListResponse> getDeleteMarkListMethod;
    if ((getDeleteMarkListMethod = MarkServiceGrpc.getDeleteMarkListMethod) == null) {
      synchronized (MarkServiceGrpc.class) {
        if ((getDeleteMarkListMethod = MarkServiceGrpc.getDeleteMarkListMethod) == null) {
          MarkServiceGrpc.getDeleteMarkListMethod = getDeleteMarkListMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.DeleteMarkListRequest, io.github.panyam.agni.v1.webapi.DeleteMarkListResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "DeleteMarkList"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.DeleteMarkListRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.DeleteMarkListResponse.getDefaultInstance()))
              .setSchemaDescriptor(new MarkServiceMethodDescriptorSupplier("DeleteMarkList"))
              .build();
        }
      }
    }
    return getDeleteMarkListMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateMarkRequest,
      io.github.panyam.agni.v1.webapi.Mark> getUpdateMarkMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "UpdateMark",
      requestType = io.github.panyam.agni.v1.webapi.UpdateMarkRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Mark.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateMarkRequest,
      io.github.panyam.agni.v1.webapi.Mark> getUpdateMarkMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateMarkRequest, io.github.panyam.agni.v1.webapi.Mark> getUpdateMarkMethod;
    if ((getUpdateMarkMethod = MarkServiceGrpc.getUpdateMarkMethod) == null) {
      synchronized (MarkServiceGrpc.class) {
        if ((getUpdateMarkMethod = MarkServiceGrpc.getUpdateMarkMethod) == null) {
          MarkServiceGrpc.getUpdateMarkMethod = getUpdateMarkMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.UpdateMarkRequest, io.github.panyam.agni.v1.webapi.Mark>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "UpdateMark"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.UpdateMarkRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Mark.getDefaultInstance()))
              .setSchemaDescriptor(new MarkServiceMethodDescriptorSupplier("UpdateMark"))
              .build();
        }
      }
    }
    return getUpdateMarkMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteMarkRequest,
      com.google.protobuf.Empty> getDeleteMarkMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "DeleteMark",
      requestType = io.github.panyam.agni.v1.webapi.DeleteMarkRequest.class,
      responseType = com.google.protobuf.Empty.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteMarkRequest,
      com.google.protobuf.Empty> getDeleteMarkMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteMarkRequest, com.google.protobuf.Empty> getDeleteMarkMethod;
    if ((getDeleteMarkMethod = MarkServiceGrpc.getDeleteMarkMethod) == null) {
      synchronized (MarkServiceGrpc.class) {
        if ((getDeleteMarkMethod = MarkServiceGrpc.getDeleteMarkMethod) == null) {
          MarkServiceGrpc.getDeleteMarkMethod = getDeleteMarkMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.DeleteMarkRequest, com.google.protobuf.Empty>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "DeleteMark"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.DeleteMarkRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  com.google.protobuf.Empty.getDefaultInstance()))
              .setSchemaDescriptor(new MarkServiceMethodDescriptorSupplier("DeleteMark"))
              .build();
        }
      }
    }
    return getDeleteMarkMethod;
  }

  /**
   * Creates a new async stub that supports all call types for the service
   */
  public static MarkServiceStub newStub(io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<MarkServiceStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<MarkServiceStub>() {
        @java.lang.Override
        public MarkServiceStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new MarkServiceStub(channel, callOptions);
        }
      };
    return MarkServiceStub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports all types of calls on the service
   */
  public static MarkServiceBlockingV2Stub newBlockingV2Stub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<MarkServiceBlockingV2Stub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<MarkServiceBlockingV2Stub>() {
        @java.lang.Override
        public MarkServiceBlockingV2Stub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new MarkServiceBlockingV2Stub(channel, callOptions);
        }
      };
    return MarkServiceBlockingV2Stub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports unary and streaming output calls on the service
   */
  public static MarkServiceBlockingStub newBlockingStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<MarkServiceBlockingStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<MarkServiceBlockingStub>() {
        @java.lang.Override
        public MarkServiceBlockingStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new MarkServiceBlockingStub(channel, callOptions);
        }
      };
    return MarkServiceBlockingStub.newStub(factory, channel);
  }

  /**
   * Creates a new ListenableFuture-style stub that supports unary calls on the service
   */
  public static MarkServiceFutureStub newFutureStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<MarkServiceFutureStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<MarkServiceFutureStub>() {
        @java.lang.Override
        public MarkServiceFutureStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new MarkServiceFutureStub(channel, callOptions);
        }
      };
    return MarkServiceFutureStub.newStub(factory, channel);
  }

  /**
   * <pre>
   * MarkService keeps marks, notes anchored to one place in a design and read again on every revision
   * of the design's series (agni issue 1613, docsite architecture/design-marks.md). An acknowledgement
   * is a mark anchored to a finding, with a reason. It never changes the finding's verdict.
   * Marks are records under agni serve --store. A server with no --store answers FAILED_PRECONDITION
   * for every method.
   * </pre>
   */
  public interface AsyncService {

    /**
     * <pre>
     * ListMarks returns the marks on the series of the snapshot's design that the caller can see, each
     * read against that design. A mark made on another revision of the series is listed too, with what
     * became of its anchor in `reading`.
     * </pre>
     */
    default void listMarks(io.github.panyam.agni.v1.webapi.ListMarksRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListMarksResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListMarksMethod(), responseObserver);
    }

    /**
     * <pre>
     * GetMark returns one mark by name, not read against any design. An unknown name is NOT_FOUND.
     * </pre>
     */
    default void getMark(io.github.panyam.agni.v1.webapi.GetMarkRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Mark> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetMarkMethod(), responseObserver);
    }

    /**
     * <pre>
     * CreateMark keeps a new mark on the snapshot's design. The server assigns its name, author and
     * times, and records the anchor's fields from that design. An anchor the design does not hold is
     * NOT_FOUND, since a mark on nothing could never read as anything but missing. A create past 2,000
     * marks in one list, or past 10,000 on one series, is RESOURCE_EXHAUSTED, so a bad import can't
     * fill the store. A mark is made open unless it asks to be resolved.
     * </pre>
     */
    default void createMark(io.github.panyam.agni.v1.webapi.CreateMarkRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Mark> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getCreateMarkMethod(), responseObserver);
    }

    /**
     * <pre>
     * BatchCreateMarks makes many marks on one snapshot's design, as a CSV import does (agni issue
     * 2720). It reads the design and lists the series once for the whole batch, so the caps cost one
     * read and not one per mark. A mark whose anchor the design does not hold is left out, and its
     * index is listed in not_found. Any other refusal refuses the whole batch, and a batch that would
     * pass either cap is RESOURCE_EXHAUSTED with nothing made. A batch holds at most 1,000 marks.
     * </pre>
     */
    default void batchCreateMarks(io.github.panyam.agni.v1.webapi.BatchCreateMarksRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchCreateMarksResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getBatchCreateMarksMethod(), responseObserver);
    }

    /**
     * <pre>
     * RenameMarkList moves every mark in one list of the snapshot's series into another list, which
     * may already hold marks. A move that would put the target past its cap is RESOURCE_EXHAUSTED with
     * nothing moved. Renaming the default list, or into it, is allowed (agni issue 2720).
     * </pre>
     */
    default void renameMarkList(io.github.panyam.agni.v1.webapi.RenameMarkListRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RenameMarkListResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getRenameMarkListMethod(), responseObserver);
    }

    /**
     * <pre>
     * DeleteMarkList deletes every mark in one list of the snapshot's series. The list then stops
     * existing, since a list exists while a mark is in it (agni issue 2720).
     * </pre>
     */
    default void deleteMarkList(io.github.panyam.agni.v1.webapi.DeleteMarkListRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.DeleteMarkListResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getDeleteMarkListMethod(), responseObserver);
    }

    /**
     * <pre>
     * UpdateMark changes the note, the status or the acknowledgement's reason, named in update_mask.
     * Any other path is INVALID_ARGUMENT. Two updates that race leave one, and the other is ABORTED.
     * </pre>
     */
    default void updateMark(io.github.panyam.agni.v1.webapi.UpdateMarkRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Mark> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getUpdateMarkMethod(), responseObserver);
    }

    /**
     * <pre>
     * DeleteMark removes a mark. A mark that is already gone is NOT_FOUND.
     * </pre>
     */
    default void deleteMark(io.github.panyam.agni.v1.webapi.DeleteMarkRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getDeleteMarkMethod(), responseObserver);
    }
  }

  /**
   * Base class for the server implementation of the service MarkService.
   * <pre>
   * MarkService keeps marks, notes anchored to one place in a design and read again on every revision
   * of the design's series (agni issue 1613, docsite architecture/design-marks.md). An acknowledgement
   * is a mark anchored to a finding, with a reason. It never changes the finding's verdict.
   * Marks are records under agni serve --store. A server with no --store answers FAILED_PRECONDITION
   * for every method.
   * </pre>
   */
  public static abstract class MarkServiceImplBase
      implements io.grpc.BindableService, AsyncService {

    @java.lang.Override public final io.grpc.ServerServiceDefinition bindService() {
      return MarkServiceGrpc.bindService(this);
    }
  }

  /**
   * A stub to allow clients to do asynchronous rpc calls to service MarkService.
   * <pre>
   * MarkService keeps marks, notes anchored to one place in a design and read again on every revision
   * of the design's series (agni issue 1613, docsite architecture/design-marks.md). An acknowledgement
   * is a mark anchored to a finding, with a reason. It never changes the finding's verdict.
   * Marks are records under agni serve --store. A server with no --store answers FAILED_PRECONDITION
   * for every method.
   * </pre>
   */
  public static final class MarkServiceStub
      extends io.grpc.stub.AbstractAsyncStub<MarkServiceStub> {
    private MarkServiceStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected MarkServiceStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new MarkServiceStub(channel, callOptions);
    }

    /**
     * <pre>
     * ListMarks returns the marks on the series of the snapshot's design that the caller can see, each
     * read against that design. A mark made on another revision of the series is listed too, with what
     * became of its anchor in `reading`.
     * </pre>
     */
    public void listMarks(io.github.panyam.agni.v1.webapi.ListMarksRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListMarksResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListMarksMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * GetMark returns one mark by name, not read against any design. An unknown name is NOT_FOUND.
     * </pre>
     */
    public void getMark(io.github.panyam.agni.v1.webapi.GetMarkRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Mark> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetMarkMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * CreateMark keeps a new mark on the snapshot's design. The server assigns its name, author and
     * times, and records the anchor's fields from that design. An anchor the design does not hold is
     * NOT_FOUND, since a mark on nothing could never read as anything but missing. A create past 2,000
     * marks in one list, or past 10,000 on one series, is RESOURCE_EXHAUSTED, so a bad import can't
     * fill the store. A mark is made open unless it asks to be resolved.
     * </pre>
     */
    public void createMark(io.github.panyam.agni.v1.webapi.CreateMarkRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Mark> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getCreateMarkMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * BatchCreateMarks makes many marks on one snapshot's design, as a CSV import does (agni issue
     * 2720). It reads the design and lists the series once for the whole batch, so the caps cost one
     * read and not one per mark. A mark whose anchor the design does not hold is left out, and its
     * index is listed in not_found. Any other refusal refuses the whole batch, and a batch that would
     * pass either cap is RESOURCE_EXHAUSTED with nothing made. A batch holds at most 1,000 marks.
     * </pre>
     */
    public void batchCreateMarks(io.github.panyam.agni.v1.webapi.BatchCreateMarksRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchCreateMarksResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getBatchCreateMarksMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * RenameMarkList moves every mark in one list of the snapshot's series into another list, which
     * may already hold marks. A move that would put the target past its cap is RESOURCE_EXHAUSTED with
     * nothing moved. Renaming the default list, or into it, is allowed (agni issue 2720).
     * </pre>
     */
    public void renameMarkList(io.github.panyam.agni.v1.webapi.RenameMarkListRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RenameMarkListResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getRenameMarkListMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * DeleteMarkList deletes every mark in one list of the snapshot's series. The list then stops
     * existing, since a list exists while a mark is in it (agni issue 2720).
     * </pre>
     */
    public void deleteMarkList(io.github.panyam.agni.v1.webapi.DeleteMarkListRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.DeleteMarkListResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getDeleteMarkListMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * UpdateMark changes the note, the status or the acknowledgement's reason, named in update_mask.
     * Any other path is INVALID_ARGUMENT. Two updates that race leave one, and the other is ABORTED.
     * </pre>
     */
    public void updateMark(io.github.panyam.agni.v1.webapi.UpdateMarkRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Mark> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getUpdateMarkMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * DeleteMark removes a mark. A mark that is already gone is NOT_FOUND.
     * </pre>
     */
    public void deleteMark(io.github.panyam.agni.v1.webapi.DeleteMarkRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getDeleteMarkMethod(), getCallOptions()), request, responseObserver);
    }
  }

  /**
   * A stub to allow clients to do synchronous rpc calls to service MarkService.
   * <pre>
   * MarkService keeps marks, notes anchored to one place in a design and read again on every revision
   * of the design's series (agni issue 1613, docsite architecture/design-marks.md). An acknowledgement
   * is a mark anchored to a finding, with a reason. It never changes the finding's verdict.
   * Marks are records under agni serve --store. A server with no --store answers FAILED_PRECONDITION
   * for every method.
   * </pre>
   */
  public static final class MarkServiceBlockingV2Stub
      extends io.grpc.stub.AbstractBlockingStub<MarkServiceBlockingV2Stub> {
    private MarkServiceBlockingV2Stub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected MarkServiceBlockingV2Stub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new MarkServiceBlockingV2Stub(channel, callOptions);
    }

    /**
     * <pre>
     * ListMarks returns the marks on the series of the snapshot's design that the caller can see, each
     * read against that design. A mark made on another revision of the series is listed too, with what
     * became of its anchor in `reading`.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListMarksResponse listMarks(io.github.panyam.agni.v1.webapi.ListMarksRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListMarksMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetMark returns one mark by name, not read against any design. An unknown name is NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Mark getMark(io.github.panyam.agni.v1.webapi.GetMarkRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetMarkMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * CreateMark keeps a new mark on the snapshot's design. The server assigns its name, author and
     * times, and records the anchor's fields from that design. An anchor the design does not hold is
     * NOT_FOUND, since a mark on nothing could never read as anything but missing. A create past 2,000
     * marks in one list, or past 10,000 on one series, is RESOURCE_EXHAUSTED, so a bad import can't
     * fill the store. A mark is made open unless it asks to be resolved.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Mark createMark(io.github.panyam.agni.v1.webapi.CreateMarkRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getCreateMarkMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchCreateMarks makes many marks on one snapshot's design, as a CSV import does (agni issue
     * 2720). It reads the design and lists the series once for the whole batch, so the caps cost one
     * read and not one per mark. A mark whose anchor the design does not hold is left out, and its
     * index is listed in not_found. Any other refusal refuses the whole batch, and a batch that would
     * pass either cap is RESOURCE_EXHAUSTED with nothing made. A batch holds at most 1,000 marks.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchCreateMarksResponse batchCreateMarks(io.github.panyam.agni.v1.webapi.BatchCreateMarksRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getBatchCreateMarksMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * RenameMarkList moves every mark in one list of the snapshot's series into another list, which
     * may already hold marks. A move that would put the target past its cap is RESOURCE_EXHAUSTED with
     * nothing moved. Renaming the default list, or into it, is allowed (agni issue 2720).
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RenameMarkListResponse renameMarkList(io.github.panyam.agni.v1.webapi.RenameMarkListRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getRenameMarkListMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteMarkList deletes every mark in one list of the snapshot's series. The list then stops
     * existing, since a list exists while a mark is in it (agni issue 2720).
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.DeleteMarkListResponse deleteMarkList(io.github.panyam.agni.v1.webapi.DeleteMarkListRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getDeleteMarkListMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateMark changes the note, the status or the acknowledgement's reason, named in update_mask.
     * Any other path is INVALID_ARGUMENT. Two updates that race leave one, and the other is ABORTED.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Mark updateMark(io.github.panyam.agni.v1.webapi.UpdateMarkRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getUpdateMarkMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteMark removes a mark. A mark that is already gone is NOT_FOUND.
     * </pre>
     */
    public com.google.protobuf.Empty deleteMark(io.github.panyam.agni.v1.webapi.DeleteMarkRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getDeleteMarkMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do limited synchronous rpc calls to service MarkService.
   * <pre>
   * MarkService keeps marks, notes anchored to one place in a design and read again on every revision
   * of the design's series (agni issue 1613, docsite architecture/design-marks.md). An acknowledgement
   * is a mark anchored to a finding, with a reason. It never changes the finding's verdict.
   * Marks are records under agni serve --store. A server with no --store answers FAILED_PRECONDITION
   * for every method.
   * </pre>
   */
  public static final class MarkServiceBlockingStub
      extends io.grpc.stub.AbstractBlockingStub<MarkServiceBlockingStub> {
    private MarkServiceBlockingStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected MarkServiceBlockingStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new MarkServiceBlockingStub(channel, callOptions);
    }

    /**
     * <pre>
     * ListMarks returns the marks on the series of the snapshot's design that the caller can see, each
     * read against that design. A mark made on another revision of the series is listed too, with what
     * became of its anchor in `reading`.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListMarksResponse listMarks(io.github.panyam.agni.v1.webapi.ListMarksRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListMarksMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetMark returns one mark by name, not read against any design. An unknown name is NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Mark getMark(io.github.panyam.agni.v1.webapi.GetMarkRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetMarkMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * CreateMark keeps a new mark on the snapshot's design. The server assigns its name, author and
     * times, and records the anchor's fields from that design. An anchor the design does not hold is
     * NOT_FOUND, since a mark on nothing could never read as anything but missing. A create past 2,000
     * marks in one list, or past 10,000 on one series, is RESOURCE_EXHAUSTED, so a bad import can't
     * fill the store. A mark is made open unless it asks to be resolved.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Mark createMark(io.github.panyam.agni.v1.webapi.CreateMarkRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getCreateMarkMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchCreateMarks makes many marks on one snapshot's design, as a CSV import does (agni issue
     * 2720). It reads the design and lists the series once for the whole batch, so the caps cost one
     * read and not one per mark. A mark whose anchor the design does not hold is left out, and its
     * index is listed in not_found. Any other refusal refuses the whole batch, and a batch that would
     * pass either cap is RESOURCE_EXHAUSTED with nothing made. A batch holds at most 1,000 marks.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchCreateMarksResponse batchCreateMarks(io.github.panyam.agni.v1.webapi.BatchCreateMarksRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getBatchCreateMarksMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * RenameMarkList moves every mark in one list of the snapshot's series into another list, which
     * may already hold marks. A move that would put the target past its cap is RESOURCE_EXHAUSTED with
     * nothing moved. Renaming the default list, or into it, is allowed (agni issue 2720).
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RenameMarkListResponse renameMarkList(io.github.panyam.agni.v1.webapi.RenameMarkListRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getRenameMarkListMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteMarkList deletes every mark in one list of the snapshot's series. The list then stops
     * existing, since a list exists while a mark is in it (agni issue 2720).
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.DeleteMarkListResponse deleteMarkList(io.github.panyam.agni.v1.webapi.DeleteMarkListRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getDeleteMarkListMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateMark changes the note, the status or the acknowledgement's reason, named in update_mask.
     * Any other path is INVALID_ARGUMENT. Two updates that race leave one, and the other is ABORTED.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Mark updateMark(io.github.panyam.agni.v1.webapi.UpdateMarkRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getUpdateMarkMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteMark removes a mark. A mark that is already gone is NOT_FOUND.
     * </pre>
     */
    public com.google.protobuf.Empty deleteMark(io.github.panyam.agni.v1.webapi.DeleteMarkRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getDeleteMarkMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do ListenableFuture-style rpc calls to service MarkService.
   * <pre>
   * MarkService keeps marks, notes anchored to one place in a design and read again on every revision
   * of the design's series (agni issue 1613, docsite architecture/design-marks.md). An acknowledgement
   * is a mark anchored to a finding, with a reason. It never changes the finding's verdict.
   * Marks are records under agni serve --store. A server with no --store answers FAILED_PRECONDITION
   * for every method.
   * </pre>
   */
  public static final class MarkServiceFutureStub
      extends io.grpc.stub.AbstractFutureStub<MarkServiceFutureStub> {
    private MarkServiceFutureStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected MarkServiceFutureStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new MarkServiceFutureStub(channel, callOptions);
    }

    /**
     * <pre>
     * ListMarks returns the marks on the series of the snapshot's design that the caller can see, each
     * read against that design. A mark made on another revision of the series is listed too, with what
     * became of its anchor in `reading`.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListMarksResponse> listMarks(
        io.github.panyam.agni.v1.webapi.ListMarksRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListMarksMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * GetMark returns one mark by name, not read against any design. An unknown name is NOT_FOUND.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Mark> getMark(
        io.github.panyam.agni.v1.webapi.GetMarkRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetMarkMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * CreateMark keeps a new mark on the snapshot's design. The server assigns its name, author and
     * times, and records the anchor's fields from that design. An anchor the design does not hold is
     * NOT_FOUND, since a mark on nothing could never read as anything but missing. A create past 2,000
     * marks in one list, or past 10,000 on one series, is RESOURCE_EXHAUSTED, so a bad import can't
     * fill the store. A mark is made open unless it asks to be resolved.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Mark> createMark(
        io.github.panyam.agni.v1.webapi.CreateMarkRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getCreateMarkMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * BatchCreateMarks makes many marks on one snapshot's design, as a CSV import does (agni issue
     * 2720). It reads the design and lists the series once for the whole batch, so the caps cost one
     * read and not one per mark. A mark whose anchor the design does not hold is left out, and its
     * index is listed in not_found. Any other refusal refuses the whole batch, and a batch that would
     * pass either cap is RESOURCE_EXHAUSTED with nothing made. A batch holds at most 1,000 marks.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.BatchCreateMarksResponse> batchCreateMarks(
        io.github.panyam.agni.v1.webapi.BatchCreateMarksRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getBatchCreateMarksMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * RenameMarkList moves every mark in one list of the snapshot's series into another list, which
     * may already hold marks. A move that would put the target past its cap is RESOURCE_EXHAUSTED with
     * nothing moved. Renaming the default list, or into it, is allowed (agni issue 2720).
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.RenameMarkListResponse> renameMarkList(
        io.github.panyam.agni.v1.webapi.RenameMarkListRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getRenameMarkListMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * DeleteMarkList deletes every mark in one list of the snapshot's series. The list then stops
     * existing, since a list exists while a mark is in it (agni issue 2720).
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.DeleteMarkListResponse> deleteMarkList(
        io.github.panyam.agni.v1.webapi.DeleteMarkListRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getDeleteMarkListMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * UpdateMark changes the note, the status or the acknowledgement's reason, named in update_mask.
     * Any other path is INVALID_ARGUMENT. Two updates that race leave one, and the other is ABORTED.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Mark> updateMark(
        io.github.panyam.agni.v1.webapi.UpdateMarkRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getUpdateMarkMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * DeleteMark removes a mark. A mark that is already gone is NOT_FOUND.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<com.google.protobuf.Empty> deleteMark(
        io.github.panyam.agni.v1.webapi.DeleteMarkRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getDeleteMarkMethod(), getCallOptions()), request);
    }
  }

  private static final int METHODID_LIST_MARKS = 0;
  private static final int METHODID_GET_MARK = 1;
  private static final int METHODID_CREATE_MARK = 2;
  private static final int METHODID_BATCH_CREATE_MARKS = 3;
  private static final int METHODID_RENAME_MARK_LIST = 4;
  private static final int METHODID_DELETE_MARK_LIST = 5;
  private static final int METHODID_UPDATE_MARK = 6;
  private static final int METHODID_DELETE_MARK = 7;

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
        case METHODID_LIST_MARKS:
          serviceImpl.listMarks((io.github.panyam.agni.v1.webapi.ListMarksRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListMarksResponse>) responseObserver);
          break;
        case METHODID_GET_MARK:
          serviceImpl.getMark((io.github.panyam.agni.v1.webapi.GetMarkRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Mark>) responseObserver);
          break;
        case METHODID_CREATE_MARK:
          serviceImpl.createMark((io.github.panyam.agni.v1.webapi.CreateMarkRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Mark>) responseObserver);
          break;
        case METHODID_BATCH_CREATE_MARKS:
          serviceImpl.batchCreateMarks((io.github.panyam.agni.v1.webapi.BatchCreateMarksRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchCreateMarksResponse>) responseObserver);
          break;
        case METHODID_RENAME_MARK_LIST:
          serviceImpl.renameMarkList((io.github.panyam.agni.v1.webapi.RenameMarkListRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RenameMarkListResponse>) responseObserver);
          break;
        case METHODID_DELETE_MARK_LIST:
          serviceImpl.deleteMarkList((io.github.panyam.agni.v1.webapi.DeleteMarkListRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.DeleteMarkListResponse>) responseObserver);
          break;
        case METHODID_UPDATE_MARK:
          serviceImpl.updateMark((io.github.panyam.agni.v1.webapi.UpdateMarkRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Mark>) responseObserver);
          break;
        case METHODID_DELETE_MARK:
          serviceImpl.deleteMark((io.github.panyam.agni.v1.webapi.DeleteMarkRequest) request,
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
          getListMarksMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListMarksRequest,
              io.github.panyam.agni.v1.webapi.ListMarksResponse>(
                service, METHODID_LIST_MARKS)))
        .addMethod(
          getGetMarkMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetMarkRequest,
              io.github.panyam.agni.v1.webapi.Mark>(
                service, METHODID_GET_MARK)))
        .addMethod(
          getCreateMarkMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.CreateMarkRequest,
              io.github.panyam.agni.v1.webapi.Mark>(
                service, METHODID_CREATE_MARK)))
        .addMethod(
          getBatchCreateMarksMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.BatchCreateMarksRequest,
              io.github.panyam.agni.v1.webapi.BatchCreateMarksResponse>(
                service, METHODID_BATCH_CREATE_MARKS)))
        .addMethod(
          getRenameMarkListMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.RenameMarkListRequest,
              io.github.panyam.agni.v1.webapi.RenameMarkListResponse>(
                service, METHODID_RENAME_MARK_LIST)))
        .addMethod(
          getDeleteMarkListMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.DeleteMarkListRequest,
              io.github.panyam.agni.v1.webapi.DeleteMarkListResponse>(
                service, METHODID_DELETE_MARK_LIST)))
        .addMethod(
          getUpdateMarkMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.UpdateMarkRequest,
              io.github.panyam.agni.v1.webapi.Mark>(
                service, METHODID_UPDATE_MARK)))
        .addMethod(
          getDeleteMarkMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.DeleteMarkRequest,
              com.google.protobuf.Empty>(
                service, METHODID_DELETE_MARK)))
        .build();
  }

  private static abstract class MarkServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoFileDescriptorSupplier, io.grpc.protobuf.ProtoServiceDescriptorSupplier {
    MarkServiceBaseDescriptorSupplier() {}

    @java.lang.Override
    public com.google.protobuf.Descriptors.FileDescriptor getFileDescriptor() {
      return io.github.panyam.agni.v1.webapi.MarksProto.getDescriptor();
    }

    @java.lang.Override
    public com.google.protobuf.Descriptors.ServiceDescriptor getServiceDescriptor() {
      return getFileDescriptor().findServiceByName("MarkService");
    }
  }

  private static final class MarkServiceFileDescriptorSupplier
      extends MarkServiceBaseDescriptorSupplier {
    MarkServiceFileDescriptorSupplier() {}
  }

  private static final class MarkServiceMethodDescriptorSupplier
      extends MarkServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoMethodDescriptorSupplier {
    private final java.lang.String methodName;

    MarkServiceMethodDescriptorSupplier(java.lang.String methodName) {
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
      synchronized (MarkServiceGrpc.class) {
        result = serviceDescriptor;
        if (result == null) {
          serviceDescriptor = result = io.grpc.ServiceDescriptor.newBuilder(SERVICE_NAME)
              .setSchemaDescriptor(new MarkServiceFileDescriptorSupplier())
              .addMethod(getListMarksMethod())
              .addMethod(getGetMarkMethod())
              .addMethod(getCreateMarkMethod())
              .addMethod(getBatchCreateMarksMethod())
              .addMethod(getRenameMarkListMethod())
              .addMethod(getDeleteMarkListMethod())
              .addMethod(getUpdateMarkMethod())
              .addMethod(getDeleteMarkMethod())
              .build();
        }
      }
    }
    return result;
  }
}
