package io.github.panyam.agni.v1.webapi;

import static io.grpc.MethodDescriptor.generateFullMethodName;

/**
 * <pre>
 * LexiconService keeps stored lexicons and answers questions about the lexicon a snapshot was read
 * with.
 * </pre>
 */
@io.grpc.stub.annotations.GrpcGenerated
public final class LexiconServiceGrpc {

  private LexiconServiceGrpc() {}

  public static final java.lang.String SERVICE_NAME = "agni.v1.webapi.LexiconService";

  // Static method descriptors that strictly reflect the proto.
  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateLexiconRequest,
      io.github.panyam.agni.v1.webapi.Lexicon> getCreateLexiconMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "CreateLexicon",
      requestType = io.github.panyam.agni.v1.webapi.CreateLexiconRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Lexicon.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateLexiconRequest,
      io.github.panyam.agni.v1.webapi.Lexicon> getCreateLexiconMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateLexiconRequest, io.github.panyam.agni.v1.webapi.Lexicon> getCreateLexiconMethod;
    if ((getCreateLexiconMethod = LexiconServiceGrpc.getCreateLexiconMethod) == null) {
      synchronized (LexiconServiceGrpc.class) {
        if ((getCreateLexiconMethod = LexiconServiceGrpc.getCreateLexiconMethod) == null) {
          LexiconServiceGrpc.getCreateLexiconMethod = getCreateLexiconMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.CreateLexiconRequest, io.github.panyam.agni.v1.webapi.Lexicon>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "CreateLexicon"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.CreateLexiconRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Lexicon.getDefaultInstance()))
              .setSchemaDescriptor(new LexiconServiceMethodDescriptorSupplier("CreateLexicon"))
              .build();
        }
      }
    }
    return getCreateLexiconMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetLexiconRequest,
      io.github.panyam.agni.v1.webapi.Lexicon> getGetLexiconMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetLexicon",
      requestType = io.github.panyam.agni.v1.webapi.GetLexiconRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Lexicon.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetLexiconRequest,
      io.github.panyam.agni.v1.webapi.Lexicon> getGetLexiconMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetLexiconRequest, io.github.panyam.agni.v1.webapi.Lexicon> getGetLexiconMethod;
    if ((getGetLexiconMethod = LexiconServiceGrpc.getGetLexiconMethod) == null) {
      synchronized (LexiconServiceGrpc.class) {
        if ((getGetLexiconMethod = LexiconServiceGrpc.getGetLexiconMethod) == null) {
          LexiconServiceGrpc.getGetLexiconMethod = getGetLexiconMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetLexiconRequest, io.github.panyam.agni.v1.webapi.Lexicon>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetLexicon"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetLexiconRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Lexicon.getDefaultInstance()))
              .setSchemaDescriptor(new LexiconServiceMethodDescriptorSupplier("GetLexicon"))
              .build();
        }
      }
    }
    return getGetLexiconMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListLexiconsRequest,
      io.github.panyam.agni.v1.webapi.ListLexiconsResponse> getListLexiconsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListLexicons",
      requestType = io.github.panyam.agni.v1.webapi.ListLexiconsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListLexiconsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListLexiconsRequest,
      io.github.panyam.agni.v1.webapi.ListLexiconsResponse> getListLexiconsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListLexiconsRequest, io.github.panyam.agni.v1.webapi.ListLexiconsResponse> getListLexiconsMethod;
    if ((getListLexiconsMethod = LexiconServiceGrpc.getListLexiconsMethod) == null) {
      synchronized (LexiconServiceGrpc.class) {
        if ((getListLexiconsMethod = LexiconServiceGrpc.getListLexiconsMethod) == null) {
          LexiconServiceGrpc.getListLexiconsMethod = getListLexiconsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListLexiconsRequest, io.github.panyam.agni.v1.webapi.ListLexiconsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListLexicons"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListLexiconsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListLexiconsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new LexiconServiceMethodDescriptorSupplier("ListLexicons"))
              .build();
        }
      }
    }
    return getListLexiconsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetLexiconsRequest,
      io.github.panyam.agni.v1.webapi.BatchGetLexiconsResponse> getBatchGetLexiconsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "BatchGetLexicons",
      requestType = io.github.panyam.agni.v1.webapi.BatchGetLexiconsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.BatchGetLexiconsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetLexiconsRequest,
      io.github.panyam.agni.v1.webapi.BatchGetLexiconsResponse> getBatchGetLexiconsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetLexiconsRequest, io.github.panyam.agni.v1.webapi.BatchGetLexiconsResponse> getBatchGetLexiconsMethod;
    if ((getBatchGetLexiconsMethod = LexiconServiceGrpc.getBatchGetLexiconsMethod) == null) {
      synchronized (LexiconServiceGrpc.class) {
        if ((getBatchGetLexiconsMethod = LexiconServiceGrpc.getBatchGetLexiconsMethod) == null) {
          LexiconServiceGrpc.getBatchGetLexiconsMethod = getBatchGetLexiconsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.BatchGetLexiconsRequest, io.github.panyam.agni.v1.webapi.BatchGetLexiconsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "BatchGetLexicons"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchGetLexiconsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchGetLexiconsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new LexiconServiceMethodDescriptorSupplier("BatchGetLexicons"))
              .build();
        }
      }
    }
    return getBatchGetLexiconsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateLexiconRequest,
      io.github.panyam.agni.v1.webapi.Lexicon> getUpdateLexiconMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "UpdateLexicon",
      requestType = io.github.panyam.agni.v1.webapi.UpdateLexiconRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Lexicon.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateLexiconRequest,
      io.github.panyam.agni.v1.webapi.Lexicon> getUpdateLexiconMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateLexiconRequest, io.github.panyam.agni.v1.webapi.Lexicon> getUpdateLexiconMethod;
    if ((getUpdateLexiconMethod = LexiconServiceGrpc.getUpdateLexiconMethod) == null) {
      synchronized (LexiconServiceGrpc.class) {
        if ((getUpdateLexiconMethod = LexiconServiceGrpc.getUpdateLexiconMethod) == null) {
          LexiconServiceGrpc.getUpdateLexiconMethod = getUpdateLexiconMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.UpdateLexiconRequest, io.github.panyam.agni.v1.webapi.Lexicon>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "UpdateLexicon"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.UpdateLexiconRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Lexicon.getDefaultInstance()))
              .setSchemaDescriptor(new LexiconServiceMethodDescriptorSupplier("UpdateLexicon"))
              .build();
        }
      }
    }
    return getUpdateLexiconMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteLexiconRequest,
      com.google.protobuf.Empty> getDeleteLexiconMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "DeleteLexicon",
      requestType = io.github.panyam.agni.v1.webapi.DeleteLexiconRequest.class,
      responseType = com.google.protobuf.Empty.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteLexiconRequest,
      com.google.protobuf.Empty> getDeleteLexiconMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteLexiconRequest, com.google.protobuf.Empty> getDeleteLexiconMethod;
    if ((getDeleteLexiconMethod = LexiconServiceGrpc.getDeleteLexiconMethod) == null) {
      synchronized (LexiconServiceGrpc.class) {
        if ((getDeleteLexiconMethod = LexiconServiceGrpc.getDeleteLexiconMethod) == null) {
          LexiconServiceGrpc.getDeleteLexiconMethod = getDeleteLexiconMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.DeleteLexiconRequest, com.google.protobuf.Empty>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "DeleteLexicon"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.DeleteLexiconRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  com.google.protobuf.Empty.getDefaultInstance()))
              .setSchemaDescriptor(new LexiconServiceMethodDescriptorSupplier("DeleteLexicon"))
              .build();
        }
      }
    }
    return getDeleteLexiconMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ResetDefaultLexiconRequest,
      io.github.panyam.agni.v1.webapi.Lexicon> getResetDefaultLexiconMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ResetDefaultLexicon",
      requestType = io.github.panyam.agni.v1.webapi.ResetDefaultLexiconRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Lexicon.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ResetDefaultLexiconRequest,
      io.github.panyam.agni.v1.webapi.Lexicon> getResetDefaultLexiconMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ResetDefaultLexiconRequest, io.github.panyam.agni.v1.webapi.Lexicon> getResetDefaultLexiconMethod;
    if ((getResetDefaultLexiconMethod = LexiconServiceGrpc.getResetDefaultLexiconMethod) == null) {
      synchronized (LexiconServiceGrpc.class) {
        if ((getResetDefaultLexiconMethod = LexiconServiceGrpc.getResetDefaultLexiconMethod) == null) {
          LexiconServiceGrpc.getResetDefaultLexiconMethod = getResetDefaultLexiconMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ResetDefaultLexiconRequest, io.github.panyam.agni.v1.webapi.Lexicon>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ResetDefaultLexicon"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ResetDefaultLexiconRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Lexicon.getDefaultInstance()))
              .setSchemaDescriptor(new LexiconServiceMethodDescriptorSupplier("ResetDefaultLexicon"))
              .build();
        }
      }
    }
    return getResetDefaultLexiconMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetLexiconAssignmentRequest,
      io.github.panyam.agni.v1.webapi.LexiconAssignment> getGetLexiconAssignmentMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetLexiconAssignment",
      requestType = io.github.panyam.agni.v1.webapi.GetLexiconAssignmentRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.LexiconAssignment.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetLexiconAssignmentRequest,
      io.github.panyam.agni.v1.webapi.LexiconAssignment> getGetLexiconAssignmentMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetLexiconAssignmentRequest, io.github.panyam.agni.v1.webapi.LexiconAssignment> getGetLexiconAssignmentMethod;
    if ((getGetLexiconAssignmentMethod = LexiconServiceGrpc.getGetLexiconAssignmentMethod) == null) {
      synchronized (LexiconServiceGrpc.class) {
        if ((getGetLexiconAssignmentMethod = LexiconServiceGrpc.getGetLexiconAssignmentMethod) == null) {
          LexiconServiceGrpc.getGetLexiconAssignmentMethod = getGetLexiconAssignmentMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetLexiconAssignmentRequest, io.github.panyam.agni.v1.webapi.LexiconAssignment>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetLexiconAssignment"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetLexiconAssignmentRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.LexiconAssignment.getDefaultInstance()))
              .setSchemaDescriptor(new LexiconServiceMethodDescriptorSupplier("GetLexiconAssignment"))
              .build();
        }
      }
    }
    return getGetLexiconAssignmentMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListLexiconAssignmentsRequest,
      io.github.panyam.agni.v1.webapi.ListLexiconAssignmentsResponse> getListLexiconAssignmentsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListLexiconAssignments",
      requestType = io.github.panyam.agni.v1.webapi.ListLexiconAssignmentsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListLexiconAssignmentsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListLexiconAssignmentsRequest,
      io.github.panyam.agni.v1.webapi.ListLexiconAssignmentsResponse> getListLexiconAssignmentsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListLexiconAssignmentsRequest, io.github.panyam.agni.v1.webapi.ListLexiconAssignmentsResponse> getListLexiconAssignmentsMethod;
    if ((getListLexiconAssignmentsMethod = LexiconServiceGrpc.getListLexiconAssignmentsMethod) == null) {
      synchronized (LexiconServiceGrpc.class) {
        if ((getListLexiconAssignmentsMethod = LexiconServiceGrpc.getListLexiconAssignmentsMethod) == null) {
          LexiconServiceGrpc.getListLexiconAssignmentsMethod = getListLexiconAssignmentsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListLexiconAssignmentsRequest, io.github.panyam.agni.v1.webapi.ListLexiconAssignmentsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListLexiconAssignments"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListLexiconAssignmentsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListLexiconAssignmentsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new LexiconServiceMethodDescriptorSupplier("ListLexiconAssignments"))
              .build();
        }
      }
    }
    return getListLexiconAssignmentsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetLexiconAssignmentsRequest,
      io.github.panyam.agni.v1.webapi.BatchGetLexiconAssignmentsResponse> getBatchGetLexiconAssignmentsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "BatchGetLexiconAssignments",
      requestType = io.github.panyam.agni.v1.webapi.BatchGetLexiconAssignmentsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.BatchGetLexiconAssignmentsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetLexiconAssignmentsRequest,
      io.github.panyam.agni.v1.webapi.BatchGetLexiconAssignmentsResponse> getBatchGetLexiconAssignmentsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetLexiconAssignmentsRequest, io.github.panyam.agni.v1.webapi.BatchGetLexiconAssignmentsResponse> getBatchGetLexiconAssignmentsMethod;
    if ((getBatchGetLexiconAssignmentsMethod = LexiconServiceGrpc.getBatchGetLexiconAssignmentsMethod) == null) {
      synchronized (LexiconServiceGrpc.class) {
        if ((getBatchGetLexiconAssignmentsMethod = LexiconServiceGrpc.getBatchGetLexiconAssignmentsMethod) == null) {
          LexiconServiceGrpc.getBatchGetLexiconAssignmentsMethod = getBatchGetLexiconAssignmentsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.BatchGetLexiconAssignmentsRequest, io.github.panyam.agni.v1.webapi.BatchGetLexiconAssignmentsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "BatchGetLexiconAssignments"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchGetLexiconAssignmentsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchGetLexiconAssignmentsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new LexiconServiceMethodDescriptorSupplier("BatchGetLexiconAssignments"))
              .build();
        }
      }
    }
    return getBatchGetLexiconAssignmentsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateLexiconAssignmentRequest,
      io.github.panyam.agni.v1.webapi.LexiconAssignment> getCreateLexiconAssignmentMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "CreateLexiconAssignment",
      requestType = io.github.panyam.agni.v1.webapi.CreateLexiconAssignmentRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.LexiconAssignment.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateLexiconAssignmentRequest,
      io.github.panyam.agni.v1.webapi.LexiconAssignment> getCreateLexiconAssignmentMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateLexiconAssignmentRequest, io.github.panyam.agni.v1.webapi.LexiconAssignment> getCreateLexiconAssignmentMethod;
    if ((getCreateLexiconAssignmentMethod = LexiconServiceGrpc.getCreateLexiconAssignmentMethod) == null) {
      synchronized (LexiconServiceGrpc.class) {
        if ((getCreateLexiconAssignmentMethod = LexiconServiceGrpc.getCreateLexiconAssignmentMethod) == null) {
          LexiconServiceGrpc.getCreateLexiconAssignmentMethod = getCreateLexiconAssignmentMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.CreateLexiconAssignmentRequest, io.github.panyam.agni.v1.webapi.LexiconAssignment>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "CreateLexiconAssignment"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.CreateLexiconAssignmentRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.LexiconAssignment.getDefaultInstance()))
              .setSchemaDescriptor(new LexiconServiceMethodDescriptorSupplier("CreateLexiconAssignment"))
              .build();
        }
      }
    }
    return getCreateLexiconAssignmentMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateLexiconAssignmentRequest,
      io.github.panyam.agni.v1.webapi.LexiconAssignment> getUpdateLexiconAssignmentMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "UpdateLexiconAssignment",
      requestType = io.github.panyam.agni.v1.webapi.UpdateLexiconAssignmentRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.LexiconAssignment.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateLexiconAssignmentRequest,
      io.github.panyam.agni.v1.webapi.LexiconAssignment> getUpdateLexiconAssignmentMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateLexiconAssignmentRequest, io.github.panyam.agni.v1.webapi.LexiconAssignment> getUpdateLexiconAssignmentMethod;
    if ((getUpdateLexiconAssignmentMethod = LexiconServiceGrpc.getUpdateLexiconAssignmentMethod) == null) {
      synchronized (LexiconServiceGrpc.class) {
        if ((getUpdateLexiconAssignmentMethod = LexiconServiceGrpc.getUpdateLexiconAssignmentMethod) == null) {
          LexiconServiceGrpc.getUpdateLexiconAssignmentMethod = getUpdateLexiconAssignmentMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.UpdateLexiconAssignmentRequest, io.github.panyam.agni.v1.webapi.LexiconAssignment>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "UpdateLexiconAssignment"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.UpdateLexiconAssignmentRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.LexiconAssignment.getDefaultInstance()))
              .setSchemaDescriptor(new LexiconServiceMethodDescriptorSupplier("UpdateLexiconAssignment"))
              .build();
        }
      }
    }
    return getUpdateLexiconAssignmentMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteLexiconAssignmentRequest,
      com.google.protobuf.Empty> getDeleteLexiconAssignmentMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "DeleteLexiconAssignment",
      requestType = io.github.panyam.agni.v1.webapi.DeleteLexiconAssignmentRequest.class,
      responseType = com.google.protobuf.Empty.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteLexiconAssignmentRequest,
      com.google.protobuf.Empty> getDeleteLexiconAssignmentMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteLexiconAssignmentRequest, com.google.protobuf.Empty> getDeleteLexiconAssignmentMethod;
    if ((getDeleteLexiconAssignmentMethod = LexiconServiceGrpc.getDeleteLexiconAssignmentMethod) == null) {
      synchronized (LexiconServiceGrpc.class) {
        if ((getDeleteLexiconAssignmentMethod = LexiconServiceGrpc.getDeleteLexiconAssignmentMethod) == null) {
          LexiconServiceGrpc.getDeleteLexiconAssignmentMethod = getDeleteLexiconAssignmentMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.DeleteLexiconAssignmentRequest, com.google.protobuf.Empty>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "DeleteLexiconAssignment"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.DeleteLexiconAssignmentRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  com.google.protobuf.Empty.getDefaultInstance()))
              .setSchemaDescriptor(new LexiconServiceMethodDescriptorSupplier("DeleteLexiconAssignment"))
              .build();
        }
      }
    }
    return getDeleteLexiconAssignmentMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateLexiconAssignmentsRequest,
      io.github.panyam.agni.v1.webapi.BatchUpdateLexiconAssignmentsResponse> getBatchUpdateLexiconAssignmentsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "BatchUpdateLexiconAssignments",
      requestType = io.github.panyam.agni.v1.webapi.BatchUpdateLexiconAssignmentsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.BatchUpdateLexiconAssignmentsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateLexiconAssignmentsRequest,
      io.github.panyam.agni.v1.webapi.BatchUpdateLexiconAssignmentsResponse> getBatchUpdateLexiconAssignmentsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateLexiconAssignmentsRequest, io.github.panyam.agni.v1.webapi.BatchUpdateLexiconAssignmentsResponse> getBatchUpdateLexiconAssignmentsMethod;
    if ((getBatchUpdateLexiconAssignmentsMethod = LexiconServiceGrpc.getBatchUpdateLexiconAssignmentsMethod) == null) {
      synchronized (LexiconServiceGrpc.class) {
        if ((getBatchUpdateLexiconAssignmentsMethod = LexiconServiceGrpc.getBatchUpdateLexiconAssignmentsMethod) == null) {
          LexiconServiceGrpc.getBatchUpdateLexiconAssignmentsMethod = getBatchUpdateLexiconAssignmentsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.BatchUpdateLexiconAssignmentsRequest, io.github.panyam.agni.v1.webapi.BatchUpdateLexiconAssignmentsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "BatchUpdateLexiconAssignments"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchUpdateLexiconAssignmentsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchUpdateLexiconAssignmentsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new LexiconServiceMethodDescriptorSupplier("BatchUpdateLexiconAssignments"))
              .build();
        }
      }
    }
    return getBatchUpdateLexiconAssignmentsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetLexiconKeyRequest,
      io.github.panyam.agni.v1.webapi.LexiconKey> getGetLexiconKeyMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetLexiconKey",
      requestType = io.github.panyam.agni.v1.webapi.GetLexiconKeyRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.LexiconKey.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetLexiconKeyRequest,
      io.github.panyam.agni.v1.webapi.LexiconKey> getGetLexiconKeyMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetLexiconKeyRequest, io.github.panyam.agni.v1.webapi.LexiconKey> getGetLexiconKeyMethod;
    if ((getGetLexiconKeyMethod = LexiconServiceGrpc.getGetLexiconKeyMethod) == null) {
      synchronized (LexiconServiceGrpc.class) {
        if ((getGetLexiconKeyMethod = LexiconServiceGrpc.getGetLexiconKeyMethod) == null) {
          LexiconServiceGrpc.getGetLexiconKeyMethod = getGetLexiconKeyMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetLexiconKeyRequest, io.github.panyam.agni.v1.webapi.LexiconKey>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetLexiconKey"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetLexiconKeyRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.LexiconKey.getDefaultInstance()))
              .setSchemaDescriptor(new LexiconServiceMethodDescriptorSupplier("GetLexiconKey"))
              .build();
        }
      }
    }
    return getGetLexiconKeyMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListLexiconKeysRequest,
      io.github.panyam.agni.v1.webapi.ListLexiconKeysResponse> getListLexiconKeysMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListLexiconKeys",
      requestType = io.github.panyam.agni.v1.webapi.ListLexiconKeysRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListLexiconKeysResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListLexiconKeysRequest,
      io.github.panyam.agni.v1.webapi.ListLexiconKeysResponse> getListLexiconKeysMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListLexiconKeysRequest, io.github.panyam.agni.v1.webapi.ListLexiconKeysResponse> getListLexiconKeysMethod;
    if ((getListLexiconKeysMethod = LexiconServiceGrpc.getListLexiconKeysMethod) == null) {
      synchronized (LexiconServiceGrpc.class) {
        if ((getListLexiconKeysMethod = LexiconServiceGrpc.getListLexiconKeysMethod) == null) {
          LexiconServiceGrpc.getListLexiconKeysMethod = getListLexiconKeysMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListLexiconKeysRequest, io.github.panyam.agni.v1.webapi.ListLexiconKeysResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListLexiconKeys"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListLexiconKeysRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListLexiconKeysResponse.getDefaultInstance()))
              .setSchemaDescriptor(new LexiconServiceMethodDescriptorSupplier("ListLexiconKeys"))
              .build();
        }
      }
    }
    return getListLexiconKeysMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetLexiconKeysRequest,
      io.github.panyam.agni.v1.webapi.BatchGetLexiconKeysResponse> getBatchGetLexiconKeysMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "BatchGetLexiconKeys",
      requestType = io.github.panyam.agni.v1.webapi.BatchGetLexiconKeysRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.BatchGetLexiconKeysResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetLexiconKeysRequest,
      io.github.panyam.agni.v1.webapi.BatchGetLexiconKeysResponse> getBatchGetLexiconKeysMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetLexiconKeysRequest, io.github.panyam.agni.v1.webapi.BatchGetLexiconKeysResponse> getBatchGetLexiconKeysMethod;
    if ((getBatchGetLexiconKeysMethod = LexiconServiceGrpc.getBatchGetLexiconKeysMethod) == null) {
      synchronized (LexiconServiceGrpc.class) {
        if ((getBatchGetLexiconKeysMethod = LexiconServiceGrpc.getBatchGetLexiconKeysMethod) == null) {
          LexiconServiceGrpc.getBatchGetLexiconKeysMethod = getBatchGetLexiconKeysMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.BatchGetLexiconKeysRequest, io.github.panyam.agni.v1.webapi.BatchGetLexiconKeysResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "BatchGetLexiconKeys"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchGetLexiconKeysRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchGetLexiconKeysResponse.getDefaultInstance()))
              .setSchemaDescriptor(new LexiconServiceMethodDescriptorSupplier("BatchGetLexiconKeys"))
              .build();
        }
      }
    }
    return getBatchGetLexiconKeysMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateLexiconKeyRequest,
      io.github.panyam.agni.v1.webapi.LexiconKey> getCreateLexiconKeyMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "CreateLexiconKey",
      requestType = io.github.panyam.agni.v1.webapi.CreateLexiconKeyRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.LexiconKey.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateLexiconKeyRequest,
      io.github.panyam.agni.v1.webapi.LexiconKey> getCreateLexiconKeyMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateLexiconKeyRequest, io.github.panyam.agni.v1.webapi.LexiconKey> getCreateLexiconKeyMethod;
    if ((getCreateLexiconKeyMethod = LexiconServiceGrpc.getCreateLexiconKeyMethod) == null) {
      synchronized (LexiconServiceGrpc.class) {
        if ((getCreateLexiconKeyMethod = LexiconServiceGrpc.getCreateLexiconKeyMethod) == null) {
          LexiconServiceGrpc.getCreateLexiconKeyMethod = getCreateLexiconKeyMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.CreateLexiconKeyRequest, io.github.panyam.agni.v1.webapi.LexiconKey>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "CreateLexiconKey"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.CreateLexiconKeyRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.LexiconKey.getDefaultInstance()))
              .setSchemaDescriptor(new LexiconServiceMethodDescriptorSupplier("CreateLexiconKey"))
              .build();
        }
      }
    }
    return getCreateLexiconKeyMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateLexiconKeyRequest,
      io.github.panyam.agni.v1.webapi.LexiconKey> getUpdateLexiconKeyMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "UpdateLexiconKey",
      requestType = io.github.panyam.agni.v1.webapi.UpdateLexiconKeyRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.LexiconKey.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateLexiconKeyRequest,
      io.github.panyam.agni.v1.webapi.LexiconKey> getUpdateLexiconKeyMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateLexiconKeyRequest, io.github.panyam.agni.v1.webapi.LexiconKey> getUpdateLexiconKeyMethod;
    if ((getUpdateLexiconKeyMethod = LexiconServiceGrpc.getUpdateLexiconKeyMethod) == null) {
      synchronized (LexiconServiceGrpc.class) {
        if ((getUpdateLexiconKeyMethod = LexiconServiceGrpc.getUpdateLexiconKeyMethod) == null) {
          LexiconServiceGrpc.getUpdateLexiconKeyMethod = getUpdateLexiconKeyMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.UpdateLexiconKeyRequest, io.github.panyam.agni.v1.webapi.LexiconKey>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "UpdateLexiconKey"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.UpdateLexiconKeyRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.LexiconKey.getDefaultInstance()))
              .setSchemaDescriptor(new LexiconServiceMethodDescriptorSupplier("UpdateLexiconKey"))
              .build();
        }
      }
    }
    return getUpdateLexiconKeyMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteLexiconKeyRequest,
      com.google.protobuf.Empty> getDeleteLexiconKeyMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "DeleteLexiconKey",
      requestType = io.github.panyam.agni.v1.webapi.DeleteLexiconKeyRequest.class,
      responseType = com.google.protobuf.Empty.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteLexiconKeyRequest,
      com.google.protobuf.Empty> getDeleteLexiconKeyMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteLexiconKeyRequest, com.google.protobuf.Empty> getDeleteLexiconKeyMethod;
    if ((getDeleteLexiconKeyMethod = LexiconServiceGrpc.getDeleteLexiconKeyMethod) == null) {
      synchronized (LexiconServiceGrpc.class) {
        if ((getDeleteLexiconKeyMethod = LexiconServiceGrpc.getDeleteLexiconKeyMethod) == null) {
          LexiconServiceGrpc.getDeleteLexiconKeyMethod = getDeleteLexiconKeyMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.DeleteLexiconKeyRequest, com.google.protobuf.Empty>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "DeleteLexiconKey"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.DeleteLexiconKeyRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  com.google.protobuf.Empty.getDefaultInstance()))
              .setSchemaDescriptor(new LexiconServiceMethodDescriptorSupplier("DeleteLexiconKey"))
              .build();
        }
      }
    }
    return getDeleteLexiconKeyMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateLexiconKeysRequest,
      io.github.panyam.agni.v1.webapi.BatchUpdateLexiconKeysResponse> getBatchUpdateLexiconKeysMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "BatchUpdateLexiconKeys",
      requestType = io.github.panyam.agni.v1.webapi.BatchUpdateLexiconKeysRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.BatchUpdateLexiconKeysResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateLexiconKeysRequest,
      io.github.panyam.agni.v1.webapi.BatchUpdateLexiconKeysResponse> getBatchUpdateLexiconKeysMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateLexiconKeysRequest, io.github.panyam.agni.v1.webapi.BatchUpdateLexiconKeysResponse> getBatchUpdateLexiconKeysMethod;
    if ((getBatchUpdateLexiconKeysMethod = LexiconServiceGrpc.getBatchUpdateLexiconKeysMethod) == null) {
      synchronized (LexiconServiceGrpc.class) {
        if ((getBatchUpdateLexiconKeysMethod = LexiconServiceGrpc.getBatchUpdateLexiconKeysMethod) == null) {
          LexiconServiceGrpc.getBatchUpdateLexiconKeysMethod = getBatchUpdateLexiconKeysMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.BatchUpdateLexiconKeysRequest, io.github.panyam.agni.v1.webapi.BatchUpdateLexiconKeysResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "BatchUpdateLexiconKeys"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchUpdateLexiconKeysRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchUpdateLexiconKeysResponse.getDefaultInstance()))
              .setSchemaDescriptor(new LexiconServiceMethodDescriptorSupplier("BatchUpdateLexiconKeys"))
              .build();
        }
      }
    }
    return getBatchUpdateLexiconKeysMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetEffectiveLexiconRequest,
      io.github.panyam.agni.v1.webapi.GetEffectiveLexiconResponse> getGetEffectiveLexiconMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetEffectiveLexicon",
      requestType = io.github.panyam.agni.v1.webapi.GetEffectiveLexiconRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.GetEffectiveLexiconResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetEffectiveLexiconRequest,
      io.github.panyam.agni.v1.webapi.GetEffectiveLexiconResponse> getGetEffectiveLexiconMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetEffectiveLexiconRequest, io.github.panyam.agni.v1.webapi.GetEffectiveLexiconResponse> getGetEffectiveLexiconMethod;
    if ((getGetEffectiveLexiconMethod = LexiconServiceGrpc.getGetEffectiveLexiconMethod) == null) {
      synchronized (LexiconServiceGrpc.class) {
        if ((getGetEffectiveLexiconMethod = LexiconServiceGrpc.getGetEffectiveLexiconMethod) == null) {
          LexiconServiceGrpc.getGetEffectiveLexiconMethod = getGetEffectiveLexiconMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetEffectiveLexiconRequest, io.github.panyam.agni.v1.webapi.GetEffectiveLexiconResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetEffectiveLexicon"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetEffectiveLexiconRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetEffectiveLexiconResponse.getDefaultInstance()))
              .setSchemaDescriptor(new LexiconServiceMethodDescriptorSupplier("GetEffectiveLexicon"))
              .build();
        }
      }
    }
    return getGetEffectiveLexiconMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ExplainNetRequest,
      io.github.panyam.agni.v1.webapi.ExplainNetResponse> getExplainNetMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ExplainNet",
      requestType = io.github.panyam.agni.v1.webapi.ExplainNetRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ExplainNetResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ExplainNetRequest,
      io.github.panyam.agni.v1.webapi.ExplainNetResponse> getExplainNetMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ExplainNetRequest, io.github.panyam.agni.v1.webapi.ExplainNetResponse> getExplainNetMethod;
    if ((getExplainNetMethod = LexiconServiceGrpc.getExplainNetMethod) == null) {
      synchronized (LexiconServiceGrpc.class) {
        if ((getExplainNetMethod = LexiconServiceGrpc.getExplainNetMethod) == null) {
          LexiconServiceGrpc.getExplainNetMethod = getExplainNetMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ExplainNetRequest, io.github.panyam.agni.v1.webapi.ExplainNetResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ExplainNet"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ExplainNetRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ExplainNetResponse.getDefaultInstance()))
              .setSchemaDescriptor(new LexiconServiceMethodDescriptorSupplier("ExplainNet"))
              .build();
        }
      }
    }
    return getExplainNetMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CompareLexiconsRequest,
      io.github.panyam.agni.v1.webapi.CompareLexiconsResponse> getCompareLexiconsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "CompareLexicons",
      requestType = io.github.panyam.agni.v1.webapi.CompareLexiconsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.CompareLexiconsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CompareLexiconsRequest,
      io.github.panyam.agni.v1.webapi.CompareLexiconsResponse> getCompareLexiconsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CompareLexiconsRequest, io.github.panyam.agni.v1.webapi.CompareLexiconsResponse> getCompareLexiconsMethod;
    if ((getCompareLexiconsMethod = LexiconServiceGrpc.getCompareLexiconsMethod) == null) {
      synchronized (LexiconServiceGrpc.class) {
        if ((getCompareLexiconsMethod = LexiconServiceGrpc.getCompareLexiconsMethod) == null) {
          LexiconServiceGrpc.getCompareLexiconsMethod = getCompareLexiconsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.CompareLexiconsRequest, io.github.panyam.agni.v1.webapi.CompareLexiconsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "CompareLexicons"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.CompareLexiconsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.CompareLexiconsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new LexiconServiceMethodDescriptorSupplier("CompareLexicons"))
              .build();
        }
      }
    }
    return getCompareLexiconsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.RenderConventionRequest,
      io.github.panyam.agni.v1.webapi.RenderConventionResponse> getRenderConventionMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "RenderConvention",
      requestType = io.github.panyam.agni.v1.webapi.RenderConventionRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.RenderConventionResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.RenderConventionRequest,
      io.github.panyam.agni.v1.webapi.RenderConventionResponse> getRenderConventionMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.RenderConventionRequest, io.github.panyam.agni.v1.webapi.RenderConventionResponse> getRenderConventionMethod;
    if ((getRenderConventionMethod = LexiconServiceGrpc.getRenderConventionMethod) == null) {
      synchronized (LexiconServiceGrpc.class) {
        if ((getRenderConventionMethod = LexiconServiceGrpc.getRenderConventionMethod) == null) {
          LexiconServiceGrpc.getRenderConventionMethod = getRenderConventionMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.RenderConventionRequest, io.github.panyam.agni.v1.webapi.RenderConventionResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "RenderConvention"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.RenderConventionRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.RenderConventionResponse.getDefaultInstance()))
              .setSchemaDescriptor(new LexiconServiceMethodDescriptorSupplier("RenderConvention"))
              .build();
        }
      }
    }
    return getRenderConventionMethod;
  }

  /**
   * Creates a new async stub that supports all call types for the service
   */
  public static LexiconServiceStub newStub(io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<LexiconServiceStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<LexiconServiceStub>() {
        @java.lang.Override
        public LexiconServiceStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new LexiconServiceStub(channel, callOptions);
        }
      };
    return LexiconServiceStub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports all types of calls on the service
   */
  public static LexiconServiceBlockingV2Stub newBlockingV2Stub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<LexiconServiceBlockingV2Stub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<LexiconServiceBlockingV2Stub>() {
        @java.lang.Override
        public LexiconServiceBlockingV2Stub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new LexiconServiceBlockingV2Stub(channel, callOptions);
        }
      };
    return LexiconServiceBlockingV2Stub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports unary and streaming output calls on the service
   */
  public static LexiconServiceBlockingStub newBlockingStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<LexiconServiceBlockingStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<LexiconServiceBlockingStub>() {
        @java.lang.Override
        public LexiconServiceBlockingStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new LexiconServiceBlockingStub(channel, callOptions);
        }
      };
    return LexiconServiceBlockingStub.newStub(factory, channel);
  }

  /**
   * Creates a new ListenableFuture-style stub that supports unary calls on the service
   */
  public static LexiconServiceFutureStub newFutureStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<LexiconServiceFutureStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<LexiconServiceFutureStub>() {
        @java.lang.Override
        public LexiconServiceFutureStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new LexiconServiceFutureStub(channel, callOptions);
        }
      };
    return LexiconServiceFutureStub.newStub(factory, channel);
  }

  /**
   * <pre>
   * LexiconService keeps stored lexicons and answers questions about the lexicon a snapshot was read
   * with.
   * </pre>
   */
  public interface AsyncService {

    /**
     * <pre>
     * CreateLexicon keeps a new lexicon. An id the server holds is ALREADY_EXISTS, and a lexicon that
     * does not load is INVALID_ARGUMENT.
     * </pre>
     */
    default void createLexicon(io.github.panyam.agni.v1.webapi.CreateLexiconRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Lexicon> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getCreateLexiconMethod(), responseObserver);
    }

    /**
     * <pre>
     * GetLexicon returns one lexicon, as a draft leaves it when one is named.
     * </pre>
     */
    default void getLexicon(io.github.panyam.agni.v1.webapi.GetLexiconRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Lexicon> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetLexiconMethod(), responseObserver);
    }

    /**
     * <pre>
     * ListLexicons lists the server's lexicons by name.
     * </pre>
     */
    default void listLexicons(io.github.panyam.agni.v1.webapi.ListLexiconsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListLexiconsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListLexiconsMethod(), responseObserver);
    }

    /**
     * <pre>
     * BatchGetLexicons returns the lexicons names lists, in that order. One the server lacks fails the
     * batch with NOT_FOUND.
     * </pre>
     */
    default void batchGetLexicons(io.github.panyam.agni.v1.webapi.BatchGetLexiconsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetLexiconsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getBatchGetLexiconsMethod(), responseObserver);
    }

    /**
     * <pre>
     * UpdateLexicon writes the fields update_mask names into the draft, each "lexicon" or
     * "lexicon.&lt;field&gt;". An empty mask replaces the whole lexicon.
     * </pre>
     */
    default void updateLexicon(io.github.panyam.agni.v1.webapi.UpdateLexiconRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Lexicon> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getUpdateLexiconMethod(), responseObserver);
    }

    /**
     * <pre>
     * DeleteLexicon removes a lexicon and its drafts. A design that names it then fails to read,
     * naming the lexicon.
     * </pre>
     */
    default void deleteLexicon(io.github.panyam.agni.v1.webapi.DeleteLexiconRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getDeleteLexiconMethod(), responseObserver);
    }

    /**
     * <pre>
     * ResetDefaultLexicon writes this server's built-in vocabulary into a draft of lexicons/default
     * (agni issue 2679), so a release's newer vocabulary is tried on the team's designs before it is
     * committed. A server that holds no lexicons/default makes it at once, with no draft. A draft that
     * is not lexicons/default's own is INVALID_ARGUMENT.
     * </pre>
     */
    default void resetDefaultLexicon(io.github.panyam.agni.v1.webapi.ResetDefaultLexiconRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Lexicon> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getResetDefaultLexiconMethod(), responseObserver);
    }

    /**
     * <pre>
     * A lexicon's assignments. One the lexicon lacks is NOT_FOUND, and a create of one it has is
     * ALREADY_EXISTS. An update writes the fields update_mask names, keeping the assignment's place,
     * and allow_missing adds a missing one at the end. A batch applies in order to one draft, whole or
     * not at all.
     * </pre>
     */
    default void getLexiconAssignment(io.github.panyam.agni.v1.webapi.GetLexiconAssignmentRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LexiconAssignment> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetLexiconAssignmentMethod(), responseObserver);
    }

    /**
     */
    default void listLexiconAssignments(io.github.panyam.agni.v1.webapi.ListLexiconAssignmentsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListLexiconAssignmentsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListLexiconAssignmentsMethod(), responseObserver);
    }

    /**
     */
    default void batchGetLexiconAssignments(io.github.panyam.agni.v1.webapi.BatchGetLexiconAssignmentsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetLexiconAssignmentsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getBatchGetLexiconAssignmentsMethod(), responseObserver);
    }

    /**
     */
    default void createLexiconAssignment(io.github.panyam.agni.v1.webapi.CreateLexiconAssignmentRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LexiconAssignment> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getCreateLexiconAssignmentMethod(), responseObserver);
    }

    /**
     */
    default void updateLexiconAssignment(io.github.panyam.agni.v1.webapi.UpdateLexiconAssignmentRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LexiconAssignment> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getUpdateLexiconAssignmentMethod(), responseObserver);
    }

    /**
     */
    default void deleteLexiconAssignment(io.github.panyam.agni.v1.webapi.DeleteLexiconAssignmentRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getDeleteLexiconAssignmentMethod(), responseObserver);
    }

    /**
     */
    default void batchUpdateLexiconAssignments(io.github.panyam.agni.v1.webapi.BatchUpdateLexiconAssignmentsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchUpdateLexiconAssignmentsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getBatchUpdateLexiconAssignmentsMethod(), responseObserver);
    }

    /**
     * <pre>
     * A lexicon's keys, the same way. Removing a key an assignment still sets is INVALID_ARGUMENT,
     * unless the engine declares it too.
     * </pre>
     */
    default void getLexiconKey(io.github.panyam.agni.v1.webapi.GetLexiconKeyRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LexiconKey> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetLexiconKeyMethod(), responseObserver);
    }

    /**
     */
    default void listLexiconKeys(io.github.panyam.agni.v1.webapi.ListLexiconKeysRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListLexiconKeysResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListLexiconKeysMethod(), responseObserver);
    }

    /**
     */
    default void batchGetLexiconKeys(io.github.panyam.agni.v1.webapi.BatchGetLexiconKeysRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetLexiconKeysResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getBatchGetLexiconKeysMethod(), responseObserver);
    }

    /**
     */
    default void createLexiconKey(io.github.panyam.agni.v1.webapi.CreateLexiconKeyRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LexiconKey> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getCreateLexiconKeyMethod(), responseObserver);
    }

    /**
     */
    default void updateLexiconKey(io.github.panyam.agni.v1.webapi.UpdateLexiconKeyRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LexiconKey> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getUpdateLexiconKeyMethod(), responseObserver);
    }

    /**
     */
    default void deleteLexiconKey(io.github.panyam.agni.v1.webapi.DeleteLexiconKeyRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getDeleteLexiconKeyMethod(), responseObserver);
    }

    /**
     */
    default void batchUpdateLexiconKeys(io.github.panyam.agni.v1.webapi.BatchUpdateLexiconKeysRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchUpdateLexiconKeysResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getBatchUpdateLexiconKeysMethod(), responseObserver);
    }

    /**
     * <pre>
     * GetEffectiveLexicon returns every pattern of the snapshot's effective lexicon, with where it came
     * from.
     * Given a candidate convention, it lays that over the built-ins instead. So a client editing a
     * convention lists what a read would use, and never merges a convention itself. A pattern that
     * will not compile is INVALID_ARGUMENT.
     * Deprecated: PropertyService answers for every claim (agni issue 2420).
     * </pre>
     */
    default void getEffectiveLexicon(io.github.panyam.agni.v1.webapi.GetEffectiveLexiconRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.GetEffectiveLexiconResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetEffectiveLexiconMethod(), responseObserver);
    }

    /**
     * <pre>
     * ExplainNet returns one net's roles with their reasons. It also returns every pattern of the
     * effective lexicon that the net's name matches, exclusions included. So a name that missed a
     * vocabulary shows what stopped it. A name missing from the design is NOT_FOUND.
     * Deprecated: use PropertyService.ExplainEntity, which answers ExplainNet's roles and claims, and
     * explains pins and components too. ExplainNet answers through it.
     * </pre>
     */
    default void explainNet(io.github.panyam.agni.v1.webapi.ExplainNetRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ExplainNetResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getExplainNetMethod(), responseObserver);
    }

    /**
     * <pre>
     * CompareLexicons reads the snapshot again, with a candidate convention replacing the original
     * one. It runs the rule catalog over both reads. It returns the nets whose roles change, and the
     * findings that appear or disappear.
     * Its successor is PropertyService.CompareAssignments, once that takes changes to a vocabulary's
     * patterns and to naming rules. Both answer through one comparison.
     * </pre>
     */
    default void compareLexicons(io.github.panyam.agni.v1.webapi.CompareLexiconsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.CompareLexiconsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getCompareLexiconsMethod(), responseObserver);
    }

    /**
     * <pre>
     * RenderConvention writes a convention as a project's YAML file. naming.Parse reads that file back
     * to the same message. It asks nothing about a design, so it names no snapshot.
     * Deprecated: a stored lexicon replaces a convention sent as a value (agni issue 2677). It answers
     * until the viewer's Lexicon panel is gone.
     * </pre>
     */
    default void renderConvention(io.github.panyam.agni.v1.webapi.RenderConventionRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RenderConventionResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getRenderConventionMethod(), responseObserver);
    }
  }

  /**
   * Base class for the server implementation of the service LexiconService.
   * <pre>
   * LexiconService keeps stored lexicons and answers questions about the lexicon a snapshot was read
   * with.
   * </pre>
   */
  public static abstract class LexiconServiceImplBase
      implements io.grpc.BindableService, AsyncService {

    @java.lang.Override public final io.grpc.ServerServiceDefinition bindService() {
      return LexiconServiceGrpc.bindService(this);
    }
  }

  /**
   * A stub to allow clients to do asynchronous rpc calls to service LexiconService.
   * <pre>
   * LexiconService keeps stored lexicons and answers questions about the lexicon a snapshot was read
   * with.
   * </pre>
   */
  public static final class LexiconServiceStub
      extends io.grpc.stub.AbstractAsyncStub<LexiconServiceStub> {
    private LexiconServiceStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected LexiconServiceStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new LexiconServiceStub(channel, callOptions);
    }

    /**
     * <pre>
     * CreateLexicon keeps a new lexicon. An id the server holds is ALREADY_EXISTS, and a lexicon that
     * does not load is INVALID_ARGUMENT.
     * </pre>
     */
    public void createLexicon(io.github.panyam.agni.v1.webapi.CreateLexiconRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Lexicon> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getCreateLexiconMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * GetLexicon returns one lexicon, as a draft leaves it when one is named.
     * </pre>
     */
    public void getLexicon(io.github.panyam.agni.v1.webapi.GetLexiconRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Lexicon> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetLexiconMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ListLexicons lists the server's lexicons by name.
     * </pre>
     */
    public void listLexicons(io.github.panyam.agni.v1.webapi.ListLexiconsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListLexiconsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListLexiconsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * BatchGetLexicons returns the lexicons names lists, in that order. One the server lacks fails the
     * batch with NOT_FOUND.
     * </pre>
     */
    public void batchGetLexicons(io.github.panyam.agni.v1.webapi.BatchGetLexiconsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetLexiconsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getBatchGetLexiconsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * UpdateLexicon writes the fields update_mask names into the draft, each "lexicon" or
     * "lexicon.&lt;field&gt;". An empty mask replaces the whole lexicon.
     * </pre>
     */
    public void updateLexicon(io.github.panyam.agni.v1.webapi.UpdateLexiconRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Lexicon> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getUpdateLexiconMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * DeleteLexicon removes a lexicon and its drafts. A design that names it then fails to read,
     * naming the lexicon.
     * </pre>
     */
    public void deleteLexicon(io.github.panyam.agni.v1.webapi.DeleteLexiconRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getDeleteLexiconMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ResetDefaultLexicon writes this server's built-in vocabulary into a draft of lexicons/default
     * (agni issue 2679), so a release's newer vocabulary is tried on the team's designs before it is
     * committed. A server that holds no lexicons/default makes it at once, with no draft. A draft that
     * is not lexicons/default's own is INVALID_ARGUMENT.
     * </pre>
     */
    public void resetDefaultLexicon(io.github.panyam.agni.v1.webapi.ResetDefaultLexiconRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Lexicon> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getResetDefaultLexiconMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * A lexicon's assignments. One the lexicon lacks is NOT_FOUND, and a create of one it has is
     * ALREADY_EXISTS. An update writes the fields update_mask names, keeping the assignment's place,
     * and allow_missing adds a missing one at the end. A batch applies in order to one draft, whole or
     * not at all.
     * </pre>
     */
    public void getLexiconAssignment(io.github.panyam.agni.v1.webapi.GetLexiconAssignmentRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LexiconAssignment> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetLexiconAssignmentMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void listLexiconAssignments(io.github.panyam.agni.v1.webapi.ListLexiconAssignmentsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListLexiconAssignmentsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListLexiconAssignmentsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void batchGetLexiconAssignments(io.github.panyam.agni.v1.webapi.BatchGetLexiconAssignmentsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetLexiconAssignmentsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getBatchGetLexiconAssignmentsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void createLexiconAssignment(io.github.panyam.agni.v1.webapi.CreateLexiconAssignmentRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LexiconAssignment> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getCreateLexiconAssignmentMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void updateLexiconAssignment(io.github.panyam.agni.v1.webapi.UpdateLexiconAssignmentRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LexiconAssignment> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getUpdateLexiconAssignmentMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void deleteLexiconAssignment(io.github.panyam.agni.v1.webapi.DeleteLexiconAssignmentRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getDeleteLexiconAssignmentMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void batchUpdateLexiconAssignments(io.github.panyam.agni.v1.webapi.BatchUpdateLexiconAssignmentsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchUpdateLexiconAssignmentsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getBatchUpdateLexiconAssignmentsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * A lexicon's keys, the same way. Removing a key an assignment still sets is INVALID_ARGUMENT,
     * unless the engine declares it too.
     * </pre>
     */
    public void getLexiconKey(io.github.panyam.agni.v1.webapi.GetLexiconKeyRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LexiconKey> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetLexiconKeyMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void listLexiconKeys(io.github.panyam.agni.v1.webapi.ListLexiconKeysRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListLexiconKeysResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListLexiconKeysMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void batchGetLexiconKeys(io.github.panyam.agni.v1.webapi.BatchGetLexiconKeysRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetLexiconKeysResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getBatchGetLexiconKeysMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void createLexiconKey(io.github.panyam.agni.v1.webapi.CreateLexiconKeyRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LexiconKey> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getCreateLexiconKeyMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void updateLexiconKey(io.github.panyam.agni.v1.webapi.UpdateLexiconKeyRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LexiconKey> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getUpdateLexiconKeyMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void deleteLexiconKey(io.github.panyam.agni.v1.webapi.DeleteLexiconKeyRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getDeleteLexiconKeyMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void batchUpdateLexiconKeys(io.github.panyam.agni.v1.webapi.BatchUpdateLexiconKeysRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchUpdateLexiconKeysResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getBatchUpdateLexiconKeysMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * GetEffectiveLexicon returns every pattern of the snapshot's effective lexicon, with where it came
     * from.
     * Given a candidate convention, it lays that over the built-ins instead. So a client editing a
     * convention lists what a read would use, and never merges a convention itself. A pattern that
     * will not compile is INVALID_ARGUMENT.
     * Deprecated: PropertyService answers for every claim (agni issue 2420).
     * </pre>
     */
    public void getEffectiveLexicon(io.github.panyam.agni.v1.webapi.GetEffectiveLexiconRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.GetEffectiveLexiconResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetEffectiveLexiconMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ExplainNet returns one net's roles with their reasons. It also returns every pattern of the
     * effective lexicon that the net's name matches, exclusions included. So a name that missed a
     * vocabulary shows what stopped it. A name missing from the design is NOT_FOUND.
     * Deprecated: use PropertyService.ExplainEntity, which answers ExplainNet's roles and claims, and
     * explains pins and components too. ExplainNet answers through it.
     * </pre>
     */
    public void explainNet(io.github.panyam.agni.v1.webapi.ExplainNetRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ExplainNetResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getExplainNetMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * CompareLexicons reads the snapshot again, with a candidate convention replacing the original
     * one. It runs the rule catalog over both reads. It returns the nets whose roles change, and the
     * findings that appear or disappear.
     * Its successor is PropertyService.CompareAssignments, once that takes changes to a vocabulary's
     * patterns and to naming rules. Both answer through one comparison.
     * </pre>
     */
    public void compareLexicons(io.github.panyam.agni.v1.webapi.CompareLexiconsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.CompareLexiconsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getCompareLexiconsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * RenderConvention writes a convention as a project's YAML file. naming.Parse reads that file back
     * to the same message. It asks nothing about a design, so it names no snapshot.
     * Deprecated: a stored lexicon replaces a convention sent as a value (agni issue 2677). It answers
     * until the viewer's Lexicon panel is gone.
     * </pre>
     */
    public void renderConvention(io.github.panyam.agni.v1.webapi.RenderConventionRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RenderConventionResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getRenderConventionMethod(), getCallOptions()), request, responseObserver);
    }
  }

  /**
   * A stub to allow clients to do synchronous rpc calls to service LexiconService.
   * <pre>
   * LexiconService keeps stored lexicons and answers questions about the lexicon a snapshot was read
   * with.
   * </pre>
   */
  public static final class LexiconServiceBlockingV2Stub
      extends io.grpc.stub.AbstractBlockingStub<LexiconServiceBlockingV2Stub> {
    private LexiconServiceBlockingV2Stub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected LexiconServiceBlockingV2Stub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new LexiconServiceBlockingV2Stub(channel, callOptions);
    }

    /**
     * <pre>
     * CreateLexicon keeps a new lexicon. An id the server holds is ALREADY_EXISTS, and a lexicon that
     * does not load is INVALID_ARGUMENT.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Lexicon createLexicon(io.github.panyam.agni.v1.webapi.CreateLexiconRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getCreateLexiconMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetLexicon returns one lexicon, as a draft leaves it when one is named.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Lexicon getLexicon(io.github.panyam.agni.v1.webapi.GetLexiconRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetLexiconMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListLexicons lists the server's lexicons by name.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListLexiconsResponse listLexicons(io.github.panyam.agni.v1.webapi.ListLexiconsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListLexiconsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchGetLexicons returns the lexicons names lists, in that order. One the server lacks fails the
     * batch with NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchGetLexiconsResponse batchGetLexicons(io.github.panyam.agni.v1.webapi.BatchGetLexiconsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getBatchGetLexiconsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateLexicon writes the fields update_mask names into the draft, each "lexicon" or
     * "lexicon.&lt;field&gt;". An empty mask replaces the whole lexicon.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Lexicon updateLexicon(io.github.panyam.agni.v1.webapi.UpdateLexiconRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getUpdateLexiconMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteLexicon removes a lexicon and its drafts. A design that names it then fails to read,
     * naming the lexicon.
     * </pre>
     */
    public com.google.protobuf.Empty deleteLexicon(io.github.panyam.agni.v1.webapi.DeleteLexiconRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getDeleteLexiconMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ResetDefaultLexicon writes this server's built-in vocabulary into a draft of lexicons/default
     * (agni issue 2679), so a release's newer vocabulary is tried on the team's designs before it is
     * committed. A server that holds no lexicons/default makes it at once, with no draft. A draft that
     * is not lexicons/default's own is INVALID_ARGUMENT.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Lexicon resetDefaultLexicon(io.github.panyam.agni.v1.webapi.ResetDefaultLexiconRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getResetDefaultLexiconMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * A lexicon's assignments. One the lexicon lacks is NOT_FOUND, and a create of one it has is
     * ALREADY_EXISTS. An update writes the fields update_mask names, keeping the assignment's place,
     * and allow_missing adds a missing one at the end. A batch applies in order to one draft, whole or
     * not at all.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LexiconAssignment getLexiconAssignment(io.github.panyam.agni.v1.webapi.GetLexiconAssignmentRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetLexiconAssignmentMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ListLexiconAssignmentsResponse listLexiconAssignments(io.github.panyam.agni.v1.webapi.ListLexiconAssignmentsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListLexiconAssignmentsMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.BatchGetLexiconAssignmentsResponse batchGetLexiconAssignments(io.github.panyam.agni.v1.webapi.BatchGetLexiconAssignmentsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getBatchGetLexiconAssignmentsMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.LexiconAssignment createLexiconAssignment(io.github.panyam.agni.v1.webapi.CreateLexiconAssignmentRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getCreateLexiconAssignmentMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.LexiconAssignment updateLexiconAssignment(io.github.panyam.agni.v1.webapi.UpdateLexiconAssignmentRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getUpdateLexiconAssignmentMethod(), getCallOptions(), request);
    }

    /**
     */
    public com.google.protobuf.Empty deleteLexiconAssignment(io.github.panyam.agni.v1.webapi.DeleteLexiconAssignmentRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getDeleteLexiconAssignmentMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.BatchUpdateLexiconAssignmentsResponse batchUpdateLexiconAssignments(io.github.panyam.agni.v1.webapi.BatchUpdateLexiconAssignmentsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getBatchUpdateLexiconAssignmentsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * A lexicon's keys, the same way. Removing a key an assignment still sets is INVALID_ARGUMENT,
     * unless the engine declares it too.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LexiconKey getLexiconKey(io.github.panyam.agni.v1.webapi.GetLexiconKeyRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetLexiconKeyMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ListLexiconKeysResponse listLexiconKeys(io.github.panyam.agni.v1.webapi.ListLexiconKeysRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListLexiconKeysMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.BatchGetLexiconKeysResponse batchGetLexiconKeys(io.github.panyam.agni.v1.webapi.BatchGetLexiconKeysRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getBatchGetLexiconKeysMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.LexiconKey createLexiconKey(io.github.panyam.agni.v1.webapi.CreateLexiconKeyRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getCreateLexiconKeyMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.LexiconKey updateLexiconKey(io.github.panyam.agni.v1.webapi.UpdateLexiconKeyRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getUpdateLexiconKeyMethod(), getCallOptions(), request);
    }

    /**
     */
    public com.google.protobuf.Empty deleteLexiconKey(io.github.panyam.agni.v1.webapi.DeleteLexiconKeyRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getDeleteLexiconKeyMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.BatchUpdateLexiconKeysResponse batchUpdateLexiconKeys(io.github.panyam.agni.v1.webapi.BatchUpdateLexiconKeysRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getBatchUpdateLexiconKeysMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetEffectiveLexicon returns every pattern of the snapshot's effective lexicon, with where it came
     * from.
     * Given a candidate convention, it lays that over the built-ins instead. So a client editing a
     * convention lists what a read would use, and never merges a convention itself. A pattern that
     * will not compile is INVALID_ARGUMENT.
     * Deprecated: PropertyService answers for every claim (agni issue 2420).
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.GetEffectiveLexiconResponse getEffectiveLexicon(io.github.panyam.agni.v1.webapi.GetEffectiveLexiconRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetEffectiveLexiconMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ExplainNet returns one net's roles with their reasons. It also returns every pattern of the
     * effective lexicon that the net's name matches, exclusions included. So a name that missed a
     * vocabulary shows what stopped it. A name missing from the design is NOT_FOUND.
     * Deprecated: use PropertyService.ExplainEntity, which answers ExplainNet's roles and claims, and
     * explains pins and components too. ExplainNet answers through it.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ExplainNetResponse explainNet(io.github.panyam.agni.v1.webapi.ExplainNetRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getExplainNetMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * CompareLexicons reads the snapshot again, with a candidate convention replacing the original
     * one. It runs the rule catalog over both reads. It returns the nets whose roles change, and the
     * findings that appear or disappear.
     * Its successor is PropertyService.CompareAssignments, once that takes changes to a vocabulary's
     * patterns and to naming rules. Both answer through one comparison.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.CompareLexiconsResponse compareLexicons(io.github.panyam.agni.v1.webapi.CompareLexiconsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getCompareLexiconsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * RenderConvention writes a convention as a project's YAML file. naming.Parse reads that file back
     * to the same message. It asks nothing about a design, so it names no snapshot.
     * Deprecated: a stored lexicon replaces a convention sent as a value (agni issue 2677). It answers
     * until the viewer's Lexicon panel is gone.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RenderConventionResponse renderConvention(io.github.panyam.agni.v1.webapi.RenderConventionRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getRenderConventionMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do limited synchronous rpc calls to service LexiconService.
   * <pre>
   * LexiconService keeps stored lexicons and answers questions about the lexicon a snapshot was read
   * with.
   * </pre>
   */
  public static final class LexiconServiceBlockingStub
      extends io.grpc.stub.AbstractBlockingStub<LexiconServiceBlockingStub> {
    private LexiconServiceBlockingStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected LexiconServiceBlockingStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new LexiconServiceBlockingStub(channel, callOptions);
    }

    /**
     * <pre>
     * CreateLexicon keeps a new lexicon. An id the server holds is ALREADY_EXISTS, and a lexicon that
     * does not load is INVALID_ARGUMENT.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Lexicon createLexicon(io.github.panyam.agni.v1.webapi.CreateLexiconRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getCreateLexiconMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetLexicon returns one lexicon, as a draft leaves it when one is named.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Lexicon getLexicon(io.github.panyam.agni.v1.webapi.GetLexiconRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetLexiconMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListLexicons lists the server's lexicons by name.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListLexiconsResponse listLexicons(io.github.panyam.agni.v1.webapi.ListLexiconsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListLexiconsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchGetLexicons returns the lexicons names lists, in that order. One the server lacks fails the
     * batch with NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchGetLexiconsResponse batchGetLexicons(io.github.panyam.agni.v1.webapi.BatchGetLexiconsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getBatchGetLexiconsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateLexicon writes the fields update_mask names into the draft, each "lexicon" or
     * "lexicon.&lt;field&gt;". An empty mask replaces the whole lexicon.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Lexicon updateLexicon(io.github.panyam.agni.v1.webapi.UpdateLexiconRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getUpdateLexiconMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteLexicon removes a lexicon and its drafts. A design that names it then fails to read,
     * naming the lexicon.
     * </pre>
     */
    public com.google.protobuf.Empty deleteLexicon(io.github.panyam.agni.v1.webapi.DeleteLexiconRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getDeleteLexiconMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ResetDefaultLexicon writes this server's built-in vocabulary into a draft of lexicons/default
     * (agni issue 2679), so a release's newer vocabulary is tried on the team's designs before it is
     * committed. A server that holds no lexicons/default makes it at once, with no draft. A draft that
     * is not lexicons/default's own is INVALID_ARGUMENT.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Lexicon resetDefaultLexicon(io.github.panyam.agni.v1.webapi.ResetDefaultLexiconRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getResetDefaultLexiconMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * A lexicon's assignments. One the lexicon lacks is NOT_FOUND, and a create of one it has is
     * ALREADY_EXISTS. An update writes the fields update_mask names, keeping the assignment's place,
     * and allow_missing adds a missing one at the end. A batch applies in order to one draft, whole or
     * not at all.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LexiconAssignment getLexiconAssignment(io.github.panyam.agni.v1.webapi.GetLexiconAssignmentRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetLexiconAssignmentMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ListLexiconAssignmentsResponse listLexiconAssignments(io.github.panyam.agni.v1.webapi.ListLexiconAssignmentsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListLexiconAssignmentsMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.BatchGetLexiconAssignmentsResponse batchGetLexiconAssignments(io.github.panyam.agni.v1.webapi.BatchGetLexiconAssignmentsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getBatchGetLexiconAssignmentsMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.LexiconAssignment createLexiconAssignment(io.github.panyam.agni.v1.webapi.CreateLexiconAssignmentRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getCreateLexiconAssignmentMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.LexiconAssignment updateLexiconAssignment(io.github.panyam.agni.v1.webapi.UpdateLexiconAssignmentRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getUpdateLexiconAssignmentMethod(), getCallOptions(), request);
    }

    /**
     */
    public com.google.protobuf.Empty deleteLexiconAssignment(io.github.panyam.agni.v1.webapi.DeleteLexiconAssignmentRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getDeleteLexiconAssignmentMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.BatchUpdateLexiconAssignmentsResponse batchUpdateLexiconAssignments(io.github.panyam.agni.v1.webapi.BatchUpdateLexiconAssignmentsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getBatchUpdateLexiconAssignmentsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * A lexicon's keys, the same way. Removing a key an assignment still sets is INVALID_ARGUMENT,
     * unless the engine declares it too.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LexiconKey getLexiconKey(io.github.panyam.agni.v1.webapi.GetLexiconKeyRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetLexiconKeyMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ListLexiconKeysResponse listLexiconKeys(io.github.panyam.agni.v1.webapi.ListLexiconKeysRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListLexiconKeysMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.BatchGetLexiconKeysResponse batchGetLexiconKeys(io.github.panyam.agni.v1.webapi.BatchGetLexiconKeysRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getBatchGetLexiconKeysMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.LexiconKey createLexiconKey(io.github.panyam.agni.v1.webapi.CreateLexiconKeyRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getCreateLexiconKeyMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.LexiconKey updateLexiconKey(io.github.panyam.agni.v1.webapi.UpdateLexiconKeyRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getUpdateLexiconKeyMethod(), getCallOptions(), request);
    }

    /**
     */
    public com.google.protobuf.Empty deleteLexiconKey(io.github.panyam.agni.v1.webapi.DeleteLexiconKeyRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getDeleteLexiconKeyMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.BatchUpdateLexiconKeysResponse batchUpdateLexiconKeys(io.github.panyam.agni.v1.webapi.BatchUpdateLexiconKeysRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getBatchUpdateLexiconKeysMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetEffectiveLexicon returns every pattern of the snapshot's effective lexicon, with where it came
     * from.
     * Given a candidate convention, it lays that over the built-ins instead. So a client editing a
     * convention lists what a read would use, and never merges a convention itself. A pattern that
     * will not compile is INVALID_ARGUMENT.
     * Deprecated: PropertyService answers for every claim (agni issue 2420).
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.GetEffectiveLexiconResponse getEffectiveLexicon(io.github.panyam.agni.v1.webapi.GetEffectiveLexiconRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetEffectiveLexiconMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ExplainNet returns one net's roles with their reasons. It also returns every pattern of the
     * effective lexicon that the net's name matches, exclusions included. So a name that missed a
     * vocabulary shows what stopped it. A name missing from the design is NOT_FOUND.
     * Deprecated: use PropertyService.ExplainEntity, which answers ExplainNet's roles and claims, and
     * explains pins and components too. ExplainNet answers through it.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ExplainNetResponse explainNet(io.github.panyam.agni.v1.webapi.ExplainNetRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getExplainNetMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * CompareLexicons reads the snapshot again, with a candidate convention replacing the original
     * one. It runs the rule catalog over both reads. It returns the nets whose roles change, and the
     * findings that appear or disappear.
     * Its successor is PropertyService.CompareAssignments, once that takes changes to a vocabulary's
     * patterns and to naming rules. Both answer through one comparison.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.CompareLexiconsResponse compareLexicons(io.github.panyam.agni.v1.webapi.CompareLexiconsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getCompareLexiconsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * RenderConvention writes a convention as a project's YAML file. naming.Parse reads that file back
     * to the same message. It asks nothing about a design, so it names no snapshot.
     * Deprecated: a stored lexicon replaces a convention sent as a value (agni issue 2677). It answers
     * until the viewer's Lexicon panel is gone.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RenderConventionResponse renderConvention(io.github.panyam.agni.v1.webapi.RenderConventionRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getRenderConventionMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do ListenableFuture-style rpc calls to service LexiconService.
   * <pre>
   * LexiconService keeps stored lexicons and answers questions about the lexicon a snapshot was read
   * with.
   * </pre>
   */
  public static final class LexiconServiceFutureStub
      extends io.grpc.stub.AbstractFutureStub<LexiconServiceFutureStub> {
    private LexiconServiceFutureStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected LexiconServiceFutureStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new LexiconServiceFutureStub(channel, callOptions);
    }

    /**
     * <pre>
     * CreateLexicon keeps a new lexicon. An id the server holds is ALREADY_EXISTS, and a lexicon that
     * does not load is INVALID_ARGUMENT.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Lexicon> createLexicon(
        io.github.panyam.agni.v1.webapi.CreateLexiconRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getCreateLexiconMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * GetLexicon returns one lexicon, as a draft leaves it when one is named.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Lexicon> getLexicon(
        io.github.panyam.agni.v1.webapi.GetLexiconRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetLexiconMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ListLexicons lists the server's lexicons by name.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListLexiconsResponse> listLexicons(
        io.github.panyam.agni.v1.webapi.ListLexiconsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListLexiconsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * BatchGetLexicons returns the lexicons names lists, in that order. One the server lacks fails the
     * batch with NOT_FOUND.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.BatchGetLexiconsResponse> batchGetLexicons(
        io.github.panyam.agni.v1.webapi.BatchGetLexiconsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getBatchGetLexiconsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * UpdateLexicon writes the fields update_mask names into the draft, each "lexicon" or
     * "lexicon.&lt;field&gt;". An empty mask replaces the whole lexicon.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Lexicon> updateLexicon(
        io.github.panyam.agni.v1.webapi.UpdateLexiconRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getUpdateLexiconMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * DeleteLexicon removes a lexicon and its drafts. A design that names it then fails to read,
     * naming the lexicon.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<com.google.protobuf.Empty> deleteLexicon(
        io.github.panyam.agni.v1.webapi.DeleteLexiconRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getDeleteLexiconMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ResetDefaultLexicon writes this server's built-in vocabulary into a draft of lexicons/default
     * (agni issue 2679), so a release's newer vocabulary is tried on the team's designs before it is
     * committed. A server that holds no lexicons/default makes it at once, with no draft. A draft that
     * is not lexicons/default's own is INVALID_ARGUMENT.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Lexicon> resetDefaultLexicon(
        io.github.panyam.agni.v1.webapi.ResetDefaultLexiconRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getResetDefaultLexiconMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * A lexicon's assignments. One the lexicon lacks is NOT_FOUND, and a create of one it has is
     * ALREADY_EXISTS. An update writes the fields update_mask names, keeping the assignment's place,
     * and allow_missing adds a missing one at the end. A batch applies in order to one draft, whole or
     * not at all.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.LexiconAssignment> getLexiconAssignment(
        io.github.panyam.agni.v1.webapi.GetLexiconAssignmentRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetLexiconAssignmentMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListLexiconAssignmentsResponse> listLexiconAssignments(
        io.github.panyam.agni.v1.webapi.ListLexiconAssignmentsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListLexiconAssignmentsMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.BatchGetLexiconAssignmentsResponse> batchGetLexiconAssignments(
        io.github.panyam.agni.v1.webapi.BatchGetLexiconAssignmentsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getBatchGetLexiconAssignmentsMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.LexiconAssignment> createLexiconAssignment(
        io.github.panyam.agni.v1.webapi.CreateLexiconAssignmentRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getCreateLexiconAssignmentMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.LexiconAssignment> updateLexiconAssignment(
        io.github.panyam.agni.v1.webapi.UpdateLexiconAssignmentRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getUpdateLexiconAssignmentMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<com.google.protobuf.Empty> deleteLexiconAssignment(
        io.github.panyam.agni.v1.webapi.DeleteLexiconAssignmentRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getDeleteLexiconAssignmentMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.BatchUpdateLexiconAssignmentsResponse> batchUpdateLexiconAssignments(
        io.github.panyam.agni.v1.webapi.BatchUpdateLexiconAssignmentsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getBatchUpdateLexiconAssignmentsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * A lexicon's keys, the same way. Removing a key an assignment still sets is INVALID_ARGUMENT,
     * unless the engine declares it too.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.LexiconKey> getLexiconKey(
        io.github.panyam.agni.v1.webapi.GetLexiconKeyRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetLexiconKeyMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListLexiconKeysResponse> listLexiconKeys(
        io.github.panyam.agni.v1.webapi.ListLexiconKeysRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListLexiconKeysMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.BatchGetLexiconKeysResponse> batchGetLexiconKeys(
        io.github.panyam.agni.v1.webapi.BatchGetLexiconKeysRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getBatchGetLexiconKeysMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.LexiconKey> createLexiconKey(
        io.github.panyam.agni.v1.webapi.CreateLexiconKeyRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getCreateLexiconKeyMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.LexiconKey> updateLexiconKey(
        io.github.panyam.agni.v1.webapi.UpdateLexiconKeyRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getUpdateLexiconKeyMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<com.google.protobuf.Empty> deleteLexiconKey(
        io.github.panyam.agni.v1.webapi.DeleteLexiconKeyRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getDeleteLexiconKeyMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.BatchUpdateLexiconKeysResponse> batchUpdateLexiconKeys(
        io.github.panyam.agni.v1.webapi.BatchUpdateLexiconKeysRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getBatchUpdateLexiconKeysMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * GetEffectiveLexicon returns every pattern of the snapshot's effective lexicon, with where it came
     * from.
     * Given a candidate convention, it lays that over the built-ins instead. So a client editing a
     * convention lists what a read would use, and never merges a convention itself. A pattern that
     * will not compile is INVALID_ARGUMENT.
     * Deprecated: PropertyService answers for every claim (agni issue 2420).
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.GetEffectiveLexiconResponse> getEffectiveLexicon(
        io.github.panyam.agni.v1.webapi.GetEffectiveLexiconRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetEffectiveLexiconMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ExplainNet returns one net's roles with their reasons. It also returns every pattern of the
     * effective lexicon that the net's name matches, exclusions included. So a name that missed a
     * vocabulary shows what stopped it. A name missing from the design is NOT_FOUND.
     * Deprecated: use PropertyService.ExplainEntity, which answers ExplainNet's roles and claims, and
     * explains pins and components too. ExplainNet answers through it.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ExplainNetResponse> explainNet(
        io.github.panyam.agni.v1.webapi.ExplainNetRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getExplainNetMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * CompareLexicons reads the snapshot again, with a candidate convention replacing the original
     * one. It runs the rule catalog over both reads. It returns the nets whose roles change, and the
     * findings that appear or disappear.
     * Its successor is PropertyService.CompareAssignments, once that takes changes to a vocabulary's
     * patterns and to naming rules. Both answer through one comparison.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.CompareLexiconsResponse> compareLexicons(
        io.github.panyam.agni.v1.webapi.CompareLexiconsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getCompareLexiconsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * RenderConvention writes a convention as a project's YAML file. naming.Parse reads that file back
     * to the same message. It asks nothing about a design, so it names no snapshot.
     * Deprecated: a stored lexicon replaces a convention sent as a value (agni issue 2677). It answers
     * until the viewer's Lexicon panel is gone.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.RenderConventionResponse> renderConvention(
        io.github.panyam.agni.v1.webapi.RenderConventionRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getRenderConventionMethod(), getCallOptions()), request);
    }
  }

  private static final int METHODID_CREATE_LEXICON = 0;
  private static final int METHODID_GET_LEXICON = 1;
  private static final int METHODID_LIST_LEXICONS = 2;
  private static final int METHODID_BATCH_GET_LEXICONS = 3;
  private static final int METHODID_UPDATE_LEXICON = 4;
  private static final int METHODID_DELETE_LEXICON = 5;
  private static final int METHODID_RESET_DEFAULT_LEXICON = 6;
  private static final int METHODID_GET_LEXICON_ASSIGNMENT = 7;
  private static final int METHODID_LIST_LEXICON_ASSIGNMENTS = 8;
  private static final int METHODID_BATCH_GET_LEXICON_ASSIGNMENTS = 9;
  private static final int METHODID_CREATE_LEXICON_ASSIGNMENT = 10;
  private static final int METHODID_UPDATE_LEXICON_ASSIGNMENT = 11;
  private static final int METHODID_DELETE_LEXICON_ASSIGNMENT = 12;
  private static final int METHODID_BATCH_UPDATE_LEXICON_ASSIGNMENTS = 13;
  private static final int METHODID_GET_LEXICON_KEY = 14;
  private static final int METHODID_LIST_LEXICON_KEYS = 15;
  private static final int METHODID_BATCH_GET_LEXICON_KEYS = 16;
  private static final int METHODID_CREATE_LEXICON_KEY = 17;
  private static final int METHODID_UPDATE_LEXICON_KEY = 18;
  private static final int METHODID_DELETE_LEXICON_KEY = 19;
  private static final int METHODID_BATCH_UPDATE_LEXICON_KEYS = 20;
  private static final int METHODID_GET_EFFECTIVE_LEXICON = 21;
  private static final int METHODID_EXPLAIN_NET = 22;
  private static final int METHODID_COMPARE_LEXICONS = 23;
  private static final int METHODID_RENDER_CONVENTION = 24;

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
        case METHODID_CREATE_LEXICON:
          serviceImpl.createLexicon((io.github.panyam.agni.v1.webapi.CreateLexiconRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Lexicon>) responseObserver);
          break;
        case METHODID_GET_LEXICON:
          serviceImpl.getLexicon((io.github.panyam.agni.v1.webapi.GetLexiconRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Lexicon>) responseObserver);
          break;
        case METHODID_LIST_LEXICONS:
          serviceImpl.listLexicons((io.github.panyam.agni.v1.webapi.ListLexiconsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListLexiconsResponse>) responseObserver);
          break;
        case METHODID_BATCH_GET_LEXICONS:
          serviceImpl.batchGetLexicons((io.github.panyam.agni.v1.webapi.BatchGetLexiconsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetLexiconsResponse>) responseObserver);
          break;
        case METHODID_UPDATE_LEXICON:
          serviceImpl.updateLexicon((io.github.panyam.agni.v1.webapi.UpdateLexiconRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Lexicon>) responseObserver);
          break;
        case METHODID_DELETE_LEXICON:
          serviceImpl.deleteLexicon((io.github.panyam.agni.v1.webapi.DeleteLexiconRequest) request,
              (io.grpc.stub.StreamObserver<com.google.protobuf.Empty>) responseObserver);
          break;
        case METHODID_RESET_DEFAULT_LEXICON:
          serviceImpl.resetDefaultLexicon((io.github.panyam.agni.v1.webapi.ResetDefaultLexiconRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Lexicon>) responseObserver);
          break;
        case METHODID_GET_LEXICON_ASSIGNMENT:
          serviceImpl.getLexiconAssignment((io.github.panyam.agni.v1.webapi.GetLexiconAssignmentRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LexiconAssignment>) responseObserver);
          break;
        case METHODID_LIST_LEXICON_ASSIGNMENTS:
          serviceImpl.listLexiconAssignments((io.github.panyam.agni.v1.webapi.ListLexiconAssignmentsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListLexiconAssignmentsResponse>) responseObserver);
          break;
        case METHODID_BATCH_GET_LEXICON_ASSIGNMENTS:
          serviceImpl.batchGetLexiconAssignments((io.github.panyam.agni.v1.webapi.BatchGetLexiconAssignmentsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetLexiconAssignmentsResponse>) responseObserver);
          break;
        case METHODID_CREATE_LEXICON_ASSIGNMENT:
          serviceImpl.createLexiconAssignment((io.github.panyam.agni.v1.webapi.CreateLexiconAssignmentRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LexiconAssignment>) responseObserver);
          break;
        case METHODID_UPDATE_LEXICON_ASSIGNMENT:
          serviceImpl.updateLexiconAssignment((io.github.panyam.agni.v1.webapi.UpdateLexiconAssignmentRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LexiconAssignment>) responseObserver);
          break;
        case METHODID_DELETE_LEXICON_ASSIGNMENT:
          serviceImpl.deleteLexiconAssignment((io.github.panyam.agni.v1.webapi.DeleteLexiconAssignmentRequest) request,
              (io.grpc.stub.StreamObserver<com.google.protobuf.Empty>) responseObserver);
          break;
        case METHODID_BATCH_UPDATE_LEXICON_ASSIGNMENTS:
          serviceImpl.batchUpdateLexiconAssignments((io.github.panyam.agni.v1.webapi.BatchUpdateLexiconAssignmentsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchUpdateLexiconAssignmentsResponse>) responseObserver);
          break;
        case METHODID_GET_LEXICON_KEY:
          serviceImpl.getLexiconKey((io.github.panyam.agni.v1.webapi.GetLexiconKeyRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LexiconKey>) responseObserver);
          break;
        case METHODID_LIST_LEXICON_KEYS:
          serviceImpl.listLexiconKeys((io.github.panyam.agni.v1.webapi.ListLexiconKeysRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListLexiconKeysResponse>) responseObserver);
          break;
        case METHODID_BATCH_GET_LEXICON_KEYS:
          serviceImpl.batchGetLexiconKeys((io.github.panyam.agni.v1.webapi.BatchGetLexiconKeysRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetLexiconKeysResponse>) responseObserver);
          break;
        case METHODID_CREATE_LEXICON_KEY:
          serviceImpl.createLexiconKey((io.github.panyam.agni.v1.webapi.CreateLexiconKeyRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LexiconKey>) responseObserver);
          break;
        case METHODID_UPDATE_LEXICON_KEY:
          serviceImpl.updateLexiconKey((io.github.panyam.agni.v1.webapi.UpdateLexiconKeyRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LexiconKey>) responseObserver);
          break;
        case METHODID_DELETE_LEXICON_KEY:
          serviceImpl.deleteLexiconKey((io.github.panyam.agni.v1.webapi.DeleteLexiconKeyRequest) request,
              (io.grpc.stub.StreamObserver<com.google.protobuf.Empty>) responseObserver);
          break;
        case METHODID_BATCH_UPDATE_LEXICON_KEYS:
          serviceImpl.batchUpdateLexiconKeys((io.github.panyam.agni.v1.webapi.BatchUpdateLexiconKeysRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchUpdateLexiconKeysResponse>) responseObserver);
          break;
        case METHODID_GET_EFFECTIVE_LEXICON:
          serviceImpl.getEffectiveLexicon((io.github.panyam.agni.v1.webapi.GetEffectiveLexiconRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.GetEffectiveLexiconResponse>) responseObserver);
          break;
        case METHODID_EXPLAIN_NET:
          serviceImpl.explainNet((io.github.panyam.agni.v1.webapi.ExplainNetRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ExplainNetResponse>) responseObserver);
          break;
        case METHODID_COMPARE_LEXICONS:
          serviceImpl.compareLexicons((io.github.panyam.agni.v1.webapi.CompareLexiconsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.CompareLexiconsResponse>) responseObserver);
          break;
        case METHODID_RENDER_CONVENTION:
          serviceImpl.renderConvention((io.github.panyam.agni.v1.webapi.RenderConventionRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RenderConventionResponse>) responseObserver);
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
          getCreateLexiconMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.CreateLexiconRequest,
              io.github.panyam.agni.v1.webapi.Lexicon>(
                service, METHODID_CREATE_LEXICON)))
        .addMethod(
          getGetLexiconMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetLexiconRequest,
              io.github.panyam.agni.v1.webapi.Lexicon>(
                service, METHODID_GET_LEXICON)))
        .addMethod(
          getListLexiconsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListLexiconsRequest,
              io.github.panyam.agni.v1.webapi.ListLexiconsResponse>(
                service, METHODID_LIST_LEXICONS)))
        .addMethod(
          getBatchGetLexiconsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.BatchGetLexiconsRequest,
              io.github.panyam.agni.v1.webapi.BatchGetLexiconsResponse>(
                service, METHODID_BATCH_GET_LEXICONS)))
        .addMethod(
          getUpdateLexiconMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.UpdateLexiconRequest,
              io.github.panyam.agni.v1.webapi.Lexicon>(
                service, METHODID_UPDATE_LEXICON)))
        .addMethod(
          getDeleteLexiconMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.DeleteLexiconRequest,
              com.google.protobuf.Empty>(
                service, METHODID_DELETE_LEXICON)))
        .addMethod(
          getResetDefaultLexiconMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ResetDefaultLexiconRequest,
              io.github.panyam.agni.v1.webapi.Lexicon>(
                service, METHODID_RESET_DEFAULT_LEXICON)))
        .addMethod(
          getGetLexiconAssignmentMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetLexiconAssignmentRequest,
              io.github.panyam.agni.v1.webapi.LexiconAssignment>(
                service, METHODID_GET_LEXICON_ASSIGNMENT)))
        .addMethod(
          getListLexiconAssignmentsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListLexiconAssignmentsRequest,
              io.github.panyam.agni.v1.webapi.ListLexiconAssignmentsResponse>(
                service, METHODID_LIST_LEXICON_ASSIGNMENTS)))
        .addMethod(
          getBatchGetLexiconAssignmentsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.BatchGetLexiconAssignmentsRequest,
              io.github.panyam.agni.v1.webapi.BatchGetLexiconAssignmentsResponse>(
                service, METHODID_BATCH_GET_LEXICON_ASSIGNMENTS)))
        .addMethod(
          getCreateLexiconAssignmentMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.CreateLexiconAssignmentRequest,
              io.github.panyam.agni.v1.webapi.LexiconAssignment>(
                service, METHODID_CREATE_LEXICON_ASSIGNMENT)))
        .addMethod(
          getUpdateLexiconAssignmentMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.UpdateLexiconAssignmentRequest,
              io.github.panyam.agni.v1.webapi.LexiconAssignment>(
                service, METHODID_UPDATE_LEXICON_ASSIGNMENT)))
        .addMethod(
          getDeleteLexiconAssignmentMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.DeleteLexiconAssignmentRequest,
              com.google.protobuf.Empty>(
                service, METHODID_DELETE_LEXICON_ASSIGNMENT)))
        .addMethod(
          getBatchUpdateLexiconAssignmentsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.BatchUpdateLexiconAssignmentsRequest,
              io.github.panyam.agni.v1.webapi.BatchUpdateLexiconAssignmentsResponse>(
                service, METHODID_BATCH_UPDATE_LEXICON_ASSIGNMENTS)))
        .addMethod(
          getGetLexiconKeyMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetLexiconKeyRequest,
              io.github.panyam.agni.v1.webapi.LexiconKey>(
                service, METHODID_GET_LEXICON_KEY)))
        .addMethod(
          getListLexiconKeysMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListLexiconKeysRequest,
              io.github.panyam.agni.v1.webapi.ListLexiconKeysResponse>(
                service, METHODID_LIST_LEXICON_KEYS)))
        .addMethod(
          getBatchGetLexiconKeysMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.BatchGetLexiconKeysRequest,
              io.github.panyam.agni.v1.webapi.BatchGetLexiconKeysResponse>(
                service, METHODID_BATCH_GET_LEXICON_KEYS)))
        .addMethod(
          getCreateLexiconKeyMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.CreateLexiconKeyRequest,
              io.github.panyam.agni.v1.webapi.LexiconKey>(
                service, METHODID_CREATE_LEXICON_KEY)))
        .addMethod(
          getUpdateLexiconKeyMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.UpdateLexiconKeyRequest,
              io.github.panyam.agni.v1.webapi.LexiconKey>(
                service, METHODID_UPDATE_LEXICON_KEY)))
        .addMethod(
          getDeleteLexiconKeyMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.DeleteLexiconKeyRequest,
              com.google.protobuf.Empty>(
                service, METHODID_DELETE_LEXICON_KEY)))
        .addMethod(
          getBatchUpdateLexiconKeysMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.BatchUpdateLexiconKeysRequest,
              io.github.panyam.agni.v1.webapi.BatchUpdateLexiconKeysResponse>(
                service, METHODID_BATCH_UPDATE_LEXICON_KEYS)))
        .addMethod(
          getGetEffectiveLexiconMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetEffectiveLexiconRequest,
              io.github.panyam.agni.v1.webapi.GetEffectiveLexiconResponse>(
                service, METHODID_GET_EFFECTIVE_LEXICON)))
        .addMethod(
          getExplainNetMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ExplainNetRequest,
              io.github.panyam.agni.v1.webapi.ExplainNetResponse>(
                service, METHODID_EXPLAIN_NET)))
        .addMethod(
          getCompareLexiconsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.CompareLexiconsRequest,
              io.github.panyam.agni.v1.webapi.CompareLexiconsResponse>(
                service, METHODID_COMPARE_LEXICONS)))
        .addMethod(
          getRenderConventionMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.RenderConventionRequest,
              io.github.panyam.agni.v1.webapi.RenderConventionResponse>(
                service, METHODID_RENDER_CONVENTION)))
        .build();
  }

  private static abstract class LexiconServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoFileDescriptorSupplier, io.grpc.protobuf.ProtoServiceDescriptorSupplier {
    LexiconServiceBaseDescriptorSupplier() {}

    @java.lang.Override
    public com.google.protobuf.Descriptors.FileDescriptor getFileDescriptor() {
      return io.github.panyam.agni.v1.webapi.LexiconProto.getDescriptor();
    }

    @java.lang.Override
    public com.google.protobuf.Descriptors.ServiceDescriptor getServiceDescriptor() {
      return getFileDescriptor().findServiceByName("LexiconService");
    }
  }

  private static final class LexiconServiceFileDescriptorSupplier
      extends LexiconServiceBaseDescriptorSupplier {
    LexiconServiceFileDescriptorSupplier() {}
  }

  private static final class LexiconServiceMethodDescriptorSupplier
      extends LexiconServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoMethodDescriptorSupplier {
    private final java.lang.String methodName;

    LexiconServiceMethodDescriptorSupplier(java.lang.String methodName) {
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
      synchronized (LexiconServiceGrpc.class) {
        result = serviceDescriptor;
        if (result == null) {
          serviceDescriptor = result = io.grpc.ServiceDescriptor.newBuilder(SERVICE_NAME)
              .setSchemaDescriptor(new LexiconServiceFileDescriptorSupplier())
              .addMethod(getCreateLexiconMethod())
              .addMethod(getGetLexiconMethod())
              .addMethod(getListLexiconsMethod())
              .addMethod(getBatchGetLexiconsMethod())
              .addMethod(getUpdateLexiconMethod())
              .addMethod(getDeleteLexiconMethod())
              .addMethod(getResetDefaultLexiconMethod())
              .addMethod(getGetLexiconAssignmentMethod())
              .addMethod(getListLexiconAssignmentsMethod())
              .addMethod(getBatchGetLexiconAssignmentsMethod())
              .addMethod(getCreateLexiconAssignmentMethod())
              .addMethod(getUpdateLexiconAssignmentMethod())
              .addMethod(getDeleteLexiconAssignmentMethod())
              .addMethod(getBatchUpdateLexiconAssignmentsMethod())
              .addMethod(getGetLexiconKeyMethod())
              .addMethod(getListLexiconKeysMethod())
              .addMethod(getBatchGetLexiconKeysMethod())
              .addMethod(getCreateLexiconKeyMethod())
              .addMethod(getUpdateLexiconKeyMethod())
              .addMethod(getDeleteLexiconKeyMethod())
              .addMethod(getBatchUpdateLexiconKeysMethod())
              .addMethod(getGetEffectiveLexiconMethod())
              .addMethod(getExplainNetMethod())
              .addMethod(getCompareLexiconsMethod())
              .addMethod(getRenderConventionMethod())
              .build();
        }
      }
    }
    return result;
  }
}
