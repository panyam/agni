package io.github.panyam.agni.v1.webapi;

import static io.grpc.MethodDescriptor.generateFullMethodName;

/**
 * <pre>
 * This file defines DesignService, which keeps the designs a server holds (agni issues 1694, 1696).
 * A design is named "designs/{design}". It holds artifacts, each one source of the design such as a
 * schematic with its sheets, a board, or a BOM. It ties to no project, and a project lists it by
 * name. DesignViewService (design_view.proto) answers questions about a snapshot of a design instead.
 * A server holds designs in two kinds of place. The store named by `agni serve --store` keeps the
 * designs callers create as records, and `--uploads` keeps their files. Those designs can be changed
 * and deleted. Mounted folders declare designs too, and those are read-only. A design id is unique
 * across both. Nothing on this service names a folder, so each store decides how it keeps a design.
 * </pre>
 */
@io.grpc.stub.annotations.GrpcGenerated
public final class DesignServiceGrpc {

  private DesignServiceGrpc() {}

  public static final java.lang.String SERVICE_NAME = "agni.v1.webapi.DesignService";

  // Static method descriptors that strictly reflect the proto.
  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateDesignRequest,
      io.github.panyam.agni.v1.webapi.Design> getCreateDesignMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "CreateDesign",
      requestType = io.github.panyam.agni.v1.webapi.CreateDesignRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Design.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateDesignRequest,
      io.github.panyam.agni.v1.webapi.Design> getCreateDesignMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateDesignRequest, io.github.panyam.agni.v1.webapi.Design> getCreateDesignMethod;
    if ((getCreateDesignMethod = DesignServiceGrpc.getCreateDesignMethod) == null) {
      synchronized (DesignServiceGrpc.class) {
        if ((getCreateDesignMethod = DesignServiceGrpc.getCreateDesignMethod) == null) {
          DesignServiceGrpc.getCreateDesignMethod = getCreateDesignMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.CreateDesignRequest, io.github.panyam.agni.v1.webapi.Design>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "CreateDesign"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.CreateDesignRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Design.getDefaultInstance()))
              .setSchemaDescriptor(new DesignServiceMethodDescriptorSupplier("CreateDesign"))
              .build();
        }
      }
    }
    return getCreateDesignMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetDesignRequest,
      io.github.panyam.agni.v1.webapi.Design> getGetDesignMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetDesign",
      requestType = io.github.panyam.agni.v1.webapi.GetDesignRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Design.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetDesignRequest,
      io.github.panyam.agni.v1.webapi.Design> getGetDesignMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetDesignRequest, io.github.panyam.agni.v1.webapi.Design> getGetDesignMethod;
    if ((getGetDesignMethod = DesignServiceGrpc.getGetDesignMethod) == null) {
      synchronized (DesignServiceGrpc.class) {
        if ((getGetDesignMethod = DesignServiceGrpc.getGetDesignMethod) == null) {
          DesignServiceGrpc.getGetDesignMethod = getGetDesignMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetDesignRequest, io.github.panyam.agni.v1.webapi.Design>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetDesign"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetDesignRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Design.getDefaultInstance()))
              .setSchemaDescriptor(new DesignServiceMethodDescriptorSupplier("GetDesign"))
              .build();
        }
      }
    }
    return getGetDesignMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListDesignsRequest,
      io.github.panyam.agni.v1.webapi.ListDesignsResponse> getListDesignsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListDesigns",
      requestType = io.github.panyam.agni.v1.webapi.ListDesignsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListDesignsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListDesignsRequest,
      io.github.panyam.agni.v1.webapi.ListDesignsResponse> getListDesignsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListDesignsRequest, io.github.panyam.agni.v1.webapi.ListDesignsResponse> getListDesignsMethod;
    if ((getListDesignsMethod = DesignServiceGrpc.getListDesignsMethod) == null) {
      synchronized (DesignServiceGrpc.class) {
        if ((getListDesignsMethod = DesignServiceGrpc.getListDesignsMethod) == null) {
          DesignServiceGrpc.getListDesignsMethod = getListDesignsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListDesignsRequest, io.github.panyam.agni.v1.webapi.ListDesignsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListDesigns"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListDesignsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListDesignsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new DesignServiceMethodDescriptorSupplier("ListDesigns"))
              .build();
        }
      }
    }
    return getListDesignsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateDesignRequest,
      io.github.panyam.agni.v1.webapi.Design> getUpdateDesignMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "UpdateDesign",
      requestType = io.github.panyam.agni.v1.webapi.UpdateDesignRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Design.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateDesignRequest,
      io.github.panyam.agni.v1.webapi.Design> getUpdateDesignMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateDesignRequest, io.github.panyam.agni.v1.webapi.Design> getUpdateDesignMethod;
    if ((getUpdateDesignMethod = DesignServiceGrpc.getUpdateDesignMethod) == null) {
      synchronized (DesignServiceGrpc.class) {
        if ((getUpdateDesignMethod = DesignServiceGrpc.getUpdateDesignMethod) == null) {
          DesignServiceGrpc.getUpdateDesignMethod = getUpdateDesignMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.UpdateDesignRequest, io.github.panyam.agni.v1.webapi.Design>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "UpdateDesign"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.UpdateDesignRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Design.getDefaultInstance()))
              .setSchemaDescriptor(new DesignServiceMethodDescriptorSupplier("UpdateDesign"))
              .build();
        }
      }
    }
    return getUpdateDesignMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteDesignRequest,
      com.google.protobuf.Empty> getDeleteDesignMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "DeleteDesign",
      requestType = io.github.panyam.agni.v1.webapi.DeleteDesignRequest.class,
      responseType = com.google.protobuf.Empty.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteDesignRequest,
      com.google.protobuf.Empty> getDeleteDesignMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteDesignRequest, com.google.protobuf.Empty> getDeleteDesignMethod;
    if ((getDeleteDesignMethod = DesignServiceGrpc.getDeleteDesignMethod) == null) {
      synchronized (DesignServiceGrpc.class) {
        if ((getDeleteDesignMethod = DesignServiceGrpc.getDeleteDesignMethod) == null) {
          DesignServiceGrpc.getDeleteDesignMethod = getDeleteDesignMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.DeleteDesignRequest, com.google.protobuf.Empty>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "DeleteDesign"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.DeleteDesignRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  com.google.protobuf.Empty.getDefaultInstance()))
              .setSchemaDescriptor(new DesignServiceMethodDescriptorSupplier("DeleteDesign"))
              .build();
        }
      }
    }
    return getDeleteDesignMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetArtifactRequest,
      io.github.panyam.agni.v1.webapi.Artifact> getGetArtifactMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetArtifact",
      requestType = io.github.panyam.agni.v1.webapi.GetArtifactRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Artifact.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetArtifactRequest,
      io.github.panyam.agni.v1.webapi.Artifact> getGetArtifactMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetArtifactRequest, io.github.panyam.agni.v1.webapi.Artifact> getGetArtifactMethod;
    if ((getGetArtifactMethod = DesignServiceGrpc.getGetArtifactMethod) == null) {
      synchronized (DesignServiceGrpc.class) {
        if ((getGetArtifactMethod = DesignServiceGrpc.getGetArtifactMethod) == null) {
          DesignServiceGrpc.getGetArtifactMethod = getGetArtifactMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetArtifactRequest, io.github.panyam.agni.v1.webapi.Artifact>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetArtifact"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetArtifactRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Artifact.getDefaultInstance()))
              .setSchemaDescriptor(new DesignServiceMethodDescriptorSupplier("GetArtifact"))
              .build();
        }
      }
    }
    return getGetArtifactMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListArtifactsRequest,
      io.github.panyam.agni.v1.webapi.ListArtifactsResponse> getListArtifactsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListArtifacts",
      requestType = io.github.panyam.agni.v1.webapi.ListArtifactsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListArtifactsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListArtifactsRequest,
      io.github.panyam.agni.v1.webapi.ListArtifactsResponse> getListArtifactsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListArtifactsRequest, io.github.panyam.agni.v1.webapi.ListArtifactsResponse> getListArtifactsMethod;
    if ((getListArtifactsMethod = DesignServiceGrpc.getListArtifactsMethod) == null) {
      synchronized (DesignServiceGrpc.class) {
        if ((getListArtifactsMethod = DesignServiceGrpc.getListArtifactsMethod) == null) {
          DesignServiceGrpc.getListArtifactsMethod = getListArtifactsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListArtifactsRequest, io.github.panyam.agni.v1.webapi.ListArtifactsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListArtifacts"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListArtifactsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListArtifactsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new DesignServiceMethodDescriptorSupplier("ListArtifacts"))
              .build();
        }
      }
    }
    return getListArtifactsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateArtifactRequest,
      io.github.panyam.agni.v1.webapi.Artifact> getUpdateArtifactMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "UpdateArtifact",
      requestType = io.github.panyam.agni.v1.webapi.UpdateArtifactRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Artifact.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateArtifactRequest,
      io.github.panyam.agni.v1.webapi.Artifact> getUpdateArtifactMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateArtifactRequest, io.github.panyam.agni.v1.webapi.Artifact> getUpdateArtifactMethod;
    if ((getUpdateArtifactMethod = DesignServiceGrpc.getUpdateArtifactMethod) == null) {
      synchronized (DesignServiceGrpc.class) {
        if ((getUpdateArtifactMethod = DesignServiceGrpc.getUpdateArtifactMethod) == null) {
          DesignServiceGrpc.getUpdateArtifactMethod = getUpdateArtifactMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.UpdateArtifactRequest, io.github.panyam.agni.v1.webapi.Artifact>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "UpdateArtifact"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.UpdateArtifactRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Artifact.getDefaultInstance()))
              .setSchemaDescriptor(new DesignServiceMethodDescriptorSupplier("UpdateArtifact"))
              .build();
        }
      }
    }
    return getUpdateArtifactMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateArtifactsRequest,
      io.github.panyam.agni.v1.webapi.BatchUpdateArtifactsResponse> getBatchUpdateArtifactsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "BatchUpdateArtifacts",
      requestType = io.github.panyam.agni.v1.webapi.BatchUpdateArtifactsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.BatchUpdateArtifactsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateArtifactsRequest,
      io.github.panyam.agni.v1.webapi.BatchUpdateArtifactsResponse> getBatchUpdateArtifactsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateArtifactsRequest, io.github.panyam.agni.v1.webapi.BatchUpdateArtifactsResponse> getBatchUpdateArtifactsMethod;
    if ((getBatchUpdateArtifactsMethod = DesignServiceGrpc.getBatchUpdateArtifactsMethod) == null) {
      synchronized (DesignServiceGrpc.class) {
        if ((getBatchUpdateArtifactsMethod = DesignServiceGrpc.getBatchUpdateArtifactsMethod) == null) {
          DesignServiceGrpc.getBatchUpdateArtifactsMethod = getBatchUpdateArtifactsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.BatchUpdateArtifactsRequest, io.github.panyam.agni.v1.webapi.BatchUpdateArtifactsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "BatchUpdateArtifacts"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchUpdateArtifactsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchUpdateArtifactsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new DesignServiceMethodDescriptorSupplier("BatchUpdateArtifacts"))
              .build();
        }
      }
    }
    return getBatchUpdateArtifactsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ImportDesignFilesRequest,
      io.github.panyam.agni.v1.webapi.ImportDesignFilesResponse> getImportDesignFilesMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ImportDesignFiles",
      requestType = io.github.panyam.agni.v1.webapi.ImportDesignFilesRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ImportDesignFilesResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ImportDesignFilesRequest,
      io.github.panyam.agni.v1.webapi.ImportDesignFilesResponse> getImportDesignFilesMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ImportDesignFilesRequest, io.github.panyam.agni.v1.webapi.ImportDesignFilesResponse> getImportDesignFilesMethod;
    if ((getImportDesignFilesMethod = DesignServiceGrpc.getImportDesignFilesMethod) == null) {
      synchronized (DesignServiceGrpc.class) {
        if ((getImportDesignFilesMethod = DesignServiceGrpc.getImportDesignFilesMethod) == null) {
          DesignServiceGrpc.getImportDesignFilesMethod = getImportDesignFilesMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ImportDesignFilesRequest, io.github.panyam.agni.v1.webapi.ImportDesignFilesResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ImportDesignFiles"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ImportDesignFilesRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ImportDesignFilesResponse.getDefaultInstance()))
              .setSchemaDescriptor(new DesignServiceMethodDescriptorSupplier("ImportDesignFiles"))
              .build();
        }
      }
    }
    return getImportDesignFilesMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetPartsManifestRequest,
      io.github.panyam.agni.v1.webapi.PartsManifest> getGetPartsManifestMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetPartsManifest",
      requestType = io.github.panyam.agni.v1.webapi.GetPartsManifestRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.PartsManifest.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetPartsManifestRequest,
      io.github.panyam.agni.v1.webapi.PartsManifest> getGetPartsManifestMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetPartsManifestRequest, io.github.panyam.agni.v1.webapi.PartsManifest> getGetPartsManifestMethod;
    if ((getGetPartsManifestMethod = DesignServiceGrpc.getGetPartsManifestMethod) == null) {
      synchronized (DesignServiceGrpc.class) {
        if ((getGetPartsManifestMethod = DesignServiceGrpc.getGetPartsManifestMethod) == null) {
          DesignServiceGrpc.getGetPartsManifestMethod = getGetPartsManifestMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetPartsManifestRequest, io.github.panyam.agni.v1.webapi.PartsManifest>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetPartsManifest"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetPartsManifestRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.PartsManifest.getDefaultInstance()))
              .setSchemaDescriptor(new DesignServiceMethodDescriptorSupplier("GetPartsManifest"))
              .build();
        }
      }
    }
    return getGetPartsManifestMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListPartsRequest,
      io.github.panyam.agni.v1.webapi.ListPartsResponse> getListPartsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListParts",
      requestType = io.github.panyam.agni.v1.webapi.ListPartsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListPartsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListPartsRequest,
      io.github.panyam.agni.v1.webapi.ListPartsResponse> getListPartsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListPartsRequest, io.github.panyam.agni.v1.webapi.ListPartsResponse> getListPartsMethod;
    if ((getListPartsMethod = DesignServiceGrpc.getListPartsMethod) == null) {
      synchronized (DesignServiceGrpc.class) {
        if ((getListPartsMethod = DesignServiceGrpc.getListPartsMethod) == null) {
          DesignServiceGrpc.getListPartsMethod = getListPartsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListPartsRequest, io.github.panyam.agni.v1.webapi.ListPartsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListParts"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListPartsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListPartsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new DesignServiceMethodDescriptorSupplier("ListParts"))
              .build();
        }
      }
    }
    return getListPartsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetPartRequest,
      io.github.panyam.agni.v1.webapi.Part> getGetPartMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetPart",
      requestType = io.github.panyam.agni.v1.webapi.GetPartRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Part.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetPartRequest,
      io.github.panyam.agni.v1.webapi.Part> getGetPartMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetPartRequest, io.github.panyam.agni.v1.webapi.Part> getGetPartMethod;
    if ((getGetPartMethod = DesignServiceGrpc.getGetPartMethod) == null) {
      synchronized (DesignServiceGrpc.class) {
        if ((getGetPartMethod = DesignServiceGrpc.getGetPartMethod) == null) {
          DesignServiceGrpc.getGetPartMethod = getGetPartMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetPartRequest, io.github.panyam.agni.v1.webapi.Part>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetPart"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetPartRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Part.getDefaultInstance()))
              .setSchemaDescriptor(new DesignServiceMethodDescriptorSupplier("GetPart"))
              .build();
        }
      }
    }
    return getGetPartMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.AddDesignsRequest,
      io.github.panyam.agni.v1.webapi.AddDesignsResponse> getAddDesignsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "AddDesigns",
      requestType = io.github.panyam.agni.v1.webapi.AddDesignsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.AddDesignsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.AddDesignsRequest,
      io.github.panyam.agni.v1.webapi.AddDesignsResponse> getAddDesignsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.AddDesignsRequest, io.github.panyam.agni.v1.webapi.AddDesignsResponse> getAddDesignsMethod;
    if ((getAddDesignsMethod = DesignServiceGrpc.getAddDesignsMethod) == null) {
      synchronized (DesignServiceGrpc.class) {
        if ((getAddDesignsMethod = DesignServiceGrpc.getAddDesignsMethod) == null) {
          DesignServiceGrpc.getAddDesignsMethod = getAddDesignsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.AddDesignsRequest, io.github.panyam.agni.v1.webapi.AddDesignsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "AddDesigns"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.AddDesignsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.AddDesignsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new DesignServiceMethodDescriptorSupplier("AddDesigns"))
              .build();
        }
      }
    }
    return getAddDesignsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteArtifactRequest,
      com.google.protobuf.Empty> getDeleteArtifactMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "DeleteArtifact",
      requestType = io.github.panyam.agni.v1.webapi.DeleteArtifactRequest.class,
      responseType = com.google.protobuf.Empty.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteArtifactRequest,
      com.google.protobuf.Empty> getDeleteArtifactMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteArtifactRequest, com.google.protobuf.Empty> getDeleteArtifactMethod;
    if ((getDeleteArtifactMethod = DesignServiceGrpc.getDeleteArtifactMethod) == null) {
      synchronized (DesignServiceGrpc.class) {
        if ((getDeleteArtifactMethod = DesignServiceGrpc.getDeleteArtifactMethod) == null) {
          DesignServiceGrpc.getDeleteArtifactMethod = getDeleteArtifactMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.DeleteArtifactRequest, com.google.protobuf.Empty>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "DeleteArtifact"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.DeleteArtifactRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  com.google.protobuf.Empty.getDefaultInstance()))
              .setSchemaDescriptor(new DesignServiceMethodDescriptorSupplier("DeleteArtifact"))
              .build();
        }
      }
    }
    return getDeleteArtifactMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.LinkArtifactRequest,
      io.github.panyam.agni.v1.webapi.Artifact> getLinkArtifactMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "LinkArtifact",
      requestType = io.github.panyam.agni.v1.webapi.LinkArtifactRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Artifact.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.LinkArtifactRequest,
      io.github.panyam.agni.v1.webapi.Artifact> getLinkArtifactMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.LinkArtifactRequest, io.github.panyam.agni.v1.webapi.Artifact> getLinkArtifactMethod;
    if ((getLinkArtifactMethod = DesignServiceGrpc.getLinkArtifactMethod) == null) {
      synchronized (DesignServiceGrpc.class) {
        if ((getLinkArtifactMethod = DesignServiceGrpc.getLinkArtifactMethod) == null) {
          DesignServiceGrpc.getLinkArtifactMethod = getLinkArtifactMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.LinkArtifactRequest, io.github.panyam.agni.v1.webapi.Artifact>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "LinkArtifact"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.LinkArtifactRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Artifact.getDefaultInstance()))
              .setSchemaDescriptor(new DesignServiceMethodDescriptorSupplier("LinkArtifact"))
              .build();
        }
      }
    }
    return getLinkArtifactMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UnlinkArtifactRequest,
      io.github.panyam.agni.v1.webapi.Artifact> getUnlinkArtifactMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "UnlinkArtifact",
      requestType = io.github.panyam.agni.v1.webapi.UnlinkArtifactRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Artifact.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UnlinkArtifactRequest,
      io.github.panyam.agni.v1.webapi.Artifact> getUnlinkArtifactMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UnlinkArtifactRequest, io.github.panyam.agni.v1.webapi.Artifact> getUnlinkArtifactMethod;
    if ((getUnlinkArtifactMethod = DesignServiceGrpc.getUnlinkArtifactMethod) == null) {
      synchronized (DesignServiceGrpc.class) {
        if ((getUnlinkArtifactMethod = DesignServiceGrpc.getUnlinkArtifactMethod) == null) {
          DesignServiceGrpc.getUnlinkArtifactMethod = getUnlinkArtifactMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.UnlinkArtifactRequest, io.github.panyam.agni.v1.webapi.Artifact>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "UnlinkArtifact"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.UnlinkArtifactRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Artifact.getDefaultInstance()))
              .setSchemaDescriptor(new DesignServiceMethodDescriptorSupplier("UnlinkArtifact"))
              .build();
        }
      }
    }
    return getUnlinkArtifactMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.SyncDesignRequest,
      io.github.panyam.agni.v1.webapi.SyncDesignResponse> getSyncDesignMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "SyncDesign",
      requestType = io.github.panyam.agni.v1.webapi.SyncDesignRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.SyncDesignResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.SyncDesignRequest,
      io.github.panyam.agni.v1.webapi.SyncDesignResponse> getSyncDesignMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.SyncDesignRequest, io.github.panyam.agni.v1.webapi.SyncDesignResponse> getSyncDesignMethod;
    if ((getSyncDesignMethod = DesignServiceGrpc.getSyncDesignMethod) == null) {
      synchronized (DesignServiceGrpc.class) {
        if ((getSyncDesignMethod = DesignServiceGrpc.getSyncDesignMethod) == null) {
          DesignServiceGrpc.getSyncDesignMethod = getSyncDesignMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.SyncDesignRequest, io.github.panyam.agni.v1.webapi.SyncDesignResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "SyncDesign"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.SyncDesignRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.SyncDesignResponse.getDefaultInstance()))
              .setSchemaDescriptor(new DesignServiceMethodDescriptorSupplier("SyncDesign"))
              .build();
        }
      }
    }
    return getSyncDesignMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListDesignRevisionsRequest,
      io.github.panyam.agni.v1.webapi.ListDesignRevisionsResponse> getListDesignRevisionsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListDesignRevisions",
      requestType = io.github.panyam.agni.v1.webapi.ListDesignRevisionsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListDesignRevisionsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListDesignRevisionsRequest,
      io.github.panyam.agni.v1.webapi.ListDesignRevisionsResponse> getListDesignRevisionsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListDesignRevisionsRequest, io.github.panyam.agni.v1.webapi.ListDesignRevisionsResponse> getListDesignRevisionsMethod;
    if ((getListDesignRevisionsMethod = DesignServiceGrpc.getListDesignRevisionsMethod) == null) {
      synchronized (DesignServiceGrpc.class) {
        if ((getListDesignRevisionsMethod = DesignServiceGrpc.getListDesignRevisionsMethod) == null) {
          DesignServiceGrpc.getListDesignRevisionsMethod = getListDesignRevisionsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListDesignRevisionsRequest, io.github.panyam.agni.v1.webapi.ListDesignRevisionsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListDesignRevisions"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListDesignRevisionsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListDesignRevisionsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new DesignServiceMethodDescriptorSupplier("ListDesignRevisions"))
              .build();
        }
      }
    }
    return getListDesignRevisionsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ImportDesignRequest,
      io.github.panyam.agni.v1.webapi.ImportDesignResponse> getImportDesignMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ImportDesign",
      requestType = io.github.panyam.agni.v1.webapi.ImportDesignRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ImportDesignResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ImportDesignRequest,
      io.github.panyam.agni.v1.webapi.ImportDesignResponse> getImportDesignMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ImportDesignRequest, io.github.panyam.agni.v1.webapi.ImportDesignResponse> getImportDesignMethod;
    if ((getImportDesignMethod = DesignServiceGrpc.getImportDesignMethod) == null) {
      synchronized (DesignServiceGrpc.class) {
        if ((getImportDesignMethod = DesignServiceGrpc.getImportDesignMethod) == null) {
          DesignServiceGrpc.getImportDesignMethod = getImportDesignMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ImportDesignRequest, io.github.panyam.agni.v1.webapi.ImportDesignResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ImportDesign"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ImportDesignRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ImportDesignResponse.getDefaultInstance()))
              .setSchemaDescriptor(new DesignServiceMethodDescriptorSupplier("ImportDesign"))
              .build();
        }
      }
    }
    return getImportDesignMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateReportRequest,
      io.github.panyam.agni.v1.webapi.Report> getCreateReportMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "CreateReport",
      requestType = io.github.panyam.agni.v1.webapi.CreateReportRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Report.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateReportRequest,
      io.github.panyam.agni.v1.webapi.Report> getCreateReportMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateReportRequest, io.github.panyam.agni.v1.webapi.Report> getCreateReportMethod;
    if ((getCreateReportMethod = DesignServiceGrpc.getCreateReportMethod) == null) {
      synchronized (DesignServiceGrpc.class) {
        if ((getCreateReportMethod = DesignServiceGrpc.getCreateReportMethod) == null) {
          DesignServiceGrpc.getCreateReportMethod = getCreateReportMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.CreateReportRequest, io.github.panyam.agni.v1.webapi.Report>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "CreateReport"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.CreateReportRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Report.getDefaultInstance()))
              .setSchemaDescriptor(new DesignServiceMethodDescriptorSupplier("CreateReport"))
              .build();
        }
      }
    }
    return getCreateReportMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetReportRequest,
      io.github.panyam.agni.v1.webapi.Report> getGetReportMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetReport",
      requestType = io.github.panyam.agni.v1.webapi.GetReportRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Report.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetReportRequest,
      io.github.panyam.agni.v1.webapi.Report> getGetReportMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetReportRequest, io.github.panyam.agni.v1.webapi.Report> getGetReportMethod;
    if ((getGetReportMethod = DesignServiceGrpc.getGetReportMethod) == null) {
      synchronized (DesignServiceGrpc.class) {
        if ((getGetReportMethod = DesignServiceGrpc.getGetReportMethod) == null) {
          DesignServiceGrpc.getGetReportMethod = getGetReportMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetReportRequest, io.github.panyam.agni.v1.webapi.Report>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetReport"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetReportRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Report.getDefaultInstance()))
              .setSchemaDescriptor(new DesignServiceMethodDescriptorSupplier("GetReport"))
              .build();
        }
      }
    }
    return getGetReportMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListReportsRequest,
      io.github.panyam.agni.v1.webapi.ListReportsResponse> getListReportsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListReports",
      requestType = io.github.panyam.agni.v1.webapi.ListReportsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListReportsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListReportsRequest,
      io.github.panyam.agni.v1.webapi.ListReportsResponse> getListReportsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListReportsRequest, io.github.panyam.agni.v1.webapi.ListReportsResponse> getListReportsMethod;
    if ((getListReportsMethod = DesignServiceGrpc.getListReportsMethod) == null) {
      synchronized (DesignServiceGrpc.class) {
        if ((getListReportsMethod = DesignServiceGrpc.getListReportsMethod) == null) {
          DesignServiceGrpc.getListReportsMethod = getListReportsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListReportsRequest, io.github.panyam.agni.v1.webapi.ListReportsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListReports"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListReportsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListReportsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new DesignServiceMethodDescriptorSupplier("ListReports"))
              .build();
        }
      }
    }
    return getListReportsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteReportRequest,
      com.google.protobuf.Empty> getDeleteReportMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "DeleteReport",
      requestType = io.github.panyam.agni.v1.webapi.DeleteReportRequest.class,
      responseType = com.google.protobuf.Empty.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteReportRequest,
      com.google.protobuf.Empty> getDeleteReportMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteReportRequest, com.google.protobuf.Empty> getDeleteReportMethod;
    if ((getDeleteReportMethod = DesignServiceGrpc.getDeleteReportMethod) == null) {
      synchronized (DesignServiceGrpc.class) {
        if ((getDeleteReportMethod = DesignServiceGrpc.getDeleteReportMethod) == null) {
          DesignServiceGrpc.getDeleteReportMethod = getDeleteReportMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.DeleteReportRequest, com.google.protobuf.Empty>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "DeleteReport"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.DeleteReportRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  com.google.protobuf.Empty.getDefaultInstance()))
              .setSchemaDescriptor(new DesignServiceMethodDescriptorSupplier("DeleteReport"))
              .build();
        }
      }
    }
    return getDeleteReportMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.FreezeDesignRequest,
      io.github.panyam.agni.v1.webapi.Design> getFreezeDesignMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "FreezeDesign",
      requestType = io.github.panyam.agni.v1.webapi.FreezeDesignRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Design.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.FreezeDesignRequest,
      io.github.panyam.agni.v1.webapi.Design> getFreezeDesignMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.FreezeDesignRequest, io.github.panyam.agni.v1.webapi.Design> getFreezeDesignMethod;
    if ((getFreezeDesignMethod = DesignServiceGrpc.getFreezeDesignMethod) == null) {
      synchronized (DesignServiceGrpc.class) {
        if ((getFreezeDesignMethod = DesignServiceGrpc.getFreezeDesignMethod) == null) {
          DesignServiceGrpc.getFreezeDesignMethod = getFreezeDesignMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.FreezeDesignRequest, io.github.panyam.agni.v1.webapi.Design>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "FreezeDesign"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.FreezeDesignRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Design.getDefaultInstance()))
              .setSchemaDescriptor(new DesignServiceMethodDescriptorSupplier("FreezeDesign"))
              .build();
        }
      }
    }
    return getFreezeDesignMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetShipDeltaRequest,
      io.github.panyam.agni.v1.webapi.ShipDelta> getGetShipDeltaMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetShipDelta",
      requestType = io.github.panyam.agni.v1.webapi.GetShipDeltaRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ShipDelta.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetShipDeltaRequest,
      io.github.panyam.agni.v1.webapi.ShipDelta> getGetShipDeltaMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetShipDeltaRequest, io.github.panyam.agni.v1.webapi.ShipDelta> getGetShipDeltaMethod;
    if ((getGetShipDeltaMethod = DesignServiceGrpc.getGetShipDeltaMethod) == null) {
      synchronized (DesignServiceGrpc.class) {
        if ((getGetShipDeltaMethod = DesignServiceGrpc.getGetShipDeltaMethod) == null) {
          DesignServiceGrpc.getGetShipDeltaMethod = getGetShipDeltaMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetShipDeltaRequest, io.github.panyam.agni.v1.webapi.ShipDelta>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetShipDelta"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetShipDeltaRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ShipDelta.getDefaultInstance()))
              .setSchemaDescriptor(new DesignServiceMethodDescriptorSupplier("GetShipDelta"))
              .build();
        }
      }
    }
    return getGetShipDeltaMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListDatasheetWorkRequest,
      io.github.panyam.agni.v1.webapi.ListDatasheetWorkResponse> getListDatasheetWorkMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListDatasheetWork",
      requestType = io.github.panyam.agni.v1.webapi.ListDatasheetWorkRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListDatasheetWorkResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListDatasheetWorkRequest,
      io.github.panyam.agni.v1.webapi.ListDatasheetWorkResponse> getListDatasheetWorkMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListDatasheetWorkRequest, io.github.panyam.agni.v1.webapi.ListDatasheetWorkResponse> getListDatasheetWorkMethod;
    if ((getListDatasheetWorkMethod = DesignServiceGrpc.getListDatasheetWorkMethod) == null) {
      synchronized (DesignServiceGrpc.class) {
        if ((getListDatasheetWorkMethod = DesignServiceGrpc.getListDatasheetWorkMethod) == null) {
          DesignServiceGrpc.getListDatasheetWorkMethod = getListDatasheetWorkMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListDatasheetWorkRequest, io.github.panyam.agni.v1.webapi.ListDatasheetWorkResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListDatasheetWork"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListDatasheetWorkRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListDatasheetWorkResponse.getDefaultInstance()))
              .setSchemaDescriptor(new DesignServiceMethodDescriptorSupplier("ListDatasheetWork"))
              .build();
        }
      }
    }
    return getListDatasheetWorkMethod;
  }

  /**
   * Creates a new async stub that supports all call types for the service
   */
  public static DesignServiceStub newStub(io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<DesignServiceStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<DesignServiceStub>() {
        @java.lang.Override
        public DesignServiceStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new DesignServiceStub(channel, callOptions);
        }
      };
    return DesignServiceStub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports all types of calls on the service
   */
  public static DesignServiceBlockingV2Stub newBlockingV2Stub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<DesignServiceBlockingV2Stub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<DesignServiceBlockingV2Stub>() {
        @java.lang.Override
        public DesignServiceBlockingV2Stub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new DesignServiceBlockingV2Stub(channel, callOptions);
        }
      };
    return DesignServiceBlockingV2Stub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports unary and streaming output calls on the service
   */
  public static DesignServiceBlockingStub newBlockingStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<DesignServiceBlockingStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<DesignServiceBlockingStub>() {
        @java.lang.Override
        public DesignServiceBlockingStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new DesignServiceBlockingStub(channel, callOptions);
        }
      };
    return DesignServiceBlockingStub.newStub(factory, channel);
  }

  /**
   * Creates a new ListenableFuture-style stub that supports unary calls on the service
   */
  public static DesignServiceFutureStub newFutureStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<DesignServiceFutureStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<DesignServiceFutureStub>() {
        @java.lang.Override
        public DesignServiceFutureStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new DesignServiceFutureStub(channel, callOptions);
        }
      };
    return DesignServiceFutureStub.newStub(factory, channel);
  }

  /**
   * <pre>
   * This file defines DesignService, which keeps the designs a server holds (agni issues 1694, 1696).
   * A design is named "designs/{design}". It holds artifacts, each one source of the design such as a
   * schematic with its sheets, a board, or a BOM. It ties to no project, and a project lists it by
   * name. DesignViewService (design_view.proto) answers questions about a snapshot of a design instead.
   * A server holds designs in two kinds of place. The store named by `agni serve --store` keeps the
   * designs callers create as records, and `--uploads` keeps their files. Those designs can be changed
   * and deleted. Mounted folders declare designs too, and those are read-only. A design id is unique
   * across both. Nothing on this service names a folder, so each store decides how it keeps a design.
   * </pre>
   */
  public interface AsyncService {

    /**
     * <pre>
     * CreateDesign makes a new design with no artifacts. Its title, series, flatten_hierarchy and
     * intent come from `design`. An id any design already holds is ALREADY_EXISTS. A server started without
     * --store answers FAILED_PRECONDITION, and one without --uploads refuses an artifact's files the
     * same way.
     * </pre>
     */
    default void createDesign(io.github.panyam.agni.v1.webapi.CreateDesignRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Design> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getCreateDesignMethod(), responseObserver);
    }

    /**
     * <pre>
     * GetDesign returns one design by resource name. An id two mounted folders both declare is
     * FAILED_PRECONDITION naming both, since answering with either could describe the wrong board.
     * </pre>
     */
    default void getDesign(io.github.panyam.agni.v1.webapi.GetDesignRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Design> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetDesignMethod(), responseObserver);
    }

    /**
     * <pre>
     * ListDesigns returns the designs this server holds, ordered by resource name.
     * </pre>
     */
    default void listDesigns(io.github.panyam.agni.v1.webapi.ListDesignsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListDesignsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListDesignsMethod(), responseObserver);
    }

    /**
     * <pre>
     * UpdateDesign changes a stored design's title, flatten_hierarchy, intent, read config, predecessor or
     * related links, the fields update_mask names. A design declared in a mounted folder is read-only, and a write to it is
     * FAILED_PRECONDITION.
     * </pre>
     */
    default void updateDesign(io.github.panyam.agni.v1.webapi.UpdateDesignRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Design> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getUpdateDesignMethod(), responseObserver);
    }

    /**
     * <pre>
     * DeleteDesign removes a stored design and its artifacts. A project listing it keeps the name. A
     * design another names as its predecessor or a related design is FAILED_PRECONDITION, naming
     * them, unless the request forces it. A forced delete clears the link on each of them, records the
     * removed design there (removed_predecessor, removed_related), and then deletes (agni issue 2431).
     * To keep a design out of the way and every link working, archive it with UpdateDesign instead.
     * </pre>
     */
    default void deleteDesign(io.github.panyam.agni.v1.webapi.DeleteDesignRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getDeleteDesignMethod(), responseObserver);
    }

    /**
     * <pre>
     * GetArtifact returns one artifact of a stored design.
     * </pre>
     */
    default void getArtifact(io.github.panyam.agni.v1.webapi.GetArtifactRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Artifact> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetArtifactMethod(), responseObserver);
    }

    /**
     * <pre>
     * ListArtifacts returns a design's artifacts, ordered by name. A mounted design has none, since its
     * folder names its files.
     * </pre>
     */
    default void listArtifacts(io.github.panyam.agni.v1.webapi.ListArtifactsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListArtifactsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListArtifactsMethod(), responseObserver);
    }

    /**
     * <pre>
     * UpdateArtifact replaces an artifact's whole file set in one write, so a reader sees the old files
     * or the new ones. With allow_missing it creates the artifact. Contents the server lacks are
     * FAILED_PRECONDITION with a BlobsMissing detail naming their hashes, and the caller sends them with
     * SnapshotService.UploadBlobs and asks again.
     * The server reads the files to find the artifact's type and entry. Files that make two designs
     * are INVALID_ARGUMENT. A write leaving the design with two netlists, two schematics and no netlist,
     * or two boards is FAILED_PRECONDITION, since the server could not tell which one analysis reads.
     * </pre>
     */
    default void updateArtifact(io.github.panyam.agni.v1.webapi.UpdateArtifactRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Artifact> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getUpdateArtifactMethod(), responseObserver);
    }

    /**
     * <pre>
     * BatchUpdateArtifacts applies several UpdateArtifact requests to one design in one write, so the
     * design moves from its old artifacts to its new ones with no state in between. Any request failing
     * fails the batch, and nothing is written.
     * </pre>
     */
    default void batchUpdateArtifacts(io.github.panyam.agni.v1.webapi.BatchUpdateArtifactsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchUpdateArtifactsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getBatchUpdateArtifactsMethod(), responseObserver);
    }

    /**
     * <pre>
     * ImportDesignFiles puts a folder's files into a design as its artifacts, grouped the way
     * ProposeDesigns groups a dropped folder (agni issue 1719). The file analysis reads, with every file
     * it reads, becomes one artifact, and each view of it, such as the board, becomes another. Each is
     * named for its type: netlist, schematic, board. All of them are written in one write, as
     * BatchUpdateArtifacts writes, creating or replacing each. A `design.yaml` or `project.yaml` among
     * the files is left out, since the server writes a design's descriptor itself. Files that make no
     * design, or more than one, are INVALID_ARGUMENT naming what they make. Contents the server lacks
     * are FAILED_PRECONDITION with a BlobsMissing detail, as UpdateArtifact reports them.
     * The server asks only for the files the design reads or keeps, and names the rest in the
     * detail's unread (agni issue 2204). It works that out from the contents it holds, so a folder can
     * take several rounds. A KiCad root sheet goes up in one round, and the child sheets it names in
     * the next. A client sends what each answer names and asks again until none is missing. A folder
     * of more files, or more bytes by the sizes it lists, than the server's --import-max-files or
     * --import-max-bytes is INVALID_ARGUMENT before any contents are asked for.
     * </pre>
     */
    default void importDesignFiles(io.github.panyam.agni.v1.webapi.ImportDesignFilesRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ImportDesignFilesResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getImportDesignFilesMethod(), responseObserver);
    }

    /**
     * <pre>
     * GetPartsManifest answers what a design's parts hold (agni issue 2240). When a design is written,
     * the server turns each kind of its data into parts, the board's layers and each schematic sheet,
     * and the manifest says for each kind which version of the design's files its parts were made
     * from, whether they are done, and the catalog that lists them. name is
     * "designs/{design}/partsManifest". A design the server has not prepared answers an empty
     * manifest, and one whose server keeps no parts answers FAILED_PRECONDITION. ListParts lists the
     * parts themselves (agni issue 2265). The manifest keeps each producer's build state, which moves
     * to the design's operations with agni issue 2318.
     * </pre>
     */
    default void getPartsManifest(io.github.panyam.agni.v1.webapi.GetPartsManifestRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.PartsManifest> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetPartsManifestMethod(), responseObserver);
    }

    /**
     * <pre>
     * ListParts lists a design's parts (agni issue 2265): each board layer's geometry, keys and
     * features, the stack, the outline and the footprints, and each schematic sheet's drawing, with
     * what each is and where its bytes are. parent is "designs/{design}". A design the server has not
     * prepared lists none, and one whose server keeps no parts is FAILED_PRECONDITION.
     * </pre>
     */
    default void listParts(io.github.panyam.agni.v1.webapi.ListPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListPartsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListPartsMethod(), responseObserver);
    }

    /**
     * <pre>
     * GetPart answers one of a design's parts by its name, "designs/{design}/parts/{part}". A part
     * the design no longer has is NOT_FOUND.
     * </pre>
     */
    default void getPart(io.github.panyam.agni.v1.webapi.GetPartRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Part> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetPartMethod(), responseObserver);
    }

    /**
     * <pre>
     * AddDesigns makes designs from boards in a mounted folder (agni issue 1736). The server proposes
     * the folder's designs as WorkspaceService.ProposeDesigns does, and a person picks which to add.
     * Each added design is a stored one: the server copies its files by hash, groups them into
     * artifacts as ImportDesignFiles does, and records each artifact's source in the mount. Its title,
     * series and intent come from the proposal and the request, so the server writes nothing into the
     * mount. A proposal the request does not name is not added.
     * A design keeps the symbol folders its design.yaml names under `symbols:` as artifacts of type
     * ARTIFACT_TYPE_SYMBOLS, copied by hash, so it reads alone (agni issue 1756). A design.yaml naming a
     * `params:` folder is refused, and names `datasheets:` services instead (agni issue 2523). When its design.yaml
     * extends a project, the server keeps that project's sections as the records a read config names
     * and its checking sections as a rule set, as `agni designs push` does (agni issues 2451, 2692). It
     * sets the design's read config to name them, so the project's own symbol folders are shared rather
     * than copied into each design, and a new series goes in the project that applies the rule set by
     * default. With validate_only the server answers
     * the designs it would make and writes nothing. A folder outside every mount is NOT_FOUND, an id a
     * design already holds is ALREADY_EXISTS, and a server with no --store or --uploads is
     * FAILED_PRECONDITION.
     * </pre>
     */
    default void addDesigns(io.github.panyam.agni.v1.webapi.AddDesignsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.AddDesignsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getAddDesignsMethod(), responseObserver);
    }

    /**
     * <pre>
     * DeleteArtifact removes one artifact. Removing the design's only netlist or schematic leaves the
     * design unable to be read until another is put.
     * </pre>
     */
    default void deleteArtifact(io.github.panyam.agni.v1.webapi.DeleteArtifactRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getDeleteArtifactMethod(), responseObserver);
    }

    /**
     * <pre>
     * LinkArtifact points an artifact at a path in a mount, reads its files and keeps them by hash
     * (agni issue 1723). With allow_missing it creates the artifact, and it replaces an uploaded one.
     * A path naming a design's entry or companion takes the files a reader opens from it, grouped as
     * ImportDesignFiles groups a folder, so a KiCad root sheet brings its child sheets. A path naming a
     * folder takes every file under it. A ref that names a branch, or none, is followed and a sync
     * moves it. A tag or a commit is pinned. An unknown mount or path is NOT_FOUND, the uploads mount is
     * INVALID_ARGUMENT, and a source the server can't reach is UNAVAILABLE.
     * </pre>
     */
    default void linkArtifact(io.github.panyam.agni.v1.webapi.LinkArtifactRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Artifact> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getLinkArtifactMethod(), responseObserver);
    }

    /**
     * <pre>
     * UnlinkArtifact makes a linked artifact an uploaded one. Its files stay as they are, and its
     * source becomes the uploads mount, so UpdateArtifact can replace them. An uploaded artifact is
     * returned unchanged.
     * </pre>
     */
    default void unlinkArtifact(io.github.panyam.agni.v1.webapi.UnlinkArtifactRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Artifact> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getUnlinkArtifactMethod(), responseObserver);
    }

    /**
     * <pre>
     * SyncDesign brings a design's followed artifacts to their sources' current versions in one write
     * (agni issue 1723). Artifacts linked to one mount at one ref move to one version together. An
     * artifact whose version hasn't changed fetches nothing, and a pinned one is never moved. With
     * validate_only it reports what a sync would change and writes nothing.
     * </pre>
     */
    default void syncDesign(io.github.panyam.agni.v1.webapi.SyncDesignRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.SyncDesignResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getSyncDesignMethod(), responseObserver);
    }

    /**
     * <pre>
     * ListDesignRevisions returns a design's revisions, newest first (agni issue 1725). A revision is
     * the design's files as of one version of each linked source. By default it lists the ones the
     * server has read: one is kept each time a link or a sync reads a source, and each time a read
     * names the design at a ref, "designs/{design}&#64;{ref}". With source set it lists the tags, or a
     * branch's commits, of the repo the design links instead, read or not. A design with no linked
     * artifact has none.
     * </pre>
     */
    default void listDesignRevisions(io.github.panyam.agni.v1.webapi.ListDesignRevisionsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListDesignRevisionsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListDesignRevisionsMethod(), responseObserver);
    }

    /**
     * <pre>
     * ImportDesign copies one commit of a GitHub repo into a stored design (agni issue 2036). The
     * server reads the repo through a GitHub connection the caller holds: their own when the server
     * signs people in, and the one connection everyone shares when it signs no one in. It pins every
     * artifact at the commit the ref names, and keeps the commit as a revision. Importing again at
     * another commit adds a revision to the same design. An import is open to every caller the server
     * lets in, and a read of it never reaches GitHub. With no connection that reads the repo, the
     * answer is FAILED_PRECONDITION with a ConnectGitHub detail naming where to connect one. A ref
     * the repo lacks is NOT_FOUND, and a folder making no design, or more than one, is
     * INVALID_ARGUMENT naming what it makes.
     * </pre>
     */
    default void importDesign(io.github.panyam.agni.v1.webapi.ImportDesignRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ImportDesignResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getImportDesignMethod(), responseObserver);
    }

    /**
     * <pre>
     * CreateReport checks a stored design against rule sets and keeps the run as
     * "designs/{design}/reports/{report}" (agni issues 1704, 2451). The design reads under its read
     * config. The default rule sets of the project the request names apply first, else those of the
     * project its series names, then the rule sets the report names. The run is a full check of the
     * catalog they compose, as `agni check` with no --rule runs. A
     * report on a mounted design is FAILED_PRECONDITION, since only a stored design has the content
     * hash a report records. A server without --store answers FAILED_PRECONDITION.
     * </pre>
     */
    default void createReport(io.github.panyam.agni.v1.webapi.CreateReportRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Report> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getCreateReportMethod(), responseObserver);
    }

    /**
     * <pre>
     * GetReport returns one report, and says whether the design, a record its read config named or a
     * rule set changed since it ran.
     * </pre>
     */
    default void getReport(io.github.panyam.agni.v1.webapi.GetReportRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Report> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetReportMethod(), responseObserver);
    }

    /**
     * <pre>
     * ListReports returns a design's reports, newest first, each saying what changed since it ran.
     * </pre>
     */
    default void listReports(io.github.panyam.agni.v1.webapi.ListReportsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListReportsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListReportsMethod(), responseObserver);
    }

    /**
     * <pre>
     * DeleteReport removes one report. DeleteDesign removes a design's reports with it.
     * </pre>
     */
    default void deleteReport(io.github.panyam.agni.v1.webapi.DeleteReportRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getDeleteReportMethod(), responseObserver);
    }

    /**
     * <pre>
     * FreezeDesign marks a stored revision as shipped, and keeps a report on it as its ship report
     * (agni issue 2434). The report is the one the request names, or a new one run as CreateReport
     * runs it. Freezing pins each record of the ship report's read config at the version it read, so
     * the design reads the same from then on. Its rule sets stay followed, so GetShipDelta says what a
     * later rule change finds. A frozen design takes no artifact write, and no change but its title, its
     * related designs and being archived. Its next revision follows its project's read config again. A
     * design already frozen or archived, a report on another design, and a read config record that
     * changed after the report read it are FAILED_PRECONDITION.
     * </pre>
     */
    default void freezeDesign(io.github.panyam.agni.v1.webapi.FreezeDesignRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Design> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getFreezeDesignMethod(), responseObserver);
    }

    /**
     * <pre>
     * GetShipDelta checks a frozen design again under its ship report's rule sets as they are now, with
     * its read config pinned, and returns the findings changed since. Each new finding names the rule set
     * changes that can have brought it. A design that is not frozen is FAILED_PRECONDITION.
     * </pre>
     */
    default void getShipDelta(io.github.panyam.agni.v1.webapi.GetShipDeltaRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ShipDelta> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetShipDeltaMethod(), responseObserver);
    }

    /**
     * <pre>
     * ListDatasheetWork lists the parts the stored designs need datasheet facts for (agni issue 2578),
     * so a person seeding the corpus starts with the parts the boards use. When the server prepares a
     * design, it runs the rules that read datasheet facts over it, under its read config and its
     * project's rule sets, and keeps the facts they asked for and the corpus lacked. This merges those
     * records across the designs the caller may read. Only the latest revision of each series counts,
     * unless all_revisions is set, and an archived design never does. A part the server's datasheet services now
     * have a spec for is left out, so a published spec leaves the list on the next read. Items are
     * ordered by how many checks each blocks, then by how many designs place it, then by part number.
     * A server with no --store, or one that prepares no designs, lists none.
     * </pre>
     */
    default void listDatasheetWork(io.github.panyam.agni.v1.webapi.ListDatasheetWorkRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListDatasheetWorkResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListDatasheetWorkMethod(), responseObserver);
    }
  }

  /**
   * Base class for the server implementation of the service DesignService.
   * <pre>
   * This file defines DesignService, which keeps the designs a server holds (agni issues 1694, 1696).
   * A design is named "designs/{design}". It holds artifacts, each one source of the design such as a
   * schematic with its sheets, a board, or a BOM. It ties to no project, and a project lists it by
   * name. DesignViewService (design_view.proto) answers questions about a snapshot of a design instead.
   * A server holds designs in two kinds of place. The store named by `agni serve --store` keeps the
   * designs callers create as records, and `--uploads` keeps their files. Those designs can be changed
   * and deleted. Mounted folders declare designs too, and those are read-only. A design id is unique
   * across both. Nothing on this service names a folder, so each store decides how it keeps a design.
   * </pre>
   */
  public static abstract class DesignServiceImplBase
      implements io.grpc.BindableService, AsyncService {

    @java.lang.Override public final io.grpc.ServerServiceDefinition bindService() {
      return DesignServiceGrpc.bindService(this);
    }
  }

  /**
   * A stub to allow clients to do asynchronous rpc calls to service DesignService.
   * <pre>
   * This file defines DesignService, which keeps the designs a server holds (agni issues 1694, 1696).
   * A design is named "designs/{design}". It holds artifacts, each one source of the design such as a
   * schematic with its sheets, a board, or a BOM. It ties to no project, and a project lists it by
   * name. DesignViewService (design_view.proto) answers questions about a snapshot of a design instead.
   * A server holds designs in two kinds of place. The store named by `agni serve --store` keeps the
   * designs callers create as records, and `--uploads` keeps their files. Those designs can be changed
   * and deleted. Mounted folders declare designs too, and those are read-only. A design id is unique
   * across both. Nothing on this service names a folder, so each store decides how it keeps a design.
   * </pre>
   */
  public static final class DesignServiceStub
      extends io.grpc.stub.AbstractAsyncStub<DesignServiceStub> {
    private DesignServiceStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected DesignServiceStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new DesignServiceStub(channel, callOptions);
    }

    /**
     * <pre>
     * CreateDesign makes a new design with no artifacts. Its title, series, flatten_hierarchy and
     * intent come from `design`. An id any design already holds is ALREADY_EXISTS. A server started without
     * --store answers FAILED_PRECONDITION, and one without --uploads refuses an artifact's files the
     * same way.
     * </pre>
     */
    public void createDesign(io.github.panyam.agni.v1.webapi.CreateDesignRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Design> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getCreateDesignMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * GetDesign returns one design by resource name. An id two mounted folders both declare is
     * FAILED_PRECONDITION naming both, since answering with either could describe the wrong board.
     * </pre>
     */
    public void getDesign(io.github.panyam.agni.v1.webapi.GetDesignRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Design> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetDesignMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ListDesigns returns the designs this server holds, ordered by resource name.
     * </pre>
     */
    public void listDesigns(io.github.panyam.agni.v1.webapi.ListDesignsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListDesignsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListDesignsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * UpdateDesign changes a stored design's title, flatten_hierarchy, intent, read config, predecessor or
     * related links, the fields update_mask names. A design declared in a mounted folder is read-only, and a write to it is
     * FAILED_PRECONDITION.
     * </pre>
     */
    public void updateDesign(io.github.panyam.agni.v1.webapi.UpdateDesignRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Design> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getUpdateDesignMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * DeleteDesign removes a stored design and its artifacts. A project listing it keeps the name. A
     * design another names as its predecessor or a related design is FAILED_PRECONDITION, naming
     * them, unless the request forces it. A forced delete clears the link on each of them, records the
     * removed design there (removed_predecessor, removed_related), and then deletes (agni issue 2431).
     * To keep a design out of the way and every link working, archive it with UpdateDesign instead.
     * </pre>
     */
    public void deleteDesign(io.github.panyam.agni.v1.webapi.DeleteDesignRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getDeleteDesignMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * GetArtifact returns one artifact of a stored design.
     * </pre>
     */
    public void getArtifact(io.github.panyam.agni.v1.webapi.GetArtifactRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Artifact> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetArtifactMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ListArtifacts returns a design's artifacts, ordered by name. A mounted design has none, since its
     * folder names its files.
     * </pre>
     */
    public void listArtifacts(io.github.panyam.agni.v1.webapi.ListArtifactsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListArtifactsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListArtifactsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * UpdateArtifact replaces an artifact's whole file set in one write, so a reader sees the old files
     * or the new ones. With allow_missing it creates the artifact. Contents the server lacks are
     * FAILED_PRECONDITION with a BlobsMissing detail naming their hashes, and the caller sends them with
     * SnapshotService.UploadBlobs and asks again.
     * The server reads the files to find the artifact's type and entry. Files that make two designs
     * are INVALID_ARGUMENT. A write leaving the design with two netlists, two schematics and no netlist,
     * or two boards is FAILED_PRECONDITION, since the server could not tell which one analysis reads.
     * </pre>
     */
    public void updateArtifact(io.github.panyam.agni.v1.webapi.UpdateArtifactRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Artifact> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getUpdateArtifactMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * BatchUpdateArtifacts applies several UpdateArtifact requests to one design in one write, so the
     * design moves from its old artifacts to its new ones with no state in between. Any request failing
     * fails the batch, and nothing is written.
     * </pre>
     */
    public void batchUpdateArtifacts(io.github.panyam.agni.v1.webapi.BatchUpdateArtifactsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchUpdateArtifactsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getBatchUpdateArtifactsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ImportDesignFiles puts a folder's files into a design as its artifacts, grouped the way
     * ProposeDesigns groups a dropped folder (agni issue 1719). The file analysis reads, with every file
     * it reads, becomes one artifact, and each view of it, such as the board, becomes another. Each is
     * named for its type: netlist, schematic, board. All of them are written in one write, as
     * BatchUpdateArtifacts writes, creating or replacing each. A `design.yaml` or `project.yaml` among
     * the files is left out, since the server writes a design's descriptor itself. Files that make no
     * design, or more than one, are INVALID_ARGUMENT naming what they make. Contents the server lacks
     * are FAILED_PRECONDITION with a BlobsMissing detail, as UpdateArtifact reports them.
     * The server asks only for the files the design reads or keeps, and names the rest in the
     * detail's unread (agni issue 2204). It works that out from the contents it holds, so a folder can
     * take several rounds. A KiCad root sheet goes up in one round, and the child sheets it names in
     * the next. A client sends what each answer names and asks again until none is missing. A folder
     * of more files, or more bytes by the sizes it lists, than the server's --import-max-files or
     * --import-max-bytes is INVALID_ARGUMENT before any contents are asked for.
     * </pre>
     */
    public void importDesignFiles(io.github.panyam.agni.v1.webapi.ImportDesignFilesRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ImportDesignFilesResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getImportDesignFilesMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * GetPartsManifest answers what a design's parts hold (agni issue 2240). When a design is written,
     * the server turns each kind of its data into parts, the board's layers and each schematic sheet,
     * and the manifest says for each kind which version of the design's files its parts were made
     * from, whether they are done, and the catalog that lists them. name is
     * "designs/{design}/partsManifest". A design the server has not prepared answers an empty
     * manifest, and one whose server keeps no parts answers FAILED_PRECONDITION. ListParts lists the
     * parts themselves (agni issue 2265). The manifest keeps each producer's build state, which moves
     * to the design's operations with agni issue 2318.
     * </pre>
     */
    public void getPartsManifest(io.github.panyam.agni.v1.webapi.GetPartsManifestRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.PartsManifest> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetPartsManifestMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ListParts lists a design's parts (agni issue 2265): each board layer's geometry, keys and
     * features, the stack, the outline and the footprints, and each schematic sheet's drawing, with
     * what each is and where its bytes are. parent is "designs/{design}". A design the server has not
     * prepared lists none, and one whose server keeps no parts is FAILED_PRECONDITION.
     * </pre>
     */
    public void listParts(io.github.panyam.agni.v1.webapi.ListPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListPartsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListPartsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * GetPart answers one of a design's parts by its name, "designs/{design}/parts/{part}". A part
     * the design no longer has is NOT_FOUND.
     * </pre>
     */
    public void getPart(io.github.panyam.agni.v1.webapi.GetPartRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Part> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetPartMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * AddDesigns makes designs from boards in a mounted folder (agni issue 1736). The server proposes
     * the folder's designs as WorkspaceService.ProposeDesigns does, and a person picks which to add.
     * Each added design is a stored one: the server copies its files by hash, groups them into
     * artifacts as ImportDesignFiles does, and records each artifact's source in the mount. Its title,
     * series and intent come from the proposal and the request, so the server writes nothing into the
     * mount. A proposal the request does not name is not added.
     * A design keeps the symbol folders its design.yaml names under `symbols:` as artifacts of type
     * ARTIFACT_TYPE_SYMBOLS, copied by hash, so it reads alone (agni issue 1756). A design.yaml naming a
     * `params:` folder is refused, and names `datasheets:` services instead (agni issue 2523). When its design.yaml
     * extends a project, the server keeps that project's sections as the records a read config names
     * and its checking sections as a rule set, as `agni designs push` does (agni issues 2451, 2692). It
     * sets the design's read config to name them, so the project's own symbol folders are shared rather
     * than copied into each design, and a new series goes in the project that applies the rule set by
     * default. With validate_only the server answers
     * the designs it would make and writes nothing. A folder outside every mount is NOT_FOUND, an id a
     * design already holds is ALREADY_EXISTS, and a server with no --store or --uploads is
     * FAILED_PRECONDITION.
     * </pre>
     */
    public void addDesigns(io.github.panyam.agni.v1.webapi.AddDesignsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.AddDesignsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getAddDesignsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * DeleteArtifact removes one artifact. Removing the design's only netlist or schematic leaves the
     * design unable to be read until another is put.
     * </pre>
     */
    public void deleteArtifact(io.github.panyam.agni.v1.webapi.DeleteArtifactRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getDeleteArtifactMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * LinkArtifact points an artifact at a path in a mount, reads its files and keeps them by hash
     * (agni issue 1723). With allow_missing it creates the artifact, and it replaces an uploaded one.
     * A path naming a design's entry or companion takes the files a reader opens from it, grouped as
     * ImportDesignFiles groups a folder, so a KiCad root sheet brings its child sheets. A path naming a
     * folder takes every file under it. A ref that names a branch, or none, is followed and a sync
     * moves it. A tag or a commit is pinned. An unknown mount or path is NOT_FOUND, the uploads mount is
     * INVALID_ARGUMENT, and a source the server can't reach is UNAVAILABLE.
     * </pre>
     */
    public void linkArtifact(io.github.panyam.agni.v1.webapi.LinkArtifactRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Artifact> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getLinkArtifactMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * UnlinkArtifact makes a linked artifact an uploaded one. Its files stay as they are, and its
     * source becomes the uploads mount, so UpdateArtifact can replace them. An uploaded artifact is
     * returned unchanged.
     * </pre>
     */
    public void unlinkArtifact(io.github.panyam.agni.v1.webapi.UnlinkArtifactRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Artifact> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getUnlinkArtifactMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * SyncDesign brings a design's followed artifacts to their sources' current versions in one write
     * (agni issue 1723). Artifacts linked to one mount at one ref move to one version together. An
     * artifact whose version hasn't changed fetches nothing, and a pinned one is never moved. With
     * validate_only it reports what a sync would change and writes nothing.
     * </pre>
     */
    public void syncDesign(io.github.panyam.agni.v1.webapi.SyncDesignRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.SyncDesignResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getSyncDesignMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ListDesignRevisions returns a design's revisions, newest first (agni issue 1725). A revision is
     * the design's files as of one version of each linked source. By default it lists the ones the
     * server has read: one is kept each time a link or a sync reads a source, and each time a read
     * names the design at a ref, "designs/{design}&#64;{ref}". With source set it lists the tags, or a
     * branch's commits, of the repo the design links instead, read or not. A design with no linked
     * artifact has none.
     * </pre>
     */
    public void listDesignRevisions(io.github.panyam.agni.v1.webapi.ListDesignRevisionsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListDesignRevisionsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListDesignRevisionsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ImportDesign copies one commit of a GitHub repo into a stored design (agni issue 2036). The
     * server reads the repo through a GitHub connection the caller holds: their own when the server
     * signs people in, and the one connection everyone shares when it signs no one in. It pins every
     * artifact at the commit the ref names, and keeps the commit as a revision. Importing again at
     * another commit adds a revision to the same design. An import is open to every caller the server
     * lets in, and a read of it never reaches GitHub. With no connection that reads the repo, the
     * answer is FAILED_PRECONDITION with a ConnectGitHub detail naming where to connect one. A ref
     * the repo lacks is NOT_FOUND, and a folder making no design, or more than one, is
     * INVALID_ARGUMENT naming what it makes.
     * </pre>
     */
    public void importDesign(io.github.panyam.agni.v1.webapi.ImportDesignRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ImportDesignResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getImportDesignMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * CreateReport checks a stored design against rule sets and keeps the run as
     * "designs/{design}/reports/{report}" (agni issues 1704, 2451). The design reads under its read
     * config. The default rule sets of the project the request names apply first, else those of the
     * project its series names, then the rule sets the report names. The run is a full check of the
     * catalog they compose, as `agni check` with no --rule runs. A
     * report on a mounted design is FAILED_PRECONDITION, since only a stored design has the content
     * hash a report records. A server without --store answers FAILED_PRECONDITION.
     * </pre>
     */
    public void createReport(io.github.panyam.agni.v1.webapi.CreateReportRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Report> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getCreateReportMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * GetReport returns one report, and says whether the design, a record its read config named or a
     * rule set changed since it ran.
     * </pre>
     */
    public void getReport(io.github.panyam.agni.v1.webapi.GetReportRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Report> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetReportMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ListReports returns a design's reports, newest first, each saying what changed since it ran.
     * </pre>
     */
    public void listReports(io.github.panyam.agni.v1.webapi.ListReportsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListReportsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListReportsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * DeleteReport removes one report. DeleteDesign removes a design's reports with it.
     * </pre>
     */
    public void deleteReport(io.github.panyam.agni.v1.webapi.DeleteReportRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getDeleteReportMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * FreezeDesign marks a stored revision as shipped, and keeps a report on it as its ship report
     * (agni issue 2434). The report is the one the request names, or a new one run as CreateReport
     * runs it. Freezing pins each record of the ship report's read config at the version it read, so
     * the design reads the same from then on. Its rule sets stay followed, so GetShipDelta says what a
     * later rule change finds. A frozen design takes no artifact write, and no change but its title, its
     * related designs and being archived. Its next revision follows its project's read config again. A
     * design already frozen or archived, a report on another design, and a read config record that
     * changed after the report read it are FAILED_PRECONDITION.
     * </pre>
     */
    public void freezeDesign(io.github.panyam.agni.v1.webapi.FreezeDesignRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Design> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getFreezeDesignMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * GetShipDelta checks a frozen design again under its ship report's rule sets as they are now, with
     * its read config pinned, and returns the findings changed since. Each new finding names the rule set
     * changes that can have brought it. A design that is not frozen is FAILED_PRECONDITION.
     * </pre>
     */
    public void getShipDelta(io.github.panyam.agni.v1.webapi.GetShipDeltaRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ShipDelta> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetShipDeltaMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ListDatasheetWork lists the parts the stored designs need datasheet facts for (agni issue 2578),
     * so a person seeding the corpus starts with the parts the boards use. When the server prepares a
     * design, it runs the rules that read datasheet facts over it, under its read config and its
     * project's rule sets, and keeps the facts they asked for and the corpus lacked. This merges those
     * records across the designs the caller may read. Only the latest revision of each series counts,
     * unless all_revisions is set, and an archived design never does. A part the server's datasheet services now
     * have a spec for is left out, so a published spec leaves the list on the next read. Items are
     * ordered by how many checks each blocks, then by how many designs place it, then by part number.
     * A server with no --store, or one that prepares no designs, lists none.
     * </pre>
     */
    public void listDatasheetWork(io.github.panyam.agni.v1.webapi.ListDatasheetWorkRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListDatasheetWorkResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListDatasheetWorkMethod(), getCallOptions()), request, responseObserver);
    }
  }

  /**
   * A stub to allow clients to do synchronous rpc calls to service DesignService.
   * <pre>
   * This file defines DesignService, which keeps the designs a server holds (agni issues 1694, 1696).
   * A design is named "designs/{design}". It holds artifacts, each one source of the design such as a
   * schematic with its sheets, a board, or a BOM. It ties to no project, and a project lists it by
   * name. DesignViewService (design_view.proto) answers questions about a snapshot of a design instead.
   * A server holds designs in two kinds of place. The store named by `agni serve --store` keeps the
   * designs callers create as records, and `--uploads` keeps their files. Those designs can be changed
   * and deleted. Mounted folders declare designs too, and those are read-only. A design id is unique
   * across both. Nothing on this service names a folder, so each store decides how it keeps a design.
   * </pre>
   */
  public static final class DesignServiceBlockingV2Stub
      extends io.grpc.stub.AbstractBlockingStub<DesignServiceBlockingV2Stub> {
    private DesignServiceBlockingV2Stub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected DesignServiceBlockingV2Stub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new DesignServiceBlockingV2Stub(channel, callOptions);
    }

    /**
     * <pre>
     * CreateDesign makes a new design with no artifacts. Its title, series, flatten_hierarchy and
     * intent come from `design`. An id any design already holds is ALREADY_EXISTS. A server started without
     * --store answers FAILED_PRECONDITION, and one without --uploads refuses an artifact's files the
     * same way.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Design createDesign(io.github.panyam.agni.v1.webapi.CreateDesignRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getCreateDesignMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetDesign returns one design by resource name. An id two mounted folders both declare is
     * FAILED_PRECONDITION naming both, since answering with either could describe the wrong board.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Design getDesign(io.github.panyam.agni.v1.webapi.GetDesignRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetDesignMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListDesigns returns the designs this server holds, ordered by resource name.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListDesignsResponse listDesigns(io.github.panyam.agni.v1.webapi.ListDesignsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListDesignsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateDesign changes a stored design's title, flatten_hierarchy, intent, read config, predecessor or
     * related links, the fields update_mask names. A design declared in a mounted folder is read-only, and a write to it is
     * FAILED_PRECONDITION.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Design updateDesign(io.github.panyam.agni.v1.webapi.UpdateDesignRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getUpdateDesignMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteDesign removes a stored design and its artifacts. A project listing it keeps the name. A
     * design another names as its predecessor or a related design is FAILED_PRECONDITION, naming
     * them, unless the request forces it. A forced delete clears the link on each of them, records the
     * removed design there (removed_predecessor, removed_related), and then deletes (agni issue 2431).
     * To keep a design out of the way and every link working, archive it with UpdateDesign instead.
     * </pre>
     */
    public com.google.protobuf.Empty deleteDesign(io.github.panyam.agni.v1.webapi.DeleteDesignRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getDeleteDesignMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetArtifact returns one artifact of a stored design.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Artifact getArtifact(io.github.panyam.agni.v1.webapi.GetArtifactRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetArtifactMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListArtifacts returns a design's artifacts, ordered by name. A mounted design has none, since its
     * folder names its files.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListArtifactsResponse listArtifacts(io.github.panyam.agni.v1.webapi.ListArtifactsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListArtifactsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateArtifact replaces an artifact's whole file set in one write, so a reader sees the old files
     * or the new ones. With allow_missing it creates the artifact. Contents the server lacks are
     * FAILED_PRECONDITION with a BlobsMissing detail naming their hashes, and the caller sends them with
     * SnapshotService.UploadBlobs and asks again.
     * The server reads the files to find the artifact's type and entry. Files that make two designs
     * are INVALID_ARGUMENT. A write leaving the design with two netlists, two schematics and no netlist,
     * or two boards is FAILED_PRECONDITION, since the server could not tell which one analysis reads.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Artifact updateArtifact(io.github.panyam.agni.v1.webapi.UpdateArtifactRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getUpdateArtifactMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchUpdateArtifacts applies several UpdateArtifact requests to one design in one write, so the
     * design moves from its old artifacts to its new ones with no state in between. Any request failing
     * fails the batch, and nothing is written.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchUpdateArtifactsResponse batchUpdateArtifacts(io.github.panyam.agni.v1.webapi.BatchUpdateArtifactsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getBatchUpdateArtifactsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ImportDesignFiles puts a folder's files into a design as its artifacts, grouped the way
     * ProposeDesigns groups a dropped folder (agni issue 1719). The file analysis reads, with every file
     * it reads, becomes one artifact, and each view of it, such as the board, becomes another. Each is
     * named for its type: netlist, schematic, board. All of them are written in one write, as
     * BatchUpdateArtifacts writes, creating or replacing each. A `design.yaml` or `project.yaml` among
     * the files is left out, since the server writes a design's descriptor itself. Files that make no
     * design, or more than one, are INVALID_ARGUMENT naming what they make. Contents the server lacks
     * are FAILED_PRECONDITION with a BlobsMissing detail, as UpdateArtifact reports them.
     * The server asks only for the files the design reads or keeps, and names the rest in the
     * detail's unread (agni issue 2204). It works that out from the contents it holds, so a folder can
     * take several rounds. A KiCad root sheet goes up in one round, and the child sheets it names in
     * the next. A client sends what each answer names and asks again until none is missing. A folder
     * of more files, or more bytes by the sizes it lists, than the server's --import-max-files or
     * --import-max-bytes is INVALID_ARGUMENT before any contents are asked for.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ImportDesignFilesResponse importDesignFiles(io.github.panyam.agni.v1.webapi.ImportDesignFilesRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getImportDesignFilesMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetPartsManifest answers what a design's parts hold (agni issue 2240). When a design is written,
     * the server turns each kind of its data into parts, the board's layers and each schematic sheet,
     * and the manifest says for each kind which version of the design's files its parts were made
     * from, whether they are done, and the catalog that lists them. name is
     * "designs/{design}/partsManifest". A design the server has not prepared answers an empty
     * manifest, and one whose server keeps no parts answers FAILED_PRECONDITION. ListParts lists the
     * parts themselves (agni issue 2265). The manifest keeps each producer's build state, which moves
     * to the design's operations with agni issue 2318.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.PartsManifest getPartsManifest(io.github.panyam.agni.v1.webapi.GetPartsManifestRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetPartsManifestMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListParts lists a design's parts (agni issue 2265): each board layer's geometry, keys and
     * features, the stack, the outline and the footprints, and each schematic sheet's drawing, with
     * what each is and where its bytes are. parent is "designs/{design}". A design the server has not
     * prepared lists none, and one whose server keeps no parts is FAILED_PRECONDITION.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListPartsResponse listParts(io.github.panyam.agni.v1.webapi.ListPartsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListPartsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetPart answers one of a design's parts by its name, "designs/{design}/parts/{part}". A part
     * the design no longer has is NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Part getPart(io.github.panyam.agni.v1.webapi.GetPartRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetPartMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * AddDesigns makes designs from boards in a mounted folder (agni issue 1736). The server proposes
     * the folder's designs as WorkspaceService.ProposeDesigns does, and a person picks which to add.
     * Each added design is a stored one: the server copies its files by hash, groups them into
     * artifacts as ImportDesignFiles does, and records each artifact's source in the mount. Its title,
     * series and intent come from the proposal and the request, so the server writes nothing into the
     * mount. A proposal the request does not name is not added.
     * A design keeps the symbol folders its design.yaml names under `symbols:` as artifacts of type
     * ARTIFACT_TYPE_SYMBOLS, copied by hash, so it reads alone (agni issue 1756). A design.yaml naming a
     * `params:` folder is refused, and names `datasheets:` services instead (agni issue 2523). When its design.yaml
     * extends a project, the server keeps that project's sections as the records a read config names
     * and its checking sections as a rule set, as `agni designs push` does (agni issues 2451, 2692). It
     * sets the design's read config to name them, so the project's own symbol folders are shared rather
     * than copied into each design, and a new series goes in the project that applies the rule set by
     * default. With validate_only the server answers
     * the designs it would make and writes nothing. A folder outside every mount is NOT_FOUND, an id a
     * design already holds is ALREADY_EXISTS, and a server with no --store or --uploads is
     * FAILED_PRECONDITION.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.AddDesignsResponse addDesigns(io.github.panyam.agni.v1.webapi.AddDesignsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getAddDesignsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteArtifact removes one artifact. Removing the design's only netlist or schematic leaves the
     * design unable to be read until another is put.
     * </pre>
     */
    public com.google.protobuf.Empty deleteArtifact(io.github.panyam.agni.v1.webapi.DeleteArtifactRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getDeleteArtifactMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * LinkArtifact points an artifact at a path in a mount, reads its files and keeps them by hash
     * (agni issue 1723). With allow_missing it creates the artifact, and it replaces an uploaded one.
     * A path naming a design's entry or companion takes the files a reader opens from it, grouped as
     * ImportDesignFiles groups a folder, so a KiCad root sheet brings its child sheets. A path naming a
     * folder takes every file under it. A ref that names a branch, or none, is followed and a sync
     * moves it. A tag or a commit is pinned. An unknown mount or path is NOT_FOUND, the uploads mount is
     * INVALID_ARGUMENT, and a source the server can't reach is UNAVAILABLE.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Artifact linkArtifact(io.github.panyam.agni.v1.webapi.LinkArtifactRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getLinkArtifactMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UnlinkArtifact makes a linked artifact an uploaded one. Its files stay as they are, and its
     * source becomes the uploads mount, so UpdateArtifact can replace them. An uploaded artifact is
     * returned unchanged.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Artifact unlinkArtifact(io.github.panyam.agni.v1.webapi.UnlinkArtifactRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getUnlinkArtifactMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * SyncDesign brings a design's followed artifacts to their sources' current versions in one write
     * (agni issue 1723). Artifacts linked to one mount at one ref move to one version together. An
     * artifact whose version hasn't changed fetches nothing, and a pinned one is never moved. With
     * validate_only it reports what a sync would change and writes nothing.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.SyncDesignResponse syncDesign(io.github.panyam.agni.v1.webapi.SyncDesignRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getSyncDesignMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListDesignRevisions returns a design's revisions, newest first (agni issue 1725). A revision is
     * the design's files as of one version of each linked source. By default it lists the ones the
     * server has read: one is kept each time a link or a sync reads a source, and each time a read
     * names the design at a ref, "designs/{design}&#64;{ref}". With source set it lists the tags, or a
     * branch's commits, of the repo the design links instead, read or not. A design with no linked
     * artifact has none.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListDesignRevisionsResponse listDesignRevisions(io.github.panyam.agni.v1.webapi.ListDesignRevisionsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListDesignRevisionsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ImportDesign copies one commit of a GitHub repo into a stored design (agni issue 2036). The
     * server reads the repo through a GitHub connection the caller holds: their own when the server
     * signs people in, and the one connection everyone shares when it signs no one in. It pins every
     * artifact at the commit the ref names, and keeps the commit as a revision. Importing again at
     * another commit adds a revision to the same design. An import is open to every caller the server
     * lets in, and a read of it never reaches GitHub. With no connection that reads the repo, the
     * answer is FAILED_PRECONDITION with a ConnectGitHub detail naming where to connect one. A ref
     * the repo lacks is NOT_FOUND, and a folder making no design, or more than one, is
     * INVALID_ARGUMENT naming what it makes.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ImportDesignResponse importDesign(io.github.panyam.agni.v1.webapi.ImportDesignRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getImportDesignMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * CreateReport checks a stored design against rule sets and keeps the run as
     * "designs/{design}/reports/{report}" (agni issues 1704, 2451). The design reads under its read
     * config. The default rule sets of the project the request names apply first, else those of the
     * project its series names, then the rule sets the report names. The run is a full check of the
     * catalog they compose, as `agni check` with no --rule runs. A
     * report on a mounted design is FAILED_PRECONDITION, since only a stored design has the content
     * hash a report records. A server without --store answers FAILED_PRECONDITION.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Report createReport(io.github.panyam.agni.v1.webapi.CreateReportRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getCreateReportMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetReport returns one report, and says whether the design, a record its read config named or a
     * rule set changed since it ran.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Report getReport(io.github.panyam.agni.v1.webapi.GetReportRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetReportMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListReports returns a design's reports, newest first, each saying what changed since it ran.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListReportsResponse listReports(io.github.panyam.agni.v1.webapi.ListReportsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListReportsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteReport removes one report. DeleteDesign removes a design's reports with it.
     * </pre>
     */
    public com.google.protobuf.Empty deleteReport(io.github.panyam.agni.v1.webapi.DeleteReportRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getDeleteReportMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * FreezeDesign marks a stored revision as shipped, and keeps a report on it as its ship report
     * (agni issue 2434). The report is the one the request names, or a new one run as CreateReport
     * runs it. Freezing pins each record of the ship report's read config at the version it read, so
     * the design reads the same from then on. Its rule sets stay followed, so GetShipDelta says what a
     * later rule change finds. A frozen design takes no artifact write, and no change but its title, its
     * related designs and being archived. Its next revision follows its project's read config again. A
     * design already frozen or archived, a report on another design, and a read config record that
     * changed after the report read it are FAILED_PRECONDITION.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Design freezeDesign(io.github.panyam.agni.v1.webapi.FreezeDesignRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getFreezeDesignMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetShipDelta checks a frozen design again under its ship report's rule sets as they are now, with
     * its read config pinned, and returns the findings changed since. Each new finding names the rule set
     * changes that can have brought it. A design that is not frozen is FAILED_PRECONDITION.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ShipDelta getShipDelta(io.github.panyam.agni.v1.webapi.GetShipDeltaRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetShipDeltaMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListDatasheetWork lists the parts the stored designs need datasheet facts for (agni issue 2578),
     * so a person seeding the corpus starts with the parts the boards use. When the server prepares a
     * design, it runs the rules that read datasheet facts over it, under its read config and its
     * project's rule sets, and keeps the facts they asked for and the corpus lacked. This merges those
     * records across the designs the caller may read. Only the latest revision of each series counts,
     * unless all_revisions is set, and an archived design never does. A part the server's datasheet services now
     * have a spec for is left out, so a published spec leaves the list on the next read. Items are
     * ordered by how many checks each blocks, then by how many designs place it, then by part number.
     * A server with no --store, or one that prepares no designs, lists none.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListDatasheetWorkResponse listDatasheetWork(io.github.panyam.agni.v1.webapi.ListDatasheetWorkRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListDatasheetWorkMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do limited synchronous rpc calls to service DesignService.
   * <pre>
   * This file defines DesignService, which keeps the designs a server holds (agni issues 1694, 1696).
   * A design is named "designs/{design}". It holds artifacts, each one source of the design such as a
   * schematic with its sheets, a board, or a BOM. It ties to no project, and a project lists it by
   * name. DesignViewService (design_view.proto) answers questions about a snapshot of a design instead.
   * A server holds designs in two kinds of place. The store named by `agni serve --store` keeps the
   * designs callers create as records, and `--uploads` keeps their files. Those designs can be changed
   * and deleted. Mounted folders declare designs too, and those are read-only. A design id is unique
   * across both. Nothing on this service names a folder, so each store decides how it keeps a design.
   * </pre>
   */
  public static final class DesignServiceBlockingStub
      extends io.grpc.stub.AbstractBlockingStub<DesignServiceBlockingStub> {
    private DesignServiceBlockingStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected DesignServiceBlockingStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new DesignServiceBlockingStub(channel, callOptions);
    }

    /**
     * <pre>
     * CreateDesign makes a new design with no artifacts. Its title, series, flatten_hierarchy and
     * intent come from `design`. An id any design already holds is ALREADY_EXISTS. A server started without
     * --store answers FAILED_PRECONDITION, and one without --uploads refuses an artifact's files the
     * same way.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Design createDesign(io.github.panyam.agni.v1.webapi.CreateDesignRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getCreateDesignMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetDesign returns one design by resource name. An id two mounted folders both declare is
     * FAILED_PRECONDITION naming both, since answering with either could describe the wrong board.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Design getDesign(io.github.panyam.agni.v1.webapi.GetDesignRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetDesignMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListDesigns returns the designs this server holds, ordered by resource name.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListDesignsResponse listDesigns(io.github.panyam.agni.v1.webapi.ListDesignsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListDesignsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateDesign changes a stored design's title, flatten_hierarchy, intent, read config, predecessor or
     * related links, the fields update_mask names. A design declared in a mounted folder is read-only, and a write to it is
     * FAILED_PRECONDITION.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Design updateDesign(io.github.panyam.agni.v1.webapi.UpdateDesignRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getUpdateDesignMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteDesign removes a stored design and its artifacts. A project listing it keeps the name. A
     * design another names as its predecessor or a related design is FAILED_PRECONDITION, naming
     * them, unless the request forces it. A forced delete clears the link on each of them, records the
     * removed design there (removed_predecessor, removed_related), and then deletes (agni issue 2431).
     * To keep a design out of the way and every link working, archive it with UpdateDesign instead.
     * </pre>
     */
    public com.google.protobuf.Empty deleteDesign(io.github.panyam.agni.v1.webapi.DeleteDesignRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getDeleteDesignMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetArtifact returns one artifact of a stored design.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Artifact getArtifact(io.github.panyam.agni.v1.webapi.GetArtifactRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetArtifactMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListArtifacts returns a design's artifacts, ordered by name. A mounted design has none, since its
     * folder names its files.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListArtifactsResponse listArtifacts(io.github.panyam.agni.v1.webapi.ListArtifactsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListArtifactsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateArtifact replaces an artifact's whole file set in one write, so a reader sees the old files
     * or the new ones. With allow_missing it creates the artifact. Contents the server lacks are
     * FAILED_PRECONDITION with a BlobsMissing detail naming their hashes, and the caller sends them with
     * SnapshotService.UploadBlobs and asks again.
     * The server reads the files to find the artifact's type and entry. Files that make two designs
     * are INVALID_ARGUMENT. A write leaving the design with two netlists, two schematics and no netlist,
     * or two boards is FAILED_PRECONDITION, since the server could not tell which one analysis reads.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Artifact updateArtifact(io.github.panyam.agni.v1.webapi.UpdateArtifactRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getUpdateArtifactMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchUpdateArtifacts applies several UpdateArtifact requests to one design in one write, so the
     * design moves from its old artifacts to its new ones with no state in between. Any request failing
     * fails the batch, and nothing is written.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchUpdateArtifactsResponse batchUpdateArtifacts(io.github.panyam.agni.v1.webapi.BatchUpdateArtifactsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getBatchUpdateArtifactsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ImportDesignFiles puts a folder's files into a design as its artifacts, grouped the way
     * ProposeDesigns groups a dropped folder (agni issue 1719). The file analysis reads, with every file
     * it reads, becomes one artifact, and each view of it, such as the board, becomes another. Each is
     * named for its type: netlist, schematic, board. All of them are written in one write, as
     * BatchUpdateArtifacts writes, creating or replacing each. A `design.yaml` or `project.yaml` among
     * the files is left out, since the server writes a design's descriptor itself. Files that make no
     * design, or more than one, are INVALID_ARGUMENT naming what they make. Contents the server lacks
     * are FAILED_PRECONDITION with a BlobsMissing detail, as UpdateArtifact reports them.
     * The server asks only for the files the design reads or keeps, and names the rest in the
     * detail's unread (agni issue 2204). It works that out from the contents it holds, so a folder can
     * take several rounds. A KiCad root sheet goes up in one round, and the child sheets it names in
     * the next. A client sends what each answer names and asks again until none is missing. A folder
     * of more files, or more bytes by the sizes it lists, than the server's --import-max-files or
     * --import-max-bytes is INVALID_ARGUMENT before any contents are asked for.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ImportDesignFilesResponse importDesignFiles(io.github.panyam.agni.v1.webapi.ImportDesignFilesRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getImportDesignFilesMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetPartsManifest answers what a design's parts hold (agni issue 2240). When a design is written,
     * the server turns each kind of its data into parts, the board's layers and each schematic sheet,
     * and the manifest says for each kind which version of the design's files its parts were made
     * from, whether they are done, and the catalog that lists them. name is
     * "designs/{design}/partsManifest". A design the server has not prepared answers an empty
     * manifest, and one whose server keeps no parts answers FAILED_PRECONDITION. ListParts lists the
     * parts themselves (agni issue 2265). The manifest keeps each producer's build state, which moves
     * to the design's operations with agni issue 2318.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.PartsManifest getPartsManifest(io.github.panyam.agni.v1.webapi.GetPartsManifestRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetPartsManifestMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListParts lists a design's parts (agni issue 2265): each board layer's geometry, keys and
     * features, the stack, the outline and the footprints, and each schematic sheet's drawing, with
     * what each is and where its bytes are. parent is "designs/{design}". A design the server has not
     * prepared lists none, and one whose server keeps no parts is FAILED_PRECONDITION.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListPartsResponse listParts(io.github.panyam.agni.v1.webapi.ListPartsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListPartsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetPart answers one of a design's parts by its name, "designs/{design}/parts/{part}". A part
     * the design no longer has is NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Part getPart(io.github.panyam.agni.v1.webapi.GetPartRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetPartMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * AddDesigns makes designs from boards in a mounted folder (agni issue 1736). The server proposes
     * the folder's designs as WorkspaceService.ProposeDesigns does, and a person picks which to add.
     * Each added design is a stored one: the server copies its files by hash, groups them into
     * artifacts as ImportDesignFiles does, and records each artifact's source in the mount. Its title,
     * series and intent come from the proposal and the request, so the server writes nothing into the
     * mount. A proposal the request does not name is not added.
     * A design keeps the symbol folders its design.yaml names under `symbols:` as artifacts of type
     * ARTIFACT_TYPE_SYMBOLS, copied by hash, so it reads alone (agni issue 1756). A design.yaml naming a
     * `params:` folder is refused, and names `datasheets:` services instead (agni issue 2523). When its design.yaml
     * extends a project, the server keeps that project's sections as the records a read config names
     * and its checking sections as a rule set, as `agni designs push` does (agni issues 2451, 2692). It
     * sets the design's read config to name them, so the project's own symbol folders are shared rather
     * than copied into each design, and a new series goes in the project that applies the rule set by
     * default. With validate_only the server answers
     * the designs it would make and writes nothing. A folder outside every mount is NOT_FOUND, an id a
     * design already holds is ALREADY_EXISTS, and a server with no --store or --uploads is
     * FAILED_PRECONDITION.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.AddDesignsResponse addDesigns(io.github.panyam.agni.v1.webapi.AddDesignsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getAddDesignsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteArtifact removes one artifact. Removing the design's only netlist or schematic leaves the
     * design unable to be read until another is put.
     * </pre>
     */
    public com.google.protobuf.Empty deleteArtifact(io.github.panyam.agni.v1.webapi.DeleteArtifactRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getDeleteArtifactMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * LinkArtifact points an artifact at a path in a mount, reads its files and keeps them by hash
     * (agni issue 1723). With allow_missing it creates the artifact, and it replaces an uploaded one.
     * A path naming a design's entry or companion takes the files a reader opens from it, grouped as
     * ImportDesignFiles groups a folder, so a KiCad root sheet brings its child sheets. A path naming a
     * folder takes every file under it. A ref that names a branch, or none, is followed and a sync
     * moves it. A tag or a commit is pinned. An unknown mount or path is NOT_FOUND, the uploads mount is
     * INVALID_ARGUMENT, and a source the server can't reach is UNAVAILABLE.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Artifact linkArtifact(io.github.panyam.agni.v1.webapi.LinkArtifactRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getLinkArtifactMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UnlinkArtifact makes a linked artifact an uploaded one. Its files stay as they are, and its
     * source becomes the uploads mount, so UpdateArtifact can replace them. An uploaded artifact is
     * returned unchanged.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Artifact unlinkArtifact(io.github.panyam.agni.v1.webapi.UnlinkArtifactRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getUnlinkArtifactMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * SyncDesign brings a design's followed artifacts to their sources' current versions in one write
     * (agni issue 1723). Artifacts linked to one mount at one ref move to one version together. An
     * artifact whose version hasn't changed fetches nothing, and a pinned one is never moved. With
     * validate_only it reports what a sync would change and writes nothing.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.SyncDesignResponse syncDesign(io.github.panyam.agni.v1.webapi.SyncDesignRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getSyncDesignMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListDesignRevisions returns a design's revisions, newest first (agni issue 1725). A revision is
     * the design's files as of one version of each linked source. By default it lists the ones the
     * server has read: one is kept each time a link or a sync reads a source, and each time a read
     * names the design at a ref, "designs/{design}&#64;{ref}". With source set it lists the tags, or a
     * branch's commits, of the repo the design links instead, read or not. A design with no linked
     * artifact has none.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListDesignRevisionsResponse listDesignRevisions(io.github.panyam.agni.v1.webapi.ListDesignRevisionsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListDesignRevisionsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ImportDesign copies one commit of a GitHub repo into a stored design (agni issue 2036). The
     * server reads the repo through a GitHub connection the caller holds: their own when the server
     * signs people in, and the one connection everyone shares when it signs no one in. It pins every
     * artifact at the commit the ref names, and keeps the commit as a revision. Importing again at
     * another commit adds a revision to the same design. An import is open to every caller the server
     * lets in, and a read of it never reaches GitHub. With no connection that reads the repo, the
     * answer is FAILED_PRECONDITION with a ConnectGitHub detail naming where to connect one. A ref
     * the repo lacks is NOT_FOUND, and a folder making no design, or more than one, is
     * INVALID_ARGUMENT naming what it makes.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ImportDesignResponse importDesign(io.github.panyam.agni.v1.webapi.ImportDesignRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getImportDesignMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * CreateReport checks a stored design against rule sets and keeps the run as
     * "designs/{design}/reports/{report}" (agni issues 1704, 2451). The design reads under its read
     * config. The default rule sets of the project the request names apply first, else those of the
     * project its series names, then the rule sets the report names. The run is a full check of the
     * catalog they compose, as `agni check` with no --rule runs. A
     * report on a mounted design is FAILED_PRECONDITION, since only a stored design has the content
     * hash a report records. A server without --store answers FAILED_PRECONDITION.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Report createReport(io.github.panyam.agni.v1.webapi.CreateReportRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getCreateReportMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetReport returns one report, and says whether the design, a record its read config named or a
     * rule set changed since it ran.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Report getReport(io.github.panyam.agni.v1.webapi.GetReportRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetReportMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListReports returns a design's reports, newest first, each saying what changed since it ran.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListReportsResponse listReports(io.github.panyam.agni.v1.webapi.ListReportsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListReportsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteReport removes one report. DeleteDesign removes a design's reports with it.
     * </pre>
     */
    public com.google.protobuf.Empty deleteReport(io.github.panyam.agni.v1.webapi.DeleteReportRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getDeleteReportMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * FreezeDesign marks a stored revision as shipped, and keeps a report on it as its ship report
     * (agni issue 2434). The report is the one the request names, or a new one run as CreateReport
     * runs it. Freezing pins each record of the ship report's read config at the version it read, so
     * the design reads the same from then on. Its rule sets stay followed, so GetShipDelta says what a
     * later rule change finds. A frozen design takes no artifact write, and no change but its title, its
     * related designs and being archived. Its next revision follows its project's read config again. A
     * design already frozen or archived, a report on another design, and a read config record that
     * changed after the report read it are FAILED_PRECONDITION.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Design freezeDesign(io.github.panyam.agni.v1.webapi.FreezeDesignRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getFreezeDesignMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetShipDelta checks a frozen design again under its ship report's rule sets as they are now, with
     * its read config pinned, and returns the findings changed since. Each new finding names the rule set
     * changes that can have brought it. A design that is not frozen is FAILED_PRECONDITION.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ShipDelta getShipDelta(io.github.panyam.agni.v1.webapi.GetShipDeltaRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetShipDeltaMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListDatasheetWork lists the parts the stored designs need datasheet facts for (agni issue 2578),
     * so a person seeding the corpus starts with the parts the boards use. When the server prepares a
     * design, it runs the rules that read datasheet facts over it, under its read config and its
     * project's rule sets, and keeps the facts they asked for and the corpus lacked. This merges those
     * records across the designs the caller may read. Only the latest revision of each series counts,
     * unless all_revisions is set, and an archived design never does. A part the server's datasheet services now
     * have a spec for is left out, so a published spec leaves the list on the next read. Items are
     * ordered by how many checks each blocks, then by how many designs place it, then by part number.
     * A server with no --store, or one that prepares no designs, lists none.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListDatasheetWorkResponse listDatasheetWork(io.github.panyam.agni.v1.webapi.ListDatasheetWorkRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListDatasheetWorkMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do ListenableFuture-style rpc calls to service DesignService.
   * <pre>
   * This file defines DesignService, which keeps the designs a server holds (agni issues 1694, 1696).
   * A design is named "designs/{design}". It holds artifacts, each one source of the design such as a
   * schematic with its sheets, a board, or a BOM. It ties to no project, and a project lists it by
   * name. DesignViewService (design_view.proto) answers questions about a snapshot of a design instead.
   * A server holds designs in two kinds of place. The store named by `agni serve --store` keeps the
   * designs callers create as records, and `--uploads` keeps their files. Those designs can be changed
   * and deleted. Mounted folders declare designs too, and those are read-only. A design id is unique
   * across both. Nothing on this service names a folder, so each store decides how it keeps a design.
   * </pre>
   */
  public static final class DesignServiceFutureStub
      extends io.grpc.stub.AbstractFutureStub<DesignServiceFutureStub> {
    private DesignServiceFutureStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected DesignServiceFutureStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new DesignServiceFutureStub(channel, callOptions);
    }

    /**
     * <pre>
     * CreateDesign makes a new design with no artifacts. Its title, series, flatten_hierarchy and
     * intent come from `design`. An id any design already holds is ALREADY_EXISTS. A server started without
     * --store answers FAILED_PRECONDITION, and one without --uploads refuses an artifact's files the
     * same way.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Design> createDesign(
        io.github.panyam.agni.v1.webapi.CreateDesignRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getCreateDesignMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * GetDesign returns one design by resource name. An id two mounted folders both declare is
     * FAILED_PRECONDITION naming both, since answering with either could describe the wrong board.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Design> getDesign(
        io.github.panyam.agni.v1.webapi.GetDesignRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetDesignMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ListDesigns returns the designs this server holds, ordered by resource name.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListDesignsResponse> listDesigns(
        io.github.panyam.agni.v1.webapi.ListDesignsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListDesignsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * UpdateDesign changes a stored design's title, flatten_hierarchy, intent, read config, predecessor or
     * related links, the fields update_mask names. A design declared in a mounted folder is read-only, and a write to it is
     * FAILED_PRECONDITION.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Design> updateDesign(
        io.github.panyam.agni.v1.webapi.UpdateDesignRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getUpdateDesignMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * DeleteDesign removes a stored design and its artifacts. A project listing it keeps the name. A
     * design another names as its predecessor or a related design is FAILED_PRECONDITION, naming
     * them, unless the request forces it. A forced delete clears the link on each of them, records the
     * removed design there (removed_predecessor, removed_related), and then deletes (agni issue 2431).
     * To keep a design out of the way and every link working, archive it with UpdateDesign instead.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<com.google.protobuf.Empty> deleteDesign(
        io.github.panyam.agni.v1.webapi.DeleteDesignRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getDeleteDesignMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * GetArtifact returns one artifact of a stored design.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Artifact> getArtifact(
        io.github.panyam.agni.v1.webapi.GetArtifactRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetArtifactMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ListArtifacts returns a design's artifacts, ordered by name. A mounted design has none, since its
     * folder names its files.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListArtifactsResponse> listArtifacts(
        io.github.panyam.agni.v1.webapi.ListArtifactsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListArtifactsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * UpdateArtifact replaces an artifact's whole file set in one write, so a reader sees the old files
     * or the new ones. With allow_missing it creates the artifact. Contents the server lacks are
     * FAILED_PRECONDITION with a BlobsMissing detail naming their hashes, and the caller sends them with
     * SnapshotService.UploadBlobs and asks again.
     * The server reads the files to find the artifact's type and entry. Files that make two designs
     * are INVALID_ARGUMENT. A write leaving the design with two netlists, two schematics and no netlist,
     * or two boards is FAILED_PRECONDITION, since the server could not tell which one analysis reads.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Artifact> updateArtifact(
        io.github.panyam.agni.v1.webapi.UpdateArtifactRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getUpdateArtifactMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * BatchUpdateArtifacts applies several UpdateArtifact requests to one design in one write, so the
     * design moves from its old artifacts to its new ones with no state in between. Any request failing
     * fails the batch, and nothing is written.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.BatchUpdateArtifactsResponse> batchUpdateArtifacts(
        io.github.panyam.agni.v1.webapi.BatchUpdateArtifactsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getBatchUpdateArtifactsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ImportDesignFiles puts a folder's files into a design as its artifacts, grouped the way
     * ProposeDesigns groups a dropped folder (agni issue 1719). The file analysis reads, with every file
     * it reads, becomes one artifact, and each view of it, such as the board, becomes another. Each is
     * named for its type: netlist, schematic, board. All of them are written in one write, as
     * BatchUpdateArtifacts writes, creating or replacing each. A `design.yaml` or `project.yaml` among
     * the files is left out, since the server writes a design's descriptor itself. Files that make no
     * design, or more than one, are INVALID_ARGUMENT naming what they make. Contents the server lacks
     * are FAILED_PRECONDITION with a BlobsMissing detail, as UpdateArtifact reports them.
     * The server asks only for the files the design reads or keeps, and names the rest in the
     * detail's unread (agni issue 2204). It works that out from the contents it holds, so a folder can
     * take several rounds. A KiCad root sheet goes up in one round, and the child sheets it names in
     * the next. A client sends what each answer names and asks again until none is missing. A folder
     * of more files, or more bytes by the sizes it lists, than the server's --import-max-files or
     * --import-max-bytes is INVALID_ARGUMENT before any contents are asked for.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ImportDesignFilesResponse> importDesignFiles(
        io.github.panyam.agni.v1.webapi.ImportDesignFilesRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getImportDesignFilesMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * GetPartsManifest answers what a design's parts hold (agni issue 2240). When a design is written,
     * the server turns each kind of its data into parts, the board's layers and each schematic sheet,
     * and the manifest says for each kind which version of the design's files its parts were made
     * from, whether they are done, and the catalog that lists them. name is
     * "designs/{design}/partsManifest". A design the server has not prepared answers an empty
     * manifest, and one whose server keeps no parts answers FAILED_PRECONDITION. ListParts lists the
     * parts themselves (agni issue 2265). The manifest keeps each producer's build state, which moves
     * to the design's operations with agni issue 2318.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.PartsManifest> getPartsManifest(
        io.github.panyam.agni.v1.webapi.GetPartsManifestRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetPartsManifestMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ListParts lists a design's parts (agni issue 2265): each board layer's geometry, keys and
     * features, the stack, the outline and the footprints, and each schematic sheet's drawing, with
     * what each is and where its bytes are. parent is "designs/{design}". A design the server has not
     * prepared lists none, and one whose server keeps no parts is FAILED_PRECONDITION.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListPartsResponse> listParts(
        io.github.panyam.agni.v1.webapi.ListPartsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListPartsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * GetPart answers one of a design's parts by its name, "designs/{design}/parts/{part}". A part
     * the design no longer has is NOT_FOUND.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Part> getPart(
        io.github.panyam.agni.v1.webapi.GetPartRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetPartMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * AddDesigns makes designs from boards in a mounted folder (agni issue 1736). The server proposes
     * the folder's designs as WorkspaceService.ProposeDesigns does, and a person picks which to add.
     * Each added design is a stored one: the server copies its files by hash, groups them into
     * artifacts as ImportDesignFiles does, and records each artifact's source in the mount. Its title,
     * series and intent come from the proposal and the request, so the server writes nothing into the
     * mount. A proposal the request does not name is not added.
     * A design keeps the symbol folders its design.yaml names under `symbols:` as artifacts of type
     * ARTIFACT_TYPE_SYMBOLS, copied by hash, so it reads alone (agni issue 1756). A design.yaml naming a
     * `params:` folder is refused, and names `datasheets:` services instead (agni issue 2523). When its design.yaml
     * extends a project, the server keeps that project's sections as the records a read config names
     * and its checking sections as a rule set, as `agni designs push` does (agni issues 2451, 2692). It
     * sets the design's read config to name them, so the project's own symbol folders are shared rather
     * than copied into each design, and a new series goes in the project that applies the rule set by
     * default. With validate_only the server answers
     * the designs it would make and writes nothing. A folder outside every mount is NOT_FOUND, an id a
     * design already holds is ALREADY_EXISTS, and a server with no --store or --uploads is
     * FAILED_PRECONDITION.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.AddDesignsResponse> addDesigns(
        io.github.panyam.agni.v1.webapi.AddDesignsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getAddDesignsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * DeleteArtifact removes one artifact. Removing the design's only netlist or schematic leaves the
     * design unable to be read until another is put.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<com.google.protobuf.Empty> deleteArtifact(
        io.github.panyam.agni.v1.webapi.DeleteArtifactRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getDeleteArtifactMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * LinkArtifact points an artifact at a path in a mount, reads its files and keeps them by hash
     * (agni issue 1723). With allow_missing it creates the artifact, and it replaces an uploaded one.
     * A path naming a design's entry or companion takes the files a reader opens from it, grouped as
     * ImportDesignFiles groups a folder, so a KiCad root sheet brings its child sheets. A path naming a
     * folder takes every file under it. A ref that names a branch, or none, is followed and a sync
     * moves it. A tag or a commit is pinned. An unknown mount or path is NOT_FOUND, the uploads mount is
     * INVALID_ARGUMENT, and a source the server can't reach is UNAVAILABLE.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Artifact> linkArtifact(
        io.github.panyam.agni.v1.webapi.LinkArtifactRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getLinkArtifactMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * UnlinkArtifact makes a linked artifact an uploaded one. Its files stay as they are, and its
     * source becomes the uploads mount, so UpdateArtifact can replace them. An uploaded artifact is
     * returned unchanged.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Artifact> unlinkArtifact(
        io.github.panyam.agni.v1.webapi.UnlinkArtifactRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getUnlinkArtifactMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * SyncDesign brings a design's followed artifacts to their sources' current versions in one write
     * (agni issue 1723). Artifacts linked to one mount at one ref move to one version together. An
     * artifact whose version hasn't changed fetches nothing, and a pinned one is never moved. With
     * validate_only it reports what a sync would change and writes nothing.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.SyncDesignResponse> syncDesign(
        io.github.panyam.agni.v1.webapi.SyncDesignRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getSyncDesignMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ListDesignRevisions returns a design's revisions, newest first (agni issue 1725). A revision is
     * the design's files as of one version of each linked source. By default it lists the ones the
     * server has read: one is kept each time a link or a sync reads a source, and each time a read
     * names the design at a ref, "designs/{design}&#64;{ref}". With source set it lists the tags, or a
     * branch's commits, of the repo the design links instead, read or not. A design with no linked
     * artifact has none.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListDesignRevisionsResponse> listDesignRevisions(
        io.github.panyam.agni.v1.webapi.ListDesignRevisionsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListDesignRevisionsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ImportDesign copies one commit of a GitHub repo into a stored design (agni issue 2036). The
     * server reads the repo through a GitHub connection the caller holds: their own when the server
     * signs people in, and the one connection everyone shares when it signs no one in. It pins every
     * artifact at the commit the ref names, and keeps the commit as a revision. Importing again at
     * another commit adds a revision to the same design. An import is open to every caller the server
     * lets in, and a read of it never reaches GitHub. With no connection that reads the repo, the
     * answer is FAILED_PRECONDITION with a ConnectGitHub detail naming where to connect one. A ref
     * the repo lacks is NOT_FOUND, and a folder making no design, or more than one, is
     * INVALID_ARGUMENT naming what it makes.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ImportDesignResponse> importDesign(
        io.github.panyam.agni.v1.webapi.ImportDesignRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getImportDesignMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * CreateReport checks a stored design against rule sets and keeps the run as
     * "designs/{design}/reports/{report}" (agni issues 1704, 2451). The design reads under its read
     * config. The default rule sets of the project the request names apply first, else those of the
     * project its series names, then the rule sets the report names. The run is a full check of the
     * catalog they compose, as `agni check` with no --rule runs. A
     * report on a mounted design is FAILED_PRECONDITION, since only a stored design has the content
     * hash a report records. A server without --store answers FAILED_PRECONDITION.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Report> createReport(
        io.github.panyam.agni.v1.webapi.CreateReportRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getCreateReportMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * GetReport returns one report, and says whether the design, a record its read config named or a
     * rule set changed since it ran.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Report> getReport(
        io.github.panyam.agni.v1.webapi.GetReportRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetReportMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ListReports returns a design's reports, newest first, each saying what changed since it ran.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListReportsResponse> listReports(
        io.github.panyam.agni.v1.webapi.ListReportsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListReportsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * DeleteReport removes one report. DeleteDesign removes a design's reports with it.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<com.google.protobuf.Empty> deleteReport(
        io.github.panyam.agni.v1.webapi.DeleteReportRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getDeleteReportMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * FreezeDesign marks a stored revision as shipped, and keeps a report on it as its ship report
     * (agni issue 2434). The report is the one the request names, or a new one run as CreateReport
     * runs it. Freezing pins each record of the ship report's read config at the version it read, so
     * the design reads the same from then on. Its rule sets stay followed, so GetShipDelta says what a
     * later rule change finds. A frozen design takes no artifact write, and no change but its title, its
     * related designs and being archived. Its next revision follows its project's read config again. A
     * design already frozen or archived, a report on another design, and a read config record that
     * changed after the report read it are FAILED_PRECONDITION.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Design> freezeDesign(
        io.github.panyam.agni.v1.webapi.FreezeDesignRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getFreezeDesignMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * GetShipDelta checks a frozen design again under its ship report's rule sets as they are now, with
     * its read config pinned, and returns the findings changed since. Each new finding names the rule set
     * changes that can have brought it. A design that is not frozen is FAILED_PRECONDITION.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ShipDelta> getShipDelta(
        io.github.panyam.agni.v1.webapi.GetShipDeltaRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetShipDeltaMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ListDatasheetWork lists the parts the stored designs need datasheet facts for (agni issue 2578),
     * so a person seeding the corpus starts with the parts the boards use. When the server prepares a
     * design, it runs the rules that read datasheet facts over it, under its read config and its
     * project's rule sets, and keeps the facts they asked for and the corpus lacked. This merges those
     * records across the designs the caller may read. Only the latest revision of each series counts,
     * unless all_revisions is set, and an archived design never does. A part the server's datasheet services now
     * have a spec for is left out, so a published spec leaves the list on the next read. Items are
     * ordered by how many checks each blocks, then by how many designs place it, then by part number.
     * A server with no --store, or one that prepares no designs, lists none.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListDatasheetWorkResponse> listDatasheetWork(
        io.github.panyam.agni.v1.webapi.ListDatasheetWorkRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListDatasheetWorkMethod(), getCallOptions()), request);
    }
  }

  private static final int METHODID_CREATE_DESIGN = 0;
  private static final int METHODID_GET_DESIGN = 1;
  private static final int METHODID_LIST_DESIGNS = 2;
  private static final int METHODID_UPDATE_DESIGN = 3;
  private static final int METHODID_DELETE_DESIGN = 4;
  private static final int METHODID_GET_ARTIFACT = 5;
  private static final int METHODID_LIST_ARTIFACTS = 6;
  private static final int METHODID_UPDATE_ARTIFACT = 7;
  private static final int METHODID_BATCH_UPDATE_ARTIFACTS = 8;
  private static final int METHODID_IMPORT_DESIGN_FILES = 9;
  private static final int METHODID_GET_PARTS_MANIFEST = 10;
  private static final int METHODID_LIST_PARTS = 11;
  private static final int METHODID_GET_PART = 12;
  private static final int METHODID_ADD_DESIGNS = 13;
  private static final int METHODID_DELETE_ARTIFACT = 14;
  private static final int METHODID_LINK_ARTIFACT = 15;
  private static final int METHODID_UNLINK_ARTIFACT = 16;
  private static final int METHODID_SYNC_DESIGN = 17;
  private static final int METHODID_LIST_DESIGN_REVISIONS = 18;
  private static final int METHODID_IMPORT_DESIGN = 19;
  private static final int METHODID_CREATE_REPORT = 20;
  private static final int METHODID_GET_REPORT = 21;
  private static final int METHODID_LIST_REPORTS = 22;
  private static final int METHODID_DELETE_REPORT = 23;
  private static final int METHODID_FREEZE_DESIGN = 24;
  private static final int METHODID_GET_SHIP_DELTA = 25;
  private static final int METHODID_LIST_DATASHEET_WORK = 26;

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
        case METHODID_CREATE_DESIGN:
          serviceImpl.createDesign((io.github.panyam.agni.v1.webapi.CreateDesignRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Design>) responseObserver);
          break;
        case METHODID_GET_DESIGN:
          serviceImpl.getDesign((io.github.panyam.agni.v1.webapi.GetDesignRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Design>) responseObserver);
          break;
        case METHODID_LIST_DESIGNS:
          serviceImpl.listDesigns((io.github.panyam.agni.v1.webapi.ListDesignsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListDesignsResponse>) responseObserver);
          break;
        case METHODID_UPDATE_DESIGN:
          serviceImpl.updateDesign((io.github.panyam.agni.v1.webapi.UpdateDesignRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Design>) responseObserver);
          break;
        case METHODID_DELETE_DESIGN:
          serviceImpl.deleteDesign((io.github.panyam.agni.v1.webapi.DeleteDesignRequest) request,
              (io.grpc.stub.StreamObserver<com.google.protobuf.Empty>) responseObserver);
          break;
        case METHODID_GET_ARTIFACT:
          serviceImpl.getArtifact((io.github.panyam.agni.v1.webapi.GetArtifactRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Artifact>) responseObserver);
          break;
        case METHODID_LIST_ARTIFACTS:
          serviceImpl.listArtifacts((io.github.panyam.agni.v1.webapi.ListArtifactsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListArtifactsResponse>) responseObserver);
          break;
        case METHODID_UPDATE_ARTIFACT:
          serviceImpl.updateArtifact((io.github.panyam.agni.v1.webapi.UpdateArtifactRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Artifact>) responseObserver);
          break;
        case METHODID_BATCH_UPDATE_ARTIFACTS:
          serviceImpl.batchUpdateArtifacts((io.github.panyam.agni.v1.webapi.BatchUpdateArtifactsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchUpdateArtifactsResponse>) responseObserver);
          break;
        case METHODID_IMPORT_DESIGN_FILES:
          serviceImpl.importDesignFiles((io.github.panyam.agni.v1.webapi.ImportDesignFilesRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ImportDesignFilesResponse>) responseObserver);
          break;
        case METHODID_GET_PARTS_MANIFEST:
          serviceImpl.getPartsManifest((io.github.panyam.agni.v1.webapi.GetPartsManifestRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.PartsManifest>) responseObserver);
          break;
        case METHODID_LIST_PARTS:
          serviceImpl.listParts((io.github.panyam.agni.v1.webapi.ListPartsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListPartsResponse>) responseObserver);
          break;
        case METHODID_GET_PART:
          serviceImpl.getPart((io.github.panyam.agni.v1.webapi.GetPartRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Part>) responseObserver);
          break;
        case METHODID_ADD_DESIGNS:
          serviceImpl.addDesigns((io.github.panyam.agni.v1.webapi.AddDesignsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.AddDesignsResponse>) responseObserver);
          break;
        case METHODID_DELETE_ARTIFACT:
          serviceImpl.deleteArtifact((io.github.panyam.agni.v1.webapi.DeleteArtifactRequest) request,
              (io.grpc.stub.StreamObserver<com.google.protobuf.Empty>) responseObserver);
          break;
        case METHODID_LINK_ARTIFACT:
          serviceImpl.linkArtifact((io.github.panyam.agni.v1.webapi.LinkArtifactRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Artifact>) responseObserver);
          break;
        case METHODID_UNLINK_ARTIFACT:
          serviceImpl.unlinkArtifact((io.github.panyam.agni.v1.webapi.UnlinkArtifactRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Artifact>) responseObserver);
          break;
        case METHODID_SYNC_DESIGN:
          serviceImpl.syncDesign((io.github.panyam.agni.v1.webapi.SyncDesignRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.SyncDesignResponse>) responseObserver);
          break;
        case METHODID_LIST_DESIGN_REVISIONS:
          serviceImpl.listDesignRevisions((io.github.panyam.agni.v1.webapi.ListDesignRevisionsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListDesignRevisionsResponse>) responseObserver);
          break;
        case METHODID_IMPORT_DESIGN:
          serviceImpl.importDesign((io.github.panyam.agni.v1.webapi.ImportDesignRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ImportDesignResponse>) responseObserver);
          break;
        case METHODID_CREATE_REPORT:
          serviceImpl.createReport((io.github.panyam.agni.v1.webapi.CreateReportRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Report>) responseObserver);
          break;
        case METHODID_GET_REPORT:
          serviceImpl.getReport((io.github.panyam.agni.v1.webapi.GetReportRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Report>) responseObserver);
          break;
        case METHODID_LIST_REPORTS:
          serviceImpl.listReports((io.github.panyam.agni.v1.webapi.ListReportsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListReportsResponse>) responseObserver);
          break;
        case METHODID_DELETE_REPORT:
          serviceImpl.deleteReport((io.github.panyam.agni.v1.webapi.DeleteReportRequest) request,
              (io.grpc.stub.StreamObserver<com.google.protobuf.Empty>) responseObserver);
          break;
        case METHODID_FREEZE_DESIGN:
          serviceImpl.freezeDesign((io.github.panyam.agni.v1.webapi.FreezeDesignRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Design>) responseObserver);
          break;
        case METHODID_GET_SHIP_DELTA:
          serviceImpl.getShipDelta((io.github.panyam.agni.v1.webapi.GetShipDeltaRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ShipDelta>) responseObserver);
          break;
        case METHODID_LIST_DATASHEET_WORK:
          serviceImpl.listDatasheetWork((io.github.panyam.agni.v1.webapi.ListDatasheetWorkRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListDatasheetWorkResponse>) responseObserver);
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
          getCreateDesignMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.CreateDesignRequest,
              io.github.panyam.agni.v1.webapi.Design>(
                service, METHODID_CREATE_DESIGN)))
        .addMethod(
          getGetDesignMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetDesignRequest,
              io.github.panyam.agni.v1.webapi.Design>(
                service, METHODID_GET_DESIGN)))
        .addMethod(
          getListDesignsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListDesignsRequest,
              io.github.panyam.agni.v1.webapi.ListDesignsResponse>(
                service, METHODID_LIST_DESIGNS)))
        .addMethod(
          getUpdateDesignMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.UpdateDesignRequest,
              io.github.panyam.agni.v1.webapi.Design>(
                service, METHODID_UPDATE_DESIGN)))
        .addMethod(
          getDeleteDesignMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.DeleteDesignRequest,
              com.google.protobuf.Empty>(
                service, METHODID_DELETE_DESIGN)))
        .addMethod(
          getGetArtifactMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetArtifactRequest,
              io.github.panyam.agni.v1.webapi.Artifact>(
                service, METHODID_GET_ARTIFACT)))
        .addMethod(
          getListArtifactsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListArtifactsRequest,
              io.github.panyam.agni.v1.webapi.ListArtifactsResponse>(
                service, METHODID_LIST_ARTIFACTS)))
        .addMethod(
          getUpdateArtifactMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.UpdateArtifactRequest,
              io.github.panyam.agni.v1.webapi.Artifact>(
                service, METHODID_UPDATE_ARTIFACT)))
        .addMethod(
          getBatchUpdateArtifactsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.BatchUpdateArtifactsRequest,
              io.github.panyam.agni.v1.webapi.BatchUpdateArtifactsResponse>(
                service, METHODID_BATCH_UPDATE_ARTIFACTS)))
        .addMethod(
          getImportDesignFilesMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ImportDesignFilesRequest,
              io.github.panyam.agni.v1.webapi.ImportDesignFilesResponse>(
                service, METHODID_IMPORT_DESIGN_FILES)))
        .addMethod(
          getGetPartsManifestMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetPartsManifestRequest,
              io.github.panyam.agni.v1.webapi.PartsManifest>(
                service, METHODID_GET_PARTS_MANIFEST)))
        .addMethod(
          getListPartsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListPartsRequest,
              io.github.panyam.agni.v1.webapi.ListPartsResponse>(
                service, METHODID_LIST_PARTS)))
        .addMethod(
          getGetPartMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetPartRequest,
              io.github.panyam.agni.v1.webapi.Part>(
                service, METHODID_GET_PART)))
        .addMethod(
          getAddDesignsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.AddDesignsRequest,
              io.github.panyam.agni.v1.webapi.AddDesignsResponse>(
                service, METHODID_ADD_DESIGNS)))
        .addMethod(
          getDeleteArtifactMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.DeleteArtifactRequest,
              com.google.protobuf.Empty>(
                service, METHODID_DELETE_ARTIFACT)))
        .addMethod(
          getLinkArtifactMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.LinkArtifactRequest,
              io.github.panyam.agni.v1.webapi.Artifact>(
                service, METHODID_LINK_ARTIFACT)))
        .addMethod(
          getUnlinkArtifactMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.UnlinkArtifactRequest,
              io.github.panyam.agni.v1.webapi.Artifact>(
                service, METHODID_UNLINK_ARTIFACT)))
        .addMethod(
          getSyncDesignMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.SyncDesignRequest,
              io.github.panyam.agni.v1.webapi.SyncDesignResponse>(
                service, METHODID_SYNC_DESIGN)))
        .addMethod(
          getListDesignRevisionsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListDesignRevisionsRequest,
              io.github.panyam.agni.v1.webapi.ListDesignRevisionsResponse>(
                service, METHODID_LIST_DESIGN_REVISIONS)))
        .addMethod(
          getImportDesignMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ImportDesignRequest,
              io.github.panyam.agni.v1.webapi.ImportDesignResponse>(
                service, METHODID_IMPORT_DESIGN)))
        .addMethod(
          getCreateReportMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.CreateReportRequest,
              io.github.panyam.agni.v1.webapi.Report>(
                service, METHODID_CREATE_REPORT)))
        .addMethod(
          getGetReportMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetReportRequest,
              io.github.panyam.agni.v1.webapi.Report>(
                service, METHODID_GET_REPORT)))
        .addMethod(
          getListReportsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListReportsRequest,
              io.github.panyam.agni.v1.webapi.ListReportsResponse>(
                service, METHODID_LIST_REPORTS)))
        .addMethod(
          getDeleteReportMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.DeleteReportRequest,
              com.google.protobuf.Empty>(
                service, METHODID_DELETE_REPORT)))
        .addMethod(
          getFreezeDesignMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.FreezeDesignRequest,
              io.github.panyam.agni.v1.webapi.Design>(
                service, METHODID_FREEZE_DESIGN)))
        .addMethod(
          getGetShipDeltaMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetShipDeltaRequest,
              io.github.panyam.agni.v1.webapi.ShipDelta>(
                service, METHODID_GET_SHIP_DELTA)))
        .addMethod(
          getListDatasheetWorkMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListDatasheetWorkRequest,
              io.github.panyam.agni.v1.webapi.ListDatasheetWorkResponse>(
                service, METHODID_LIST_DATASHEET_WORK)))
        .build();
  }

  private static abstract class DesignServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoFileDescriptorSupplier, io.grpc.protobuf.ProtoServiceDescriptorSupplier {
    DesignServiceBaseDescriptorSupplier() {}

    @java.lang.Override
    public com.google.protobuf.Descriptors.FileDescriptor getFileDescriptor() {
      return io.github.panyam.agni.v1.webapi.DesignsProto.getDescriptor();
    }

    @java.lang.Override
    public com.google.protobuf.Descriptors.ServiceDescriptor getServiceDescriptor() {
      return getFileDescriptor().findServiceByName("DesignService");
    }
  }

  private static final class DesignServiceFileDescriptorSupplier
      extends DesignServiceBaseDescriptorSupplier {
    DesignServiceFileDescriptorSupplier() {}
  }

  private static final class DesignServiceMethodDescriptorSupplier
      extends DesignServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoMethodDescriptorSupplier {
    private final java.lang.String methodName;

    DesignServiceMethodDescriptorSupplier(java.lang.String methodName) {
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
      synchronized (DesignServiceGrpc.class) {
        result = serviceDescriptor;
        if (result == null) {
          serviceDescriptor = result = io.grpc.ServiceDescriptor.newBuilder(SERVICE_NAME)
              .setSchemaDescriptor(new DesignServiceFileDescriptorSupplier())
              .addMethod(getCreateDesignMethod())
              .addMethod(getGetDesignMethod())
              .addMethod(getListDesignsMethod())
              .addMethod(getUpdateDesignMethod())
              .addMethod(getDeleteDesignMethod())
              .addMethod(getGetArtifactMethod())
              .addMethod(getListArtifactsMethod())
              .addMethod(getUpdateArtifactMethod())
              .addMethod(getBatchUpdateArtifactsMethod())
              .addMethod(getImportDesignFilesMethod())
              .addMethod(getGetPartsManifestMethod())
              .addMethod(getListPartsMethod())
              .addMethod(getGetPartMethod())
              .addMethod(getAddDesignsMethod())
              .addMethod(getDeleteArtifactMethod())
              .addMethod(getLinkArtifactMethod())
              .addMethod(getUnlinkArtifactMethod())
              .addMethod(getSyncDesignMethod())
              .addMethod(getListDesignRevisionsMethod())
              .addMethod(getImportDesignMethod())
              .addMethod(getCreateReportMethod())
              .addMethod(getGetReportMethod())
              .addMethod(getListReportsMethod())
              .addMethod(getDeleteReportMethod())
              .addMethod(getFreezeDesignMethod())
              .addMethod(getGetShipDeltaMethod())
              .addMethod(getListDatasheetWorkMethod())
              .build();
        }
      }
    }
    return result;
  }
}
