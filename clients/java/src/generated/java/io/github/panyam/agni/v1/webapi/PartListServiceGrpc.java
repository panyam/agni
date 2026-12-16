package io.github.panyam.agni.v1.webapi;

import static io.grpc.MethodDescriptor.generateFullMethodName;

/**
 * <pre>
 * PartListService keeps "partLists/{list}" and its parts.
 * </pre>
 */
@io.grpc.stub.annotations.GrpcGenerated
public final class PartListServiceGrpc {

  private PartListServiceGrpc() {}

  public static final java.lang.String SERVICE_NAME = "agni.v1.webapi.PartListService";

  // Static method descriptors that strictly reflect the proto.
  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreatePartListRequest,
      io.github.panyam.agni.v1.webapi.PartList> getCreatePartListMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "CreatePartList",
      requestType = io.github.panyam.agni.v1.webapi.CreatePartListRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.PartList.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreatePartListRequest,
      io.github.panyam.agni.v1.webapi.PartList> getCreatePartListMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreatePartListRequest, io.github.panyam.agni.v1.webapi.PartList> getCreatePartListMethod;
    if ((getCreatePartListMethod = PartListServiceGrpc.getCreatePartListMethod) == null) {
      synchronized (PartListServiceGrpc.class) {
        if ((getCreatePartListMethod = PartListServiceGrpc.getCreatePartListMethod) == null) {
          PartListServiceGrpc.getCreatePartListMethod = getCreatePartListMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.CreatePartListRequest, io.github.panyam.agni.v1.webapi.PartList>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "CreatePartList"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.CreatePartListRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.PartList.getDefaultInstance()))
              .setSchemaDescriptor(new PartListServiceMethodDescriptorSupplier("CreatePartList"))
              .build();
        }
      }
    }
    return getCreatePartListMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetPartListRequest,
      io.github.panyam.agni.v1.webapi.PartList> getGetPartListMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetPartList",
      requestType = io.github.panyam.agni.v1.webapi.GetPartListRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.PartList.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetPartListRequest,
      io.github.panyam.agni.v1.webapi.PartList> getGetPartListMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetPartListRequest, io.github.panyam.agni.v1.webapi.PartList> getGetPartListMethod;
    if ((getGetPartListMethod = PartListServiceGrpc.getGetPartListMethod) == null) {
      synchronized (PartListServiceGrpc.class) {
        if ((getGetPartListMethod = PartListServiceGrpc.getGetPartListMethod) == null) {
          PartListServiceGrpc.getGetPartListMethod = getGetPartListMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetPartListRequest, io.github.panyam.agni.v1.webapi.PartList>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetPartList"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetPartListRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.PartList.getDefaultInstance()))
              .setSchemaDescriptor(new PartListServiceMethodDescriptorSupplier("GetPartList"))
              .build();
        }
      }
    }
    return getGetPartListMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListPartListsRequest,
      io.github.panyam.agni.v1.webapi.ListPartListsResponse> getListPartListsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListPartLists",
      requestType = io.github.panyam.agni.v1.webapi.ListPartListsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListPartListsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListPartListsRequest,
      io.github.panyam.agni.v1.webapi.ListPartListsResponse> getListPartListsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListPartListsRequest, io.github.panyam.agni.v1.webapi.ListPartListsResponse> getListPartListsMethod;
    if ((getListPartListsMethod = PartListServiceGrpc.getListPartListsMethod) == null) {
      synchronized (PartListServiceGrpc.class) {
        if ((getListPartListsMethod = PartListServiceGrpc.getListPartListsMethod) == null) {
          PartListServiceGrpc.getListPartListsMethod = getListPartListsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListPartListsRequest, io.github.panyam.agni.v1.webapi.ListPartListsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListPartLists"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListPartListsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListPartListsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new PartListServiceMethodDescriptorSupplier("ListPartLists"))
              .build();
        }
      }
    }
    return getListPartListsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetPartListsRequest,
      io.github.panyam.agni.v1.webapi.BatchGetPartListsResponse> getBatchGetPartListsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "BatchGetPartLists",
      requestType = io.github.panyam.agni.v1.webapi.BatchGetPartListsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.BatchGetPartListsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetPartListsRequest,
      io.github.panyam.agni.v1.webapi.BatchGetPartListsResponse> getBatchGetPartListsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetPartListsRequest, io.github.panyam.agni.v1.webapi.BatchGetPartListsResponse> getBatchGetPartListsMethod;
    if ((getBatchGetPartListsMethod = PartListServiceGrpc.getBatchGetPartListsMethod) == null) {
      synchronized (PartListServiceGrpc.class) {
        if ((getBatchGetPartListsMethod = PartListServiceGrpc.getBatchGetPartListsMethod) == null) {
          PartListServiceGrpc.getBatchGetPartListsMethod = getBatchGetPartListsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.BatchGetPartListsRequest, io.github.panyam.agni.v1.webapi.BatchGetPartListsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "BatchGetPartLists"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchGetPartListsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchGetPartListsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new PartListServiceMethodDescriptorSupplier("BatchGetPartLists"))
              .build();
        }
      }
    }
    return getBatchGetPartListsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeletePartListRequest,
      com.google.protobuf.Empty> getDeletePartListMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "DeletePartList",
      requestType = io.github.panyam.agni.v1.webapi.DeletePartListRequest.class,
      responseType = com.google.protobuf.Empty.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeletePartListRequest,
      com.google.protobuf.Empty> getDeletePartListMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeletePartListRequest, com.google.protobuf.Empty> getDeletePartListMethod;
    if ((getDeletePartListMethod = PartListServiceGrpc.getDeletePartListMethod) == null) {
      synchronized (PartListServiceGrpc.class) {
        if ((getDeletePartListMethod = PartListServiceGrpc.getDeletePartListMethod) == null) {
          PartListServiceGrpc.getDeletePartListMethod = getDeletePartListMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.DeletePartListRequest, com.google.protobuf.Empty>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "DeletePartList"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.DeletePartListRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  com.google.protobuf.Empty.getDefaultInstance()))
              .setSchemaDescriptor(new PartListServiceMethodDescriptorSupplier("DeletePartList"))
              .build();
        }
      }
    }
    return getDeletePartListMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetApprovedPartRequest,
      io.github.panyam.agni.v1.webapi.ApprovedPart> getGetApprovedPartMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetApprovedPart",
      requestType = io.github.panyam.agni.v1.webapi.GetApprovedPartRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ApprovedPart.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetApprovedPartRequest,
      io.github.panyam.agni.v1.webapi.ApprovedPart> getGetApprovedPartMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetApprovedPartRequest, io.github.panyam.agni.v1.webapi.ApprovedPart> getGetApprovedPartMethod;
    if ((getGetApprovedPartMethod = PartListServiceGrpc.getGetApprovedPartMethod) == null) {
      synchronized (PartListServiceGrpc.class) {
        if ((getGetApprovedPartMethod = PartListServiceGrpc.getGetApprovedPartMethod) == null) {
          PartListServiceGrpc.getGetApprovedPartMethod = getGetApprovedPartMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetApprovedPartRequest, io.github.panyam.agni.v1.webapi.ApprovedPart>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetApprovedPart"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetApprovedPartRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ApprovedPart.getDefaultInstance()))
              .setSchemaDescriptor(new PartListServiceMethodDescriptorSupplier("GetApprovedPart"))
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
    if ((getListApprovedPartsMethod = PartListServiceGrpc.getListApprovedPartsMethod) == null) {
      synchronized (PartListServiceGrpc.class) {
        if ((getListApprovedPartsMethod = PartListServiceGrpc.getListApprovedPartsMethod) == null) {
          PartListServiceGrpc.getListApprovedPartsMethod = getListApprovedPartsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListApprovedPartsRequest, io.github.panyam.agni.v1.webapi.ListApprovedPartsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListApprovedParts"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListApprovedPartsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListApprovedPartsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new PartListServiceMethodDescriptorSupplier("ListApprovedParts"))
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
    if ((getBatchGetApprovedPartsMethod = PartListServiceGrpc.getBatchGetApprovedPartsMethod) == null) {
      synchronized (PartListServiceGrpc.class) {
        if ((getBatchGetApprovedPartsMethod = PartListServiceGrpc.getBatchGetApprovedPartsMethod) == null) {
          PartListServiceGrpc.getBatchGetApprovedPartsMethod = getBatchGetApprovedPartsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsRequest, io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "BatchGetApprovedParts"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new PartListServiceMethodDescriptorSupplier("BatchGetApprovedParts"))
              .build();
        }
      }
    }
    return getBatchGetApprovedPartsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateApprovedPartRequest,
      io.github.panyam.agni.v1.webapi.ApprovedPart> getCreateApprovedPartMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "CreateApprovedPart",
      requestType = io.github.panyam.agni.v1.webapi.CreateApprovedPartRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ApprovedPart.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateApprovedPartRequest,
      io.github.panyam.agni.v1.webapi.ApprovedPart> getCreateApprovedPartMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateApprovedPartRequest, io.github.panyam.agni.v1.webapi.ApprovedPart> getCreateApprovedPartMethod;
    if ((getCreateApprovedPartMethod = PartListServiceGrpc.getCreateApprovedPartMethod) == null) {
      synchronized (PartListServiceGrpc.class) {
        if ((getCreateApprovedPartMethod = PartListServiceGrpc.getCreateApprovedPartMethod) == null) {
          PartListServiceGrpc.getCreateApprovedPartMethod = getCreateApprovedPartMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.CreateApprovedPartRequest, io.github.panyam.agni.v1.webapi.ApprovedPart>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "CreateApprovedPart"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.CreateApprovedPartRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ApprovedPart.getDefaultInstance()))
              .setSchemaDescriptor(new PartListServiceMethodDescriptorSupplier("CreateApprovedPart"))
              .build();
        }
      }
    }
    return getCreateApprovedPartMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateApprovedPartRequest,
      io.github.panyam.agni.v1.webapi.ApprovedPart> getUpdateApprovedPartMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "UpdateApprovedPart",
      requestType = io.github.panyam.agni.v1.webapi.UpdateApprovedPartRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ApprovedPart.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateApprovedPartRequest,
      io.github.panyam.agni.v1.webapi.ApprovedPart> getUpdateApprovedPartMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateApprovedPartRequest, io.github.panyam.agni.v1.webapi.ApprovedPart> getUpdateApprovedPartMethod;
    if ((getUpdateApprovedPartMethod = PartListServiceGrpc.getUpdateApprovedPartMethod) == null) {
      synchronized (PartListServiceGrpc.class) {
        if ((getUpdateApprovedPartMethod = PartListServiceGrpc.getUpdateApprovedPartMethod) == null) {
          PartListServiceGrpc.getUpdateApprovedPartMethod = getUpdateApprovedPartMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.UpdateApprovedPartRequest, io.github.panyam.agni.v1.webapi.ApprovedPart>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "UpdateApprovedPart"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.UpdateApprovedPartRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ApprovedPart.getDefaultInstance()))
              .setSchemaDescriptor(new PartListServiceMethodDescriptorSupplier("UpdateApprovedPart"))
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
    if ((getDeleteApprovedPartMethod = PartListServiceGrpc.getDeleteApprovedPartMethod) == null) {
      synchronized (PartListServiceGrpc.class) {
        if ((getDeleteApprovedPartMethod = PartListServiceGrpc.getDeleteApprovedPartMethod) == null) {
          PartListServiceGrpc.getDeleteApprovedPartMethod = getDeleteApprovedPartMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.DeleteApprovedPartRequest, com.google.protobuf.Empty>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "DeleteApprovedPart"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.DeleteApprovedPartRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  com.google.protobuf.Empty.getDefaultInstance()))
              .setSchemaDescriptor(new PartListServiceMethodDescriptorSupplier("DeleteApprovedPart"))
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
    if ((getBatchUpdateApprovedPartsMethod = PartListServiceGrpc.getBatchUpdateApprovedPartsMethod) == null) {
      synchronized (PartListServiceGrpc.class) {
        if ((getBatchUpdateApprovedPartsMethod = PartListServiceGrpc.getBatchUpdateApprovedPartsMethod) == null) {
          PartListServiceGrpc.getBatchUpdateApprovedPartsMethod = getBatchUpdateApprovedPartsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsRequest, io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "BatchUpdateApprovedParts"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new PartListServiceMethodDescriptorSupplier("BatchUpdateApprovedParts"))
              .build();
        }
      }
    }
    return getBatchUpdateApprovedPartsMethod;
  }

  /**
   * Creates a new async stub that supports all call types for the service
   */
  public static PartListServiceStub newStub(io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<PartListServiceStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<PartListServiceStub>() {
        @java.lang.Override
        public PartListServiceStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new PartListServiceStub(channel, callOptions);
        }
      };
    return PartListServiceStub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports all types of calls on the service
   */
  public static PartListServiceBlockingV2Stub newBlockingV2Stub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<PartListServiceBlockingV2Stub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<PartListServiceBlockingV2Stub>() {
        @java.lang.Override
        public PartListServiceBlockingV2Stub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new PartListServiceBlockingV2Stub(channel, callOptions);
        }
      };
    return PartListServiceBlockingV2Stub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports unary and streaming output calls on the service
   */
  public static PartListServiceBlockingStub newBlockingStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<PartListServiceBlockingStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<PartListServiceBlockingStub>() {
        @java.lang.Override
        public PartListServiceBlockingStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new PartListServiceBlockingStub(channel, callOptions);
        }
      };
    return PartListServiceBlockingStub.newStub(factory, channel);
  }

  /**
   * Creates a new ListenableFuture-style stub that supports unary calls on the service
   */
  public static PartListServiceFutureStub newFutureStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<PartListServiceFutureStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<PartListServiceFutureStub>() {
        @java.lang.Override
        public PartListServiceFutureStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new PartListServiceFutureStub(channel, callOptions);
        }
      };
    return PartListServiceFutureStub.newStub(factory, channel);
  }

  /**
   * <pre>
   * PartListService keeps "partLists/{list}" and its parts.
   * </pre>
   */
  public interface AsyncService {

    /**
     * <pre>
     * CreatePartList keeps a new list, with parts as its first parts. An id the server holds is
     * ALREADY_EXISTS.
     * </pre>
     */
    default void createPartList(io.github.panyam.agni.v1.webapi.CreatePartListRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.PartList> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getCreatePartListMethod(), responseObserver);
    }

    /**
     * <pre>
     * GetPartList returns one list.
     * </pre>
     */
    default void getPartList(io.github.panyam.agni.v1.webapi.GetPartListRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.PartList> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetPartListMethod(), responseObserver);
    }

    /**
     * <pre>
     * ListPartLists lists the server's lists by name.
     * </pre>
     */
    default void listPartLists(io.github.panyam.agni.v1.webapi.ListPartListsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListPartListsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListPartListsMethod(), responseObserver);
    }

    /**
     * <pre>
     * BatchGetPartLists returns the lists names lists, in that order. One the server lacks fails the
     * batch with NOT_FOUND.
     * </pre>
     */
    default void batchGetPartLists(io.github.panyam.agni.v1.webapi.BatchGetPartListsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetPartListsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getBatchGetPartListsMethod(), responseObserver);
    }

    /**
     * <pre>
     * DeletePartList removes a list and its drafts.
     * </pre>
     */
    default void deletePartList(io.github.panyam.agni.v1.webapi.DeletePartListRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getDeletePartListMethod(), responseObserver);
    }

    /**
     * <pre>
     * A list's parts. One the list lacks is NOT_FOUND, and a create of one it has is ALREADY_EXISTS. A
     * part number two parts share is INVALID_ARGUMENT. An update writes the fields update_mask names,
     * keeping the part's place, and allow_missing adds a missing one at the end. A batch applies in
     * order to one draft, whole or not at all.
     * </pre>
     */
    default void getApprovedPart(io.github.panyam.agni.v1.webapi.GetApprovedPartRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ApprovedPart> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetApprovedPartMethod(), responseObserver);
    }

    /**
     */
    default void listApprovedParts(io.github.panyam.agni.v1.webapi.ListApprovedPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListApprovedPartsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListApprovedPartsMethod(), responseObserver);
    }

    /**
     */
    default void batchGetApprovedParts(io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getBatchGetApprovedPartsMethod(), responseObserver);
    }

    /**
     */
    default void createApprovedPart(io.github.panyam.agni.v1.webapi.CreateApprovedPartRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ApprovedPart> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getCreateApprovedPartMethod(), responseObserver);
    }

    /**
     */
    default void updateApprovedPart(io.github.panyam.agni.v1.webapi.UpdateApprovedPartRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ApprovedPart> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getUpdateApprovedPartMethod(), responseObserver);
    }

    /**
     */
    default void deleteApprovedPart(io.github.panyam.agni.v1.webapi.DeleteApprovedPartRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getDeleteApprovedPartMethod(), responseObserver);
    }

    /**
     */
    default void batchUpdateApprovedParts(io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getBatchUpdateApprovedPartsMethod(), responseObserver);
    }
  }

  /**
   * Base class for the server implementation of the service PartListService.
   * <pre>
   * PartListService keeps "partLists/{list}" and its parts.
   * </pre>
   */
  public static abstract class PartListServiceImplBase
      implements io.grpc.BindableService, AsyncService {

    @java.lang.Override public final io.grpc.ServerServiceDefinition bindService() {
      return PartListServiceGrpc.bindService(this);
    }
  }

  /**
   * A stub to allow clients to do asynchronous rpc calls to service PartListService.
   * <pre>
   * PartListService keeps "partLists/{list}" and its parts.
   * </pre>
   */
  public static final class PartListServiceStub
      extends io.grpc.stub.AbstractAsyncStub<PartListServiceStub> {
    private PartListServiceStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected PartListServiceStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new PartListServiceStub(channel, callOptions);
    }

    /**
     * <pre>
     * CreatePartList keeps a new list, with parts as its first parts. An id the server holds is
     * ALREADY_EXISTS.
     * </pre>
     */
    public void createPartList(io.github.panyam.agni.v1.webapi.CreatePartListRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.PartList> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getCreatePartListMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * GetPartList returns one list.
     * </pre>
     */
    public void getPartList(io.github.panyam.agni.v1.webapi.GetPartListRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.PartList> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetPartListMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ListPartLists lists the server's lists by name.
     * </pre>
     */
    public void listPartLists(io.github.panyam.agni.v1.webapi.ListPartListsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListPartListsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListPartListsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * BatchGetPartLists returns the lists names lists, in that order. One the server lacks fails the
     * batch with NOT_FOUND.
     * </pre>
     */
    public void batchGetPartLists(io.github.panyam.agni.v1.webapi.BatchGetPartListsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetPartListsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getBatchGetPartListsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * DeletePartList removes a list and its drafts.
     * </pre>
     */
    public void deletePartList(io.github.panyam.agni.v1.webapi.DeletePartListRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getDeletePartListMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * A list's parts. One the list lacks is NOT_FOUND, and a create of one it has is ALREADY_EXISTS. A
     * part number two parts share is INVALID_ARGUMENT. An update writes the fields update_mask names,
     * keeping the part's place, and allow_missing adds a missing one at the end. A batch applies in
     * order to one draft, whole or not at all.
     * </pre>
     */
    public void getApprovedPart(io.github.panyam.agni.v1.webapi.GetApprovedPartRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ApprovedPart> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetApprovedPartMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void listApprovedParts(io.github.panyam.agni.v1.webapi.ListApprovedPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListApprovedPartsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListApprovedPartsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void batchGetApprovedParts(io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getBatchGetApprovedPartsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void createApprovedPart(io.github.panyam.agni.v1.webapi.CreateApprovedPartRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ApprovedPart> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getCreateApprovedPartMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void updateApprovedPart(io.github.panyam.agni.v1.webapi.UpdateApprovedPartRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ApprovedPart> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getUpdateApprovedPartMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void deleteApprovedPart(io.github.panyam.agni.v1.webapi.DeleteApprovedPartRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getDeleteApprovedPartMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void batchUpdateApprovedParts(io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getBatchUpdateApprovedPartsMethod(), getCallOptions()), request, responseObserver);
    }
  }

  /**
   * A stub to allow clients to do synchronous rpc calls to service PartListService.
   * <pre>
   * PartListService keeps "partLists/{list}" and its parts.
   * </pre>
   */
  public static final class PartListServiceBlockingV2Stub
      extends io.grpc.stub.AbstractBlockingStub<PartListServiceBlockingV2Stub> {
    private PartListServiceBlockingV2Stub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected PartListServiceBlockingV2Stub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new PartListServiceBlockingV2Stub(channel, callOptions);
    }

    /**
     * <pre>
     * CreatePartList keeps a new list, with parts as its first parts. An id the server holds is
     * ALREADY_EXISTS.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.PartList createPartList(io.github.panyam.agni.v1.webapi.CreatePartListRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getCreatePartListMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetPartList returns one list.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.PartList getPartList(io.github.panyam.agni.v1.webapi.GetPartListRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetPartListMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListPartLists lists the server's lists by name.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListPartListsResponse listPartLists(io.github.panyam.agni.v1.webapi.ListPartListsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListPartListsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchGetPartLists returns the lists names lists, in that order. One the server lacks fails the
     * batch with NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchGetPartListsResponse batchGetPartLists(io.github.panyam.agni.v1.webapi.BatchGetPartListsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getBatchGetPartListsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeletePartList removes a list and its drafts.
     * </pre>
     */
    public com.google.protobuf.Empty deletePartList(io.github.panyam.agni.v1.webapi.DeletePartListRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getDeletePartListMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * A list's parts. One the list lacks is NOT_FOUND, and a create of one it has is ALREADY_EXISTS. A
     * part number two parts share is INVALID_ARGUMENT. An update writes the fields update_mask names,
     * keeping the part's place, and allow_missing adds a missing one at the end. A batch applies in
     * order to one draft, whole or not at all.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ApprovedPart getApprovedPart(io.github.panyam.agni.v1.webapi.GetApprovedPartRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetApprovedPartMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ListApprovedPartsResponse listApprovedParts(io.github.panyam.agni.v1.webapi.ListApprovedPartsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListApprovedPartsMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsResponse batchGetApprovedParts(io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getBatchGetApprovedPartsMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ApprovedPart createApprovedPart(io.github.panyam.agni.v1.webapi.CreateApprovedPartRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getCreateApprovedPartMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ApprovedPart updateApprovedPart(io.github.panyam.agni.v1.webapi.UpdateApprovedPartRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getUpdateApprovedPartMethod(), getCallOptions(), request);
    }

    /**
     */
    public com.google.protobuf.Empty deleteApprovedPart(io.github.panyam.agni.v1.webapi.DeleteApprovedPartRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getDeleteApprovedPartMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsResponse batchUpdateApprovedParts(io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getBatchUpdateApprovedPartsMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do limited synchronous rpc calls to service PartListService.
   * <pre>
   * PartListService keeps "partLists/{list}" and its parts.
   * </pre>
   */
  public static final class PartListServiceBlockingStub
      extends io.grpc.stub.AbstractBlockingStub<PartListServiceBlockingStub> {
    private PartListServiceBlockingStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected PartListServiceBlockingStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new PartListServiceBlockingStub(channel, callOptions);
    }

    /**
     * <pre>
     * CreatePartList keeps a new list, with parts as its first parts. An id the server holds is
     * ALREADY_EXISTS.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.PartList createPartList(io.github.panyam.agni.v1.webapi.CreatePartListRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getCreatePartListMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetPartList returns one list.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.PartList getPartList(io.github.panyam.agni.v1.webapi.GetPartListRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetPartListMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListPartLists lists the server's lists by name.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListPartListsResponse listPartLists(io.github.panyam.agni.v1.webapi.ListPartListsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListPartListsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchGetPartLists returns the lists names lists, in that order. One the server lacks fails the
     * batch with NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchGetPartListsResponse batchGetPartLists(io.github.panyam.agni.v1.webapi.BatchGetPartListsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getBatchGetPartListsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeletePartList removes a list and its drafts.
     * </pre>
     */
    public com.google.protobuf.Empty deletePartList(io.github.panyam.agni.v1.webapi.DeletePartListRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getDeletePartListMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * A list's parts. One the list lacks is NOT_FOUND, and a create of one it has is ALREADY_EXISTS. A
     * part number two parts share is INVALID_ARGUMENT. An update writes the fields update_mask names,
     * keeping the part's place, and allow_missing adds a missing one at the end. A batch applies in
     * order to one draft, whole or not at all.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ApprovedPart getApprovedPart(io.github.panyam.agni.v1.webapi.GetApprovedPartRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetApprovedPartMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ListApprovedPartsResponse listApprovedParts(io.github.panyam.agni.v1.webapi.ListApprovedPartsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListApprovedPartsMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsResponse batchGetApprovedParts(io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getBatchGetApprovedPartsMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ApprovedPart createApprovedPart(io.github.panyam.agni.v1.webapi.CreateApprovedPartRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getCreateApprovedPartMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ApprovedPart updateApprovedPart(io.github.panyam.agni.v1.webapi.UpdateApprovedPartRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getUpdateApprovedPartMethod(), getCallOptions(), request);
    }

    /**
     */
    public com.google.protobuf.Empty deleteApprovedPart(io.github.panyam.agni.v1.webapi.DeleteApprovedPartRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getDeleteApprovedPartMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsResponse batchUpdateApprovedParts(io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getBatchUpdateApprovedPartsMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do ListenableFuture-style rpc calls to service PartListService.
   * <pre>
   * PartListService keeps "partLists/{list}" and its parts.
   * </pre>
   */
  public static final class PartListServiceFutureStub
      extends io.grpc.stub.AbstractFutureStub<PartListServiceFutureStub> {
    private PartListServiceFutureStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected PartListServiceFutureStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new PartListServiceFutureStub(channel, callOptions);
    }

    /**
     * <pre>
     * CreatePartList keeps a new list, with parts as its first parts. An id the server holds is
     * ALREADY_EXISTS.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.PartList> createPartList(
        io.github.panyam.agni.v1.webapi.CreatePartListRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getCreatePartListMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * GetPartList returns one list.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.PartList> getPartList(
        io.github.panyam.agni.v1.webapi.GetPartListRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetPartListMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ListPartLists lists the server's lists by name.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListPartListsResponse> listPartLists(
        io.github.panyam.agni.v1.webapi.ListPartListsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListPartListsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * BatchGetPartLists returns the lists names lists, in that order. One the server lacks fails the
     * batch with NOT_FOUND.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.BatchGetPartListsResponse> batchGetPartLists(
        io.github.panyam.agni.v1.webapi.BatchGetPartListsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getBatchGetPartListsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * DeletePartList removes a list and its drafts.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<com.google.protobuf.Empty> deletePartList(
        io.github.panyam.agni.v1.webapi.DeletePartListRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getDeletePartListMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * A list's parts. One the list lacks is NOT_FOUND, and a create of one it has is ALREADY_EXISTS. A
     * part number two parts share is INVALID_ARGUMENT. An update writes the fields update_mask names,
     * keeping the part's place, and allow_missing adds a missing one at the end. A batch applies in
     * order to one draft, whole or not at all.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ApprovedPart> getApprovedPart(
        io.github.panyam.agni.v1.webapi.GetApprovedPartRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetApprovedPartMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListApprovedPartsResponse> listApprovedParts(
        io.github.panyam.agni.v1.webapi.ListApprovedPartsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListApprovedPartsMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsResponse> batchGetApprovedParts(
        io.github.panyam.agni.v1.webapi.BatchGetApprovedPartsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getBatchGetApprovedPartsMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ApprovedPart> createApprovedPart(
        io.github.panyam.agni.v1.webapi.CreateApprovedPartRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getCreateApprovedPartMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ApprovedPart> updateApprovedPart(
        io.github.panyam.agni.v1.webapi.UpdateApprovedPartRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getUpdateApprovedPartMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<com.google.protobuf.Empty> deleteApprovedPart(
        io.github.panyam.agni.v1.webapi.DeleteApprovedPartRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getDeleteApprovedPartMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsResponse> batchUpdateApprovedParts(
        io.github.panyam.agni.v1.webapi.BatchUpdateApprovedPartsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getBatchUpdateApprovedPartsMethod(), getCallOptions()), request);
    }
  }

  private static final int METHODID_CREATE_PART_LIST = 0;
  private static final int METHODID_GET_PART_LIST = 1;
  private static final int METHODID_LIST_PART_LISTS = 2;
  private static final int METHODID_BATCH_GET_PART_LISTS = 3;
  private static final int METHODID_DELETE_PART_LIST = 4;
  private static final int METHODID_GET_APPROVED_PART = 5;
  private static final int METHODID_LIST_APPROVED_PARTS = 6;
  private static final int METHODID_BATCH_GET_APPROVED_PARTS = 7;
  private static final int METHODID_CREATE_APPROVED_PART = 8;
  private static final int METHODID_UPDATE_APPROVED_PART = 9;
  private static final int METHODID_DELETE_APPROVED_PART = 10;
  private static final int METHODID_BATCH_UPDATE_APPROVED_PARTS = 11;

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
        case METHODID_CREATE_PART_LIST:
          serviceImpl.createPartList((io.github.panyam.agni.v1.webapi.CreatePartListRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.PartList>) responseObserver);
          break;
        case METHODID_GET_PART_LIST:
          serviceImpl.getPartList((io.github.panyam.agni.v1.webapi.GetPartListRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.PartList>) responseObserver);
          break;
        case METHODID_LIST_PART_LISTS:
          serviceImpl.listPartLists((io.github.panyam.agni.v1.webapi.ListPartListsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListPartListsResponse>) responseObserver);
          break;
        case METHODID_BATCH_GET_PART_LISTS:
          serviceImpl.batchGetPartLists((io.github.panyam.agni.v1.webapi.BatchGetPartListsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetPartListsResponse>) responseObserver);
          break;
        case METHODID_DELETE_PART_LIST:
          serviceImpl.deletePartList((io.github.panyam.agni.v1.webapi.DeletePartListRequest) request,
              (io.grpc.stub.StreamObserver<com.google.protobuf.Empty>) responseObserver);
          break;
        case METHODID_GET_APPROVED_PART:
          serviceImpl.getApprovedPart((io.github.panyam.agni.v1.webapi.GetApprovedPartRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ApprovedPart>) responseObserver);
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
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ApprovedPart>) responseObserver);
          break;
        case METHODID_UPDATE_APPROVED_PART:
          serviceImpl.updateApprovedPart((io.github.panyam.agni.v1.webapi.UpdateApprovedPartRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ApprovedPart>) responseObserver);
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
          getCreatePartListMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.CreatePartListRequest,
              io.github.panyam.agni.v1.webapi.PartList>(
                service, METHODID_CREATE_PART_LIST)))
        .addMethod(
          getGetPartListMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetPartListRequest,
              io.github.panyam.agni.v1.webapi.PartList>(
                service, METHODID_GET_PART_LIST)))
        .addMethod(
          getListPartListsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListPartListsRequest,
              io.github.panyam.agni.v1.webapi.ListPartListsResponse>(
                service, METHODID_LIST_PART_LISTS)))
        .addMethod(
          getBatchGetPartListsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.BatchGetPartListsRequest,
              io.github.panyam.agni.v1.webapi.BatchGetPartListsResponse>(
                service, METHODID_BATCH_GET_PART_LISTS)))
        .addMethod(
          getDeletePartListMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.DeletePartListRequest,
              com.google.protobuf.Empty>(
                service, METHODID_DELETE_PART_LIST)))
        .addMethod(
          getGetApprovedPartMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetApprovedPartRequest,
              io.github.panyam.agni.v1.webapi.ApprovedPart>(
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
              io.github.panyam.agni.v1.webapi.ApprovedPart>(
                service, METHODID_CREATE_APPROVED_PART)))
        .addMethod(
          getUpdateApprovedPartMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.UpdateApprovedPartRequest,
              io.github.panyam.agni.v1.webapi.ApprovedPart>(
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

  private static abstract class PartListServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoFileDescriptorSupplier, io.grpc.protobuf.ProtoServiceDescriptorSupplier {
    PartListServiceBaseDescriptorSupplier() {}

    @java.lang.Override
    public com.google.protobuf.Descriptors.FileDescriptor getFileDescriptor() {
      return io.github.panyam.agni.v1.webapi.PartListsProto.getDescriptor();
    }

    @java.lang.Override
    public com.google.protobuf.Descriptors.ServiceDescriptor getServiceDescriptor() {
      return getFileDescriptor().findServiceByName("PartListService");
    }
  }

  private static final class PartListServiceFileDescriptorSupplier
      extends PartListServiceBaseDescriptorSupplier {
    PartListServiceFileDescriptorSupplier() {}
  }

  private static final class PartListServiceMethodDescriptorSupplier
      extends PartListServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoMethodDescriptorSupplier {
    private final java.lang.String methodName;

    PartListServiceMethodDescriptorSupplier(java.lang.String methodName) {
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
      synchronized (PartListServiceGrpc.class) {
        result = serviceDescriptor;
        if (result == null) {
          serviceDescriptor = result = io.grpc.ServiceDescriptor.newBuilder(SERVICE_NAME)
              .setSchemaDescriptor(new PartListServiceFileDescriptorSupplier())
              .addMethod(getCreatePartListMethod())
              .addMethod(getGetPartListMethod())
              .addMethod(getListPartListsMethod())
              .addMethod(getBatchGetPartListsMethod())
              .addMethod(getDeletePartListMethod())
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
