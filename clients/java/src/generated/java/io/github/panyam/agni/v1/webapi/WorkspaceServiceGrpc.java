package io.github.panyam.agni.v1.webapi;

import static io.grpc.MethodDescriptor.generateFullMethodName;

/**
 * <pre>
 * WorkspaceService exposes the server's folders ("mounts") and their directory contents. The server
 * is started with its folders, and with --store and --uploads it can mount a GitHub repo at runtime
 * (agni issue 1735). Mounts are the security boundary. A client names an
 * artifact by a `mount://&lt;mount&gt;/&lt;path&gt;` URI. The URI's authority is a mount, never an absolute
 * host path.
 * </pre>
 */
@io.grpc.stub.annotations.GrpcGenerated
public final class WorkspaceServiceGrpc {

  private WorkspaceServiceGrpc() {}

  public static final java.lang.String SERVICE_NAME = "agni.v1.webapi.WorkspaceService";

  // Static method descriptors that strictly reflect the proto.
  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListMountsRequest,
      io.github.panyam.agni.v1.webapi.ListMountsResponse> getListMountsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListMounts",
      requestType = io.github.panyam.agni.v1.webapi.ListMountsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListMountsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListMountsRequest,
      io.github.panyam.agni.v1.webapi.ListMountsResponse> getListMountsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListMountsRequest, io.github.panyam.agni.v1.webapi.ListMountsResponse> getListMountsMethod;
    if ((getListMountsMethod = WorkspaceServiceGrpc.getListMountsMethod) == null) {
      synchronized (WorkspaceServiceGrpc.class) {
        if ((getListMountsMethod = WorkspaceServiceGrpc.getListMountsMethod) == null) {
          WorkspaceServiceGrpc.getListMountsMethod = getListMountsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListMountsRequest, io.github.panyam.agni.v1.webapi.ListMountsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListMounts"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListMountsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListMountsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new WorkspaceServiceMethodDescriptorSupplier("ListMounts"))
              .build();
        }
      }
    }
    return getListMountsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetMountRequest,
      io.github.panyam.agni.v1.webapi.Mount> getGetMountMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetMount",
      requestType = io.github.panyam.agni.v1.webapi.GetMountRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Mount.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetMountRequest,
      io.github.panyam.agni.v1.webapi.Mount> getGetMountMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetMountRequest, io.github.panyam.agni.v1.webapi.Mount> getGetMountMethod;
    if ((getGetMountMethod = WorkspaceServiceGrpc.getGetMountMethod) == null) {
      synchronized (WorkspaceServiceGrpc.class) {
        if ((getGetMountMethod = WorkspaceServiceGrpc.getGetMountMethod) == null) {
          WorkspaceServiceGrpc.getGetMountMethod = getGetMountMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetMountRequest, io.github.panyam.agni.v1.webapi.Mount>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetMount"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetMountRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Mount.getDefaultInstance()))
              .setSchemaDescriptor(new WorkspaceServiceMethodDescriptorSupplier("GetMount"))
              .build();
        }
      }
    }
    return getGetMountMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateMountRequest,
      io.github.panyam.agni.v1.webapi.Mount> getCreateMountMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "CreateMount",
      requestType = io.github.panyam.agni.v1.webapi.CreateMountRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Mount.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateMountRequest,
      io.github.panyam.agni.v1.webapi.Mount> getCreateMountMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateMountRequest, io.github.panyam.agni.v1.webapi.Mount> getCreateMountMethod;
    if ((getCreateMountMethod = WorkspaceServiceGrpc.getCreateMountMethod) == null) {
      synchronized (WorkspaceServiceGrpc.class) {
        if ((getCreateMountMethod = WorkspaceServiceGrpc.getCreateMountMethod) == null) {
          WorkspaceServiceGrpc.getCreateMountMethod = getCreateMountMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.CreateMountRequest, io.github.panyam.agni.v1.webapi.Mount>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "CreateMount"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.CreateMountRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Mount.getDefaultInstance()))
              .setSchemaDescriptor(new WorkspaceServiceMethodDescriptorSupplier("CreateMount"))
              .build();
        }
      }
    }
    return getCreateMountMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteMountRequest,
      io.github.panyam.agni.v1.webapi.DeleteMountResponse> getDeleteMountMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "DeleteMount",
      requestType = io.github.panyam.agni.v1.webapi.DeleteMountRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.DeleteMountResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteMountRequest,
      io.github.panyam.agni.v1.webapi.DeleteMountResponse> getDeleteMountMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteMountRequest, io.github.panyam.agni.v1.webapi.DeleteMountResponse> getDeleteMountMethod;
    if ((getDeleteMountMethod = WorkspaceServiceGrpc.getDeleteMountMethod) == null) {
      synchronized (WorkspaceServiceGrpc.class) {
        if ((getDeleteMountMethod = WorkspaceServiceGrpc.getDeleteMountMethod) == null) {
          WorkspaceServiceGrpc.getDeleteMountMethod = getDeleteMountMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.DeleteMountRequest, io.github.panyam.agni.v1.webapi.DeleteMountResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "DeleteMount"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.DeleteMountRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.DeleteMountResponse.getDefaultInstance()))
              .setSchemaDescriptor(new WorkspaceServiceMethodDescriptorSupplier("DeleteMount"))
              .build();
        }
      }
    }
    return getDeleteMountMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateMountWebhookRequest,
      io.github.panyam.agni.v1.webapi.MountWebhook> getCreateMountWebhookMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "CreateMountWebhook",
      requestType = io.github.panyam.agni.v1.webapi.CreateMountWebhookRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.MountWebhook.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateMountWebhookRequest,
      io.github.panyam.agni.v1.webapi.MountWebhook> getCreateMountWebhookMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateMountWebhookRequest, io.github.panyam.agni.v1.webapi.MountWebhook> getCreateMountWebhookMethod;
    if ((getCreateMountWebhookMethod = WorkspaceServiceGrpc.getCreateMountWebhookMethod) == null) {
      synchronized (WorkspaceServiceGrpc.class) {
        if ((getCreateMountWebhookMethod = WorkspaceServiceGrpc.getCreateMountWebhookMethod) == null) {
          WorkspaceServiceGrpc.getCreateMountWebhookMethod = getCreateMountWebhookMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.CreateMountWebhookRequest, io.github.panyam.agni.v1.webapi.MountWebhook>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "CreateMountWebhook"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.CreateMountWebhookRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.MountWebhook.getDefaultInstance()))
              .setSchemaDescriptor(new WorkspaceServiceMethodDescriptorSupplier("CreateMountWebhook"))
              .build();
        }
      }
    }
    return getCreateMountWebhookMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListDirRequest,
      io.github.panyam.agni.v1.webapi.ListDirResponse> getListDirMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListDir",
      requestType = io.github.panyam.agni.v1.webapi.ListDirRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListDirResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListDirRequest,
      io.github.panyam.agni.v1.webapi.ListDirResponse> getListDirMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListDirRequest, io.github.panyam.agni.v1.webapi.ListDirResponse> getListDirMethod;
    if ((getListDirMethod = WorkspaceServiceGrpc.getListDirMethod) == null) {
      synchronized (WorkspaceServiceGrpc.class) {
        if ((getListDirMethod = WorkspaceServiceGrpc.getListDirMethod) == null) {
          WorkspaceServiceGrpc.getListDirMethod = getListDirMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListDirRequest, io.github.panyam.agni.v1.webapi.ListDirResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListDir"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListDirRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListDirResponse.getDefaultInstance()))
              .setSchemaDescriptor(new WorkspaceServiceMethodDescriptorSupplier("ListDir"))
              .build();
        }
      }
    }
    return getListDirMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListDesignFilesRequest,
      io.github.panyam.agni.v1.webapi.ListDesignFilesResponse> getListDesignFilesMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListDesignFiles",
      requestType = io.github.panyam.agni.v1.webapi.ListDesignFilesRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListDesignFilesResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListDesignFilesRequest,
      io.github.panyam.agni.v1.webapi.ListDesignFilesResponse> getListDesignFilesMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListDesignFilesRequest, io.github.panyam.agni.v1.webapi.ListDesignFilesResponse> getListDesignFilesMethod;
    if ((getListDesignFilesMethod = WorkspaceServiceGrpc.getListDesignFilesMethod) == null) {
      synchronized (WorkspaceServiceGrpc.class) {
        if ((getListDesignFilesMethod = WorkspaceServiceGrpc.getListDesignFilesMethod) == null) {
          WorkspaceServiceGrpc.getListDesignFilesMethod = getListDesignFilesMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListDesignFilesRequest, io.github.panyam.agni.v1.webapi.ListDesignFilesResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListDesignFiles"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListDesignFilesRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListDesignFilesResponse.getDefaultInstance()))
              .setSchemaDescriptor(new WorkspaceServiceMethodDescriptorSupplier("ListDesignFiles"))
              .build();
        }
      }
    }
    return getListDesignFilesMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ProposeDesignsRequest,
      io.github.panyam.agni.v1.webapi.ProposeDesignsResponse> getProposeDesignsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ProposeDesigns",
      requestType = io.github.panyam.agni.v1.webapi.ProposeDesignsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ProposeDesignsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ProposeDesignsRequest,
      io.github.panyam.agni.v1.webapi.ProposeDesignsResponse> getProposeDesignsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ProposeDesignsRequest, io.github.panyam.agni.v1.webapi.ProposeDesignsResponse> getProposeDesignsMethod;
    if ((getProposeDesignsMethod = WorkspaceServiceGrpc.getProposeDesignsMethod) == null) {
      synchronized (WorkspaceServiceGrpc.class) {
        if ((getProposeDesignsMethod = WorkspaceServiceGrpc.getProposeDesignsMethod) == null) {
          WorkspaceServiceGrpc.getProposeDesignsMethod = getProposeDesignsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ProposeDesignsRequest, io.github.panyam.agni.v1.webapi.ProposeDesignsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ProposeDesigns"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ProposeDesignsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ProposeDesignsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new WorkspaceServiceMethodDescriptorSupplier("ProposeDesigns"))
              .build();
        }
      }
    }
    return getProposeDesignsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeclareCompanionRequest,
      io.github.panyam.agni.v1.webapi.DeclareCompanionResponse> getDeclareCompanionMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "DeclareCompanion",
      requestType = io.github.panyam.agni.v1.webapi.DeclareCompanionRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.DeclareCompanionResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeclareCompanionRequest,
      io.github.panyam.agni.v1.webapi.DeclareCompanionResponse> getDeclareCompanionMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeclareCompanionRequest, io.github.panyam.agni.v1.webapi.DeclareCompanionResponse> getDeclareCompanionMethod;
    if ((getDeclareCompanionMethod = WorkspaceServiceGrpc.getDeclareCompanionMethod) == null) {
      synchronized (WorkspaceServiceGrpc.class) {
        if ((getDeclareCompanionMethod = WorkspaceServiceGrpc.getDeclareCompanionMethod) == null) {
          WorkspaceServiceGrpc.getDeclareCompanionMethod = getDeclareCompanionMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.DeclareCompanionRequest, io.github.panyam.agni.v1.webapi.DeclareCompanionResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "DeclareCompanion"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.DeclareCompanionRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.DeclareCompanionResponse.getDefaultInstance()))
              .setSchemaDescriptor(new WorkspaceServiceMethodDescriptorSupplier("DeclareCompanion"))
              .build();
        }
      }
    }
    return getDeclareCompanionMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.WriteMountFilesRequest,
      io.github.panyam.agni.v1.webapi.WriteMountFilesResponse> getWriteMountFilesMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "WriteMountFiles",
      requestType = io.github.panyam.agni.v1.webapi.WriteMountFilesRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.WriteMountFilesResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.WriteMountFilesRequest,
      io.github.panyam.agni.v1.webapi.WriteMountFilesResponse> getWriteMountFilesMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.WriteMountFilesRequest, io.github.panyam.agni.v1.webapi.WriteMountFilesResponse> getWriteMountFilesMethod;
    if ((getWriteMountFilesMethod = WorkspaceServiceGrpc.getWriteMountFilesMethod) == null) {
      synchronized (WorkspaceServiceGrpc.class) {
        if ((getWriteMountFilesMethod = WorkspaceServiceGrpc.getWriteMountFilesMethod) == null) {
          WorkspaceServiceGrpc.getWriteMountFilesMethod = getWriteMountFilesMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.WriteMountFilesRequest, io.github.panyam.agni.v1.webapi.WriteMountFilesResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "WriteMountFiles"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.WriteMountFilesRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.WriteMountFilesResponse.getDefaultInstance()))
              .setSchemaDescriptor(new WorkspaceServiceMethodDescriptorSupplier("WriteMountFiles"))
              .build();
        }
      }
    }
    return getWriteMountFilesMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListMountWritesRequest,
      io.github.panyam.agni.v1.webapi.ListMountWritesResponse> getListMountWritesMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListMountWrites",
      requestType = io.github.panyam.agni.v1.webapi.ListMountWritesRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListMountWritesResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListMountWritesRequest,
      io.github.panyam.agni.v1.webapi.ListMountWritesResponse> getListMountWritesMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListMountWritesRequest, io.github.panyam.agni.v1.webapi.ListMountWritesResponse> getListMountWritesMethod;
    if ((getListMountWritesMethod = WorkspaceServiceGrpc.getListMountWritesMethod) == null) {
      synchronized (WorkspaceServiceGrpc.class) {
        if ((getListMountWritesMethod = WorkspaceServiceGrpc.getListMountWritesMethod) == null) {
          WorkspaceServiceGrpc.getListMountWritesMethod = getListMountWritesMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListMountWritesRequest, io.github.panyam.agni.v1.webapi.ListMountWritesResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListMountWrites"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListMountWritesRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListMountWritesResponse.getDefaultInstance()))
              .setSchemaDescriptor(new WorkspaceServiceMethodDescriptorSupplier("ListMountWrites"))
              .build();
        }
      }
    }
    return getListMountWritesMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.StatMountFilesRequest,
      io.github.panyam.agni.v1.webapi.StatMountFilesResponse> getStatMountFilesMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "StatMountFiles",
      requestType = io.github.panyam.agni.v1.webapi.StatMountFilesRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.StatMountFilesResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.StatMountFilesRequest,
      io.github.panyam.agni.v1.webapi.StatMountFilesResponse> getStatMountFilesMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.StatMountFilesRequest, io.github.panyam.agni.v1.webapi.StatMountFilesResponse> getStatMountFilesMethod;
    if ((getStatMountFilesMethod = WorkspaceServiceGrpc.getStatMountFilesMethod) == null) {
      synchronized (WorkspaceServiceGrpc.class) {
        if ((getStatMountFilesMethod = WorkspaceServiceGrpc.getStatMountFilesMethod) == null) {
          WorkspaceServiceGrpc.getStatMountFilesMethod = getStatMountFilesMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.StatMountFilesRequest, io.github.panyam.agni.v1.webapi.StatMountFilesResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "StatMountFiles"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.StatMountFilesRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.StatMountFilesResponse.getDefaultInstance()))
              .setSchemaDescriptor(new WorkspaceServiceMethodDescriptorSupplier("StatMountFiles"))
              .build();
        }
      }
    }
    return getStatMountFilesMethod;
  }

  /**
   * Creates a new async stub that supports all call types for the service
   */
  public static WorkspaceServiceStub newStub(io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<WorkspaceServiceStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<WorkspaceServiceStub>() {
        @java.lang.Override
        public WorkspaceServiceStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new WorkspaceServiceStub(channel, callOptions);
        }
      };
    return WorkspaceServiceStub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports all types of calls on the service
   */
  public static WorkspaceServiceBlockingV2Stub newBlockingV2Stub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<WorkspaceServiceBlockingV2Stub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<WorkspaceServiceBlockingV2Stub>() {
        @java.lang.Override
        public WorkspaceServiceBlockingV2Stub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new WorkspaceServiceBlockingV2Stub(channel, callOptions);
        }
      };
    return WorkspaceServiceBlockingV2Stub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports unary and streaming output calls on the service
   */
  public static WorkspaceServiceBlockingStub newBlockingStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<WorkspaceServiceBlockingStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<WorkspaceServiceBlockingStub>() {
        @java.lang.Override
        public WorkspaceServiceBlockingStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new WorkspaceServiceBlockingStub(channel, callOptions);
        }
      };
    return WorkspaceServiceBlockingStub.newStub(factory, channel);
  }

  /**
   * Creates a new ListenableFuture-style stub that supports unary calls on the service
   */
  public static WorkspaceServiceFutureStub newFutureStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<WorkspaceServiceFutureStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<WorkspaceServiceFutureStub>() {
        @java.lang.Override
        public WorkspaceServiceFutureStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new WorkspaceServiceFutureStub(channel, callOptions);
        }
      };
    return WorkspaceServiceFutureStub.newStub(factory, channel);
  }

  /**
   * <pre>
   * WorkspaceService exposes the server's folders ("mounts") and their directory contents. The server
   * is started with its folders, and with --store and --uploads it can mount a GitHub repo at runtime
   * (agni issue 1735). Mounts are the security boundary. A client names an
   * artifact by a `mount://&lt;mount&gt;/&lt;path&gt;` URI. The URI's authority is a mount, never an absolute
   * host path.
   * </pre>
   */
  public interface AsyncService {

    /**
     * <pre>
     * ListMounts returns the mounts the server is serving, in the order they were configured. It
     * never fails for a running server. Set opens to leave out each mount that holds nothing the
     * caller can open.
     * </pre>
     */
    default void listMounts(io.github.panyam.agni.v1.webapi.ListMountsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListMountsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListMountsMethod(), responseObserver);
    }

    /**
     * <pre>
     * GetMount returns one mount by its name, the handle ListMounts gives (agni issue 1734). A page
     * that opens on a mount's address reads that mount alone. A name the server does not serve is
     * NOT_FOUND.
     * </pre>
     */
    default void getMount(io.github.panyam.agni.v1.webapi.GetMountRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Mount> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetMountMethod(), responseObserver);
    }

    /**
     * <pre>
     * CreateMount makes a mount at runtime over a source the request names, and the server keeps it
     * in --store so it is served again after a restart (agni issue 1735). A github:// source is
     * snapshotted at the commit its ref names, into --uploads, and served read-only. A server with no
     * --store or no --uploads is FAILED_PRECONDITION. A name already served is ALREADY_EXISTS. A
     * folder on the server's disk cannot be named here, since a client must not choose which host
     * path the server exposes, so a file:// source is INVALID_ARGUMENT. Use --mount for a folder.
     * </pre>
     */
    default void createMount(io.github.panyam.agni.v1.webapi.CreateMountRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Mount> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getCreateMountMethod(), responseObserver);
    }

    /**
     * <pre>
     * DeleteMount stops serving a mount CreateMount made and forgets its record. A mount from the
     * server's flags is FAILED_PRECONDITION, and an unknown name is NOT_FOUND.
     * </pre>
     */
    default void deleteMount(io.github.panyam.agni.v1.webapi.DeleteMountRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.DeleteMountResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getDeleteMountMethod(), responseObserver);
    }

    /**
     * <pre>
     * CreateMountWebhook asks GitHub to send the pushes of a github mount's repo to url, signed with
     * the server's --github-webhook-secret (agni issue 1726). It goes through the mount's connection,
     * whose token must be allowed to manage the repo's webhooks. A hook already sending to url gets the
     * server's secret and the push event again, so a second call changes nothing else. A server with
     * no --github-webhook-secret is FAILED_PRECONDITION, and so is a mount with no connection or one
     * that isn't a GitHub repo. A token GitHub won't let manage the hooks is PERMISSION_DENIED.
     * On a SharePoint or OneDrive mount it asks Microsoft Graph to send the drive's changes to url
     * instead, with the server's --msgraph-client-state, and the server renews the subscription
     * before Graph ends it (agni issue 1729). Graph checks url at once, so the server must already be
     * reachable there over https. A second call for the same url renews the one subscription.
     * </pre>
     */
    default void createMountWebhook(io.github.panyam.agni.v1.webapi.CreateMountWebhookRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.MountWebhook> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getCreateMountWebhookMethod(), responseObserver);
    }

    /**
     * <pre>
     * ListDir lists one directory level inside a mount, with its subdirectories and its files. Each
     * file is labeled with the reader that would open it. The client addresses a location by an
     * artifact URI. The URI's authority is a mount, never an absolute host path, and the server
     * resolves it inside that mount. It is lazy, one level per call, so large trees remain
     * responsive. Set opens to leave out each subdirectory that holds nothing the caller can open,
     * at any depth.
     * </pre>
     */
    default void listDir(io.github.panyam.agni.v1.webapi.ListDirRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListDirResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListDirMethod(), responseObserver);
    }

    /**
     * <pre>
     * ListDesignFiles lists every file a design's analysis reads (agni issue 853). A client may
     * analyse the design somewhere else, and the in-browser engine is the first such client. It can
     * then fetch exactly those files and nothing more. The list covers the design's folder, its
     * project's descriptor, and every config directory the project names. The client fetches each
     * file by its path under the server's read-only `/raw/&lt;mount&gt;/&lt;path&gt;` route. A set larger than
     * the server's bound (256 MB) is refused with its size. A board that big belongs on the server's
     * own engine.
     * </pre>
     */
    default void listDesignFiles(io.github.panyam.agni.v1.webapi.ListDesignFilesRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListDesignFilesResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListDesignFilesMethod(), responseObserver);
    }

    /**
     * <pre>
     * ProposeDesigns takes a folder that declares no design, and groups its files into the designs
     * they make (agni issue 854). Imagine a page handed a drop of files. It must show what it will
     * read before it reads it. A folder already holding a `design.yaml` is reported as declared, and
     * the server does not guess again. Each proposal includes the `design.yaml` that would declare
     * it. Every file that no proposal reads is listed with the reason, so nothing is dropped silently.
     * </pre>
     */
    default void proposeDesigns(io.github.panyam.agni.v1.webapi.ProposeDesignsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ProposeDesignsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getProposeDesignsMethod(), responseObserver);
    }

    /**
     * <pre>
     * DeclareCompanion answers the design.yaml that declares a file as one of a design's companions,
     * such as a board a page attached with Snapshot.board_uri (agni issue 1367). It writes nothing.
     * A host whose mount a page can write, such as the browser's drop mount, saves the text, and on
     * any other the reader commits it. An existing descriptor keeps its comments and other keys, and
     * a new one names the design's entry and extends a project.yaml above it.
     * </pre>
     */
    default void declareCompanion(io.github.panyam.agni.v1.webapi.DeclareCompanionRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.DeclareCompanionResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getDeclareCompanionMethod(), responseObserver);
    }

    /**
     * <pre>
     * WriteMountFiles publishes files into a mount's source through agni, so people who hold no role
     * on the storage itself can still publish a board (agni issue 1910). The caller must match a write
     * grant on the mount's source (--grant-write, or write: in an access: entry). The server writes
     * with the mount's own connection, records who wrote what, and then moves the designs that follow
     * the folder, as a change notice would. A mount whose driver can't write answers failed_precondition.
     * </pre>
     */
    default void writeMountFiles(io.github.panyam.agni.v1.webapi.WriteMountFilesRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.WriteMountFilesResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getWriteMountFilesMethod(), responseObserver);
    }

    /**
     * <pre>
     * ListMountWrites lists the writes WriteMountFiles made into a mount, newest first, as the audit
     * record of who published what (agni issue 1910).
     * </pre>
     */
    default void listMountWrites(io.github.panyam.agni.v1.webapi.ListMountWritesRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListMountWritesResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListMountWritesMethod(), responseObserver);
    }

    /**
     * <pre>
     * StatMountFiles answers the current version of each file under a mount folder, so a client can
     * say which files a publish replaces and pass each version back as if_match (agni issue 2006). It
     * needs the same write grant WriteMountFiles does.
     * </pre>
     */
    default void statMountFiles(io.github.panyam.agni.v1.webapi.StatMountFilesRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.StatMountFilesResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getStatMountFilesMethod(), responseObserver);
    }
  }

  /**
   * Base class for the server implementation of the service WorkspaceService.
   * <pre>
   * WorkspaceService exposes the server's folders ("mounts") and their directory contents. The server
   * is started with its folders, and with --store and --uploads it can mount a GitHub repo at runtime
   * (agni issue 1735). Mounts are the security boundary. A client names an
   * artifact by a `mount://&lt;mount&gt;/&lt;path&gt;` URI. The URI's authority is a mount, never an absolute
   * host path.
   * </pre>
   */
  public static abstract class WorkspaceServiceImplBase
      implements io.grpc.BindableService, AsyncService {

    @java.lang.Override public final io.grpc.ServerServiceDefinition bindService() {
      return WorkspaceServiceGrpc.bindService(this);
    }
  }

  /**
   * A stub to allow clients to do asynchronous rpc calls to service WorkspaceService.
   * <pre>
   * WorkspaceService exposes the server's folders ("mounts") and their directory contents. The server
   * is started with its folders, and with --store and --uploads it can mount a GitHub repo at runtime
   * (agni issue 1735). Mounts are the security boundary. A client names an
   * artifact by a `mount://&lt;mount&gt;/&lt;path&gt;` URI. The URI's authority is a mount, never an absolute
   * host path.
   * </pre>
   */
  public static final class WorkspaceServiceStub
      extends io.grpc.stub.AbstractAsyncStub<WorkspaceServiceStub> {
    private WorkspaceServiceStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected WorkspaceServiceStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new WorkspaceServiceStub(channel, callOptions);
    }

    /**
     * <pre>
     * ListMounts returns the mounts the server is serving, in the order they were configured. It
     * never fails for a running server. Set opens to leave out each mount that holds nothing the
     * caller can open.
     * </pre>
     */
    public void listMounts(io.github.panyam.agni.v1.webapi.ListMountsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListMountsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListMountsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * GetMount returns one mount by its name, the handle ListMounts gives (agni issue 1734). A page
     * that opens on a mount's address reads that mount alone. A name the server does not serve is
     * NOT_FOUND.
     * </pre>
     */
    public void getMount(io.github.panyam.agni.v1.webapi.GetMountRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Mount> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetMountMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * CreateMount makes a mount at runtime over a source the request names, and the server keeps it
     * in --store so it is served again after a restart (agni issue 1735). A github:// source is
     * snapshotted at the commit its ref names, into --uploads, and served read-only. A server with no
     * --store or no --uploads is FAILED_PRECONDITION. A name already served is ALREADY_EXISTS. A
     * folder on the server's disk cannot be named here, since a client must not choose which host
     * path the server exposes, so a file:// source is INVALID_ARGUMENT. Use --mount for a folder.
     * </pre>
     */
    public void createMount(io.github.panyam.agni.v1.webapi.CreateMountRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Mount> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getCreateMountMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * DeleteMount stops serving a mount CreateMount made and forgets its record. A mount from the
     * server's flags is FAILED_PRECONDITION, and an unknown name is NOT_FOUND.
     * </pre>
     */
    public void deleteMount(io.github.panyam.agni.v1.webapi.DeleteMountRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.DeleteMountResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getDeleteMountMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * CreateMountWebhook asks GitHub to send the pushes of a github mount's repo to url, signed with
     * the server's --github-webhook-secret (agni issue 1726). It goes through the mount's connection,
     * whose token must be allowed to manage the repo's webhooks. A hook already sending to url gets the
     * server's secret and the push event again, so a second call changes nothing else. A server with
     * no --github-webhook-secret is FAILED_PRECONDITION, and so is a mount with no connection or one
     * that isn't a GitHub repo. A token GitHub won't let manage the hooks is PERMISSION_DENIED.
     * On a SharePoint or OneDrive mount it asks Microsoft Graph to send the drive's changes to url
     * instead, with the server's --msgraph-client-state, and the server renews the subscription
     * before Graph ends it (agni issue 1729). Graph checks url at once, so the server must already be
     * reachable there over https. A second call for the same url renews the one subscription.
     * </pre>
     */
    public void createMountWebhook(io.github.panyam.agni.v1.webapi.CreateMountWebhookRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.MountWebhook> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getCreateMountWebhookMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ListDir lists one directory level inside a mount, with its subdirectories and its files. Each
     * file is labeled with the reader that would open it. The client addresses a location by an
     * artifact URI. The URI's authority is a mount, never an absolute host path, and the server
     * resolves it inside that mount. It is lazy, one level per call, so large trees remain
     * responsive. Set opens to leave out each subdirectory that holds nothing the caller can open,
     * at any depth.
     * </pre>
     */
    public void listDir(io.github.panyam.agni.v1.webapi.ListDirRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListDirResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListDirMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ListDesignFiles lists every file a design's analysis reads (agni issue 853). A client may
     * analyse the design somewhere else, and the in-browser engine is the first such client. It can
     * then fetch exactly those files and nothing more. The list covers the design's folder, its
     * project's descriptor, and every config directory the project names. The client fetches each
     * file by its path under the server's read-only `/raw/&lt;mount&gt;/&lt;path&gt;` route. A set larger than
     * the server's bound (256 MB) is refused with its size. A board that big belongs on the server's
     * own engine.
     * </pre>
     */
    public void listDesignFiles(io.github.panyam.agni.v1.webapi.ListDesignFilesRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListDesignFilesResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListDesignFilesMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ProposeDesigns takes a folder that declares no design, and groups its files into the designs
     * they make (agni issue 854). Imagine a page handed a drop of files. It must show what it will
     * read before it reads it. A folder already holding a `design.yaml` is reported as declared, and
     * the server does not guess again. Each proposal includes the `design.yaml` that would declare
     * it. Every file that no proposal reads is listed with the reason, so nothing is dropped silently.
     * </pre>
     */
    public void proposeDesigns(io.github.panyam.agni.v1.webapi.ProposeDesignsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ProposeDesignsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getProposeDesignsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * DeclareCompanion answers the design.yaml that declares a file as one of a design's companions,
     * such as a board a page attached with Snapshot.board_uri (agni issue 1367). It writes nothing.
     * A host whose mount a page can write, such as the browser's drop mount, saves the text, and on
     * any other the reader commits it. An existing descriptor keeps its comments and other keys, and
     * a new one names the design's entry and extends a project.yaml above it.
     * </pre>
     */
    public void declareCompanion(io.github.panyam.agni.v1.webapi.DeclareCompanionRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.DeclareCompanionResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getDeclareCompanionMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * WriteMountFiles publishes files into a mount's source through agni, so people who hold no role
     * on the storage itself can still publish a board (agni issue 1910). The caller must match a write
     * grant on the mount's source (--grant-write, or write: in an access: entry). The server writes
     * with the mount's own connection, records who wrote what, and then moves the designs that follow
     * the folder, as a change notice would. A mount whose driver can't write answers failed_precondition.
     * </pre>
     */
    public void writeMountFiles(io.github.panyam.agni.v1.webapi.WriteMountFilesRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.WriteMountFilesResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getWriteMountFilesMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ListMountWrites lists the writes WriteMountFiles made into a mount, newest first, as the audit
     * record of who published what (agni issue 1910).
     * </pre>
     */
    public void listMountWrites(io.github.panyam.agni.v1.webapi.ListMountWritesRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListMountWritesResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListMountWritesMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * StatMountFiles answers the current version of each file under a mount folder, so a client can
     * say which files a publish replaces and pass each version back as if_match (agni issue 2006). It
     * needs the same write grant WriteMountFiles does.
     * </pre>
     */
    public void statMountFiles(io.github.panyam.agni.v1.webapi.StatMountFilesRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.StatMountFilesResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getStatMountFilesMethod(), getCallOptions()), request, responseObserver);
    }
  }

  /**
   * A stub to allow clients to do synchronous rpc calls to service WorkspaceService.
   * <pre>
   * WorkspaceService exposes the server's folders ("mounts") and their directory contents. The server
   * is started with its folders, and with --store and --uploads it can mount a GitHub repo at runtime
   * (agni issue 1735). Mounts are the security boundary. A client names an
   * artifact by a `mount://&lt;mount&gt;/&lt;path&gt;` URI. The URI's authority is a mount, never an absolute
   * host path.
   * </pre>
   */
  public static final class WorkspaceServiceBlockingV2Stub
      extends io.grpc.stub.AbstractBlockingStub<WorkspaceServiceBlockingV2Stub> {
    private WorkspaceServiceBlockingV2Stub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected WorkspaceServiceBlockingV2Stub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new WorkspaceServiceBlockingV2Stub(channel, callOptions);
    }

    /**
     * <pre>
     * ListMounts returns the mounts the server is serving, in the order they were configured. It
     * never fails for a running server. Set opens to leave out each mount that holds nothing the
     * caller can open.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListMountsResponse listMounts(io.github.panyam.agni.v1.webapi.ListMountsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListMountsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetMount returns one mount by its name, the handle ListMounts gives (agni issue 1734). A page
     * that opens on a mount's address reads that mount alone. A name the server does not serve is
     * NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Mount getMount(io.github.panyam.agni.v1.webapi.GetMountRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetMountMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * CreateMount makes a mount at runtime over a source the request names, and the server keeps it
     * in --store so it is served again after a restart (agni issue 1735). A github:// source is
     * snapshotted at the commit its ref names, into --uploads, and served read-only. A server with no
     * --store or no --uploads is FAILED_PRECONDITION. A name already served is ALREADY_EXISTS. A
     * folder on the server's disk cannot be named here, since a client must not choose which host
     * path the server exposes, so a file:// source is INVALID_ARGUMENT. Use --mount for a folder.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Mount createMount(io.github.panyam.agni.v1.webapi.CreateMountRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getCreateMountMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteMount stops serving a mount CreateMount made and forgets its record. A mount from the
     * server's flags is FAILED_PRECONDITION, and an unknown name is NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.DeleteMountResponse deleteMount(io.github.panyam.agni.v1.webapi.DeleteMountRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getDeleteMountMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * CreateMountWebhook asks GitHub to send the pushes of a github mount's repo to url, signed with
     * the server's --github-webhook-secret (agni issue 1726). It goes through the mount's connection,
     * whose token must be allowed to manage the repo's webhooks. A hook already sending to url gets the
     * server's secret and the push event again, so a second call changes nothing else. A server with
     * no --github-webhook-secret is FAILED_PRECONDITION, and so is a mount with no connection or one
     * that isn't a GitHub repo. A token GitHub won't let manage the hooks is PERMISSION_DENIED.
     * On a SharePoint or OneDrive mount it asks Microsoft Graph to send the drive's changes to url
     * instead, with the server's --msgraph-client-state, and the server renews the subscription
     * before Graph ends it (agni issue 1729). Graph checks url at once, so the server must already be
     * reachable there over https. A second call for the same url renews the one subscription.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.MountWebhook createMountWebhook(io.github.panyam.agni.v1.webapi.CreateMountWebhookRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getCreateMountWebhookMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListDir lists one directory level inside a mount, with its subdirectories and its files. Each
     * file is labeled with the reader that would open it. The client addresses a location by an
     * artifact URI. The URI's authority is a mount, never an absolute host path, and the server
     * resolves it inside that mount. It is lazy, one level per call, so large trees remain
     * responsive. Set opens to leave out each subdirectory that holds nothing the caller can open,
     * at any depth.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListDirResponse listDir(io.github.panyam.agni.v1.webapi.ListDirRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListDirMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListDesignFiles lists every file a design's analysis reads (agni issue 853). A client may
     * analyse the design somewhere else, and the in-browser engine is the first such client. It can
     * then fetch exactly those files and nothing more. The list covers the design's folder, its
     * project's descriptor, and every config directory the project names. The client fetches each
     * file by its path under the server's read-only `/raw/&lt;mount&gt;/&lt;path&gt;` route. A set larger than
     * the server's bound (256 MB) is refused with its size. A board that big belongs on the server's
     * own engine.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListDesignFilesResponse listDesignFiles(io.github.panyam.agni.v1.webapi.ListDesignFilesRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListDesignFilesMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ProposeDesigns takes a folder that declares no design, and groups its files into the designs
     * they make (agni issue 854). Imagine a page handed a drop of files. It must show what it will
     * read before it reads it. A folder already holding a `design.yaml` is reported as declared, and
     * the server does not guess again. Each proposal includes the `design.yaml` that would declare
     * it. Every file that no proposal reads is listed with the reason, so nothing is dropped silently.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ProposeDesignsResponse proposeDesigns(io.github.panyam.agni.v1.webapi.ProposeDesignsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getProposeDesignsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeclareCompanion answers the design.yaml that declares a file as one of a design's companions,
     * such as a board a page attached with Snapshot.board_uri (agni issue 1367). It writes nothing.
     * A host whose mount a page can write, such as the browser's drop mount, saves the text, and on
     * any other the reader commits it. An existing descriptor keeps its comments and other keys, and
     * a new one names the design's entry and extends a project.yaml above it.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.DeclareCompanionResponse declareCompanion(io.github.panyam.agni.v1.webapi.DeclareCompanionRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getDeclareCompanionMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * WriteMountFiles publishes files into a mount's source through agni, so people who hold no role
     * on the storage itself can still publish a board (agni issue 1910). The caller must match a write
     * grant on the mount's source (--grant-write, or write: in an access: entry). The server writes
     * with the mount's own connection, records who wrote what, and then moves the designs that follow
     * the folder, as a change notice would. A mount whose driver can't write answers failed_precondition.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.WriteMountFilesResponse writeMountFiles(io.github.panyam.agni.v1.webapi.WriteMountFilesRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getWriteMountFilesMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListMountWrites lists the writes WriteMountFiles made into a mount, newest first, as the audit
     * record of who published what (agni issue 1910).
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListMountWritesResponse listMountWrites(io.github.panyam.agni.v1.webapi.ListMountWritesRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListMountWritesMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * StatMountFiles answers the current version of each file under a mount folder, so a client can
     * say which files a publish replaces and pass each version back as if_match (agni issue 2006). It
     * needs the same write grant WriteMountFiles does.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.StatMountFilesResponse statMountFiles(io.github.panyam.agni.v1.webapi.StatMountFilesRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getStatMountFilesMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do limited synchronous rpc calls to service WorkspaceService.
   * <pre>
   * WorkspaceService exposes the server's folders ("mounts") and their directory contents. The server
   * is started with its folders, and with --store and --uploads it can mount a GitHub repo at runtime
   * (agni issue 1735). Mounts are the security boundary. A client names an
   * artifact by a `mount://&lt;mount&gt;/&lt;path&gt;` URI. The URI's authority is a mount, never an absolute
   * host path.
   * </pre>
   */
  public static final class WorkspaceServiceBlockingStub
      extends io.grpc.stub.AbstractBlockingStub<WorkspaceServiceBlockingStub> {
    private WorkspaceServiceBlockingStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected WorkspaceServiceBlockingStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new WorkspaceServiceBlockingStub(channel, callOptions);
    }

    /**
     * <pre>
     * ListMounts returns the mounts the server is serving, in the order they were configured. It
     * never fails for a running server. Set opens to leave out each mount that holds nothing the
     * caller can open.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListMountsResponse listMounts(io.github.panyam.agni.v1.webapi.ListMountsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListMountsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetMount returns one mount by its name, the handle ListMounts gives (agni issue 1734). A page
     * that opens on a mount's address reads that mount alone. A name the server does not serve is
     * NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Mount getMount(io.github.panyam.agni.v1.webapi.GetMountRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetMountMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * CreateMount makes a mount at runtime over a source the request names, and the server keeps it
     * in --store so it is served again after a restart (agni issue 1735). A github:// source is
     * snapshotted at the commit its ref names, into --uploads, and served read-only. A server with no
     * --store or no --uploads is FAILED_PRECONDITION. A name already served is ALREADY_EXISTS. A
     * folder on the server's disk cannot be named here, since a client must not choose which host
     * path the server exposes, so a file:// source is INVALID_ARGUMENT. Use --mount for a folder.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Mount createMount(io.github.panyam.agni.v1.webapi.CreateMountRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getCreateMountMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteMount stops serving a mount CreateMount made and forgets its record. A mount from the
     * server's flags is FAILED_PRECONDITION, and an unknown name is NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.DeleteMountResponse deleteMount(io.github.panyam.agni.v1.webapi.DeleteMountRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getDeleteMountMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * CreateMountWebhook asks GitHub to send the pushes of a github mount's repo to url, signed with
     * the server's --github-webhook-secret (agni issue 1726). It goes through the mount's connection,
     * whose token must be allowed to manage the repo's webhooks. A hook already sending to url gets the
     * server's secret and the push event again, so a second call changes nothing else. A server with
     * no --github-webhook-secret is FAILED_PRECONDITION, and so is a mount with no connection or one
     * that isn't a GitHub repo. A token GitHub won't let manage the hooks is PERMISSION_DENIED.
     * On a SharePoint or OneDrive mount it asks Microsoft Graph to send the drive's changes to url
     * instead, with the server's --msgraph-client-state, and the server renews the subscription
     * before Graph ends it (agni issue 1729). Graph checks url at once, so the server must already be
     * reachable there over https. A second call for the same url renews the one subscription.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.MountWebhook createMountWebhook(io.github.panyam.agni.v1.webapi.CreateMountWebhookRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getCreateMountWebhookMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListDir lists one directory level inside a mount, with its subdirectories and its files. Each
     * file is labeled with the reader that would open it. The client addresses a location by an
     * artifact URI. The URI's authority is a mount, never an absolute host path, and the server
     * resolves it inside that mount. It is lazy, one level per call, so large trees remain
     * responsive. Set opens to leave out each subdirectory that holds nothing the caller can open,
     * at any depth.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListDirResponse listDir(io.github.panyam.agni.v1.webapi.ListDirRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListDirMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListDesignFiles lists every file a design's analysis reads (agni issue 853). A client may
     * analyse the design somewhere else, and the in-browser engine is the first such client. It can
     * then fetch exactly those files and nothing more. The list covers the design's folder, its
     * project's descriptor, and every config directory the project names. The client fetches each
     * file by its path under the server's read-only `/raw/&lt;mount&gt;/&lt;path&gt;` route. A set larger than
     * the server's bound (256 MB) is refused with its size. A board that big belongs on the server's
     * own engine.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListDesignFilesResponse listDesignFiles(io.github.panyam.agni.v1.webapi.ListDesignFilesRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListDesignFilesMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ProposeDesigns takes a folder that declares no design, and groups its files into the designs
     * they make (agni issue 854). Imagine a page handed a drop of files. It must show what it will
     * read before it reads it. A folder already holding a `design.yaml` is reported as declared, and
     * the server does not guess again. Each proposal includes the `design.yaml` that would declare
     * it. Every file that no proposal reads is listed with the reason, so nothing is dropped silently.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ProposeDesignsResponse proposeDesigns(io.github.panyam.agni.v1.webapi.ProposeDesignsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getProposeDesignsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeclareCompanion answers the design.yaml that declares a file as one of a design's companions,
     * such as a board a page attached with Snapshot.board_uri (agni issue 1367). It writes nothing.
     * A host whose mount a page can write, such as the browser's drop mount, saves the text, and on
     * any other the reader commits it. An existing descriptor keeps its comments and other keys, and
     * a new one names the design's entry and extends a project.yaml above it.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.DeclareCompanionResponse declareCompanion(io.github.panyam.agni.v1.webapi.DeclareCompanionRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getDeclareCompanionMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * WriteMountFiles publishes files into a mount's source through agni, so people who hold no role
     * on the storage itself can still publish a board (agni issue 1910). The caller must match a write
     * grant on the mount's source (--grant-write, or write: in an access: entry). The server writes
     * with the mount's own connection, records who wrote what, and then moves the designs that follow
     * the folder, as a change notice would. A mount whose driver can't write answers failed_precondition.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.WriteMountFilesResponse writeMountFiles(io.github.panyam.agni.v1.webapi.WriteMountFilesRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getWriteMountFilesMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListMountWrites lists the writes WriteMountFiles made into a mount, newest first, as the audit
     * record of who published what (agni issue 1910).
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListMountWritesResponse listMountWrites(io.github.panyam.agni.v1.webapi.ListMountWritesRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListMountWritesMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * StatMountFiles answers the current version of each file under a mount folder, so a client can
     * say which files a publish replaces and pass each version back as if_match (agni issue 2006). It
     * needs the same write grant WriteMountFiles does.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.StatMountFilesResponse statMountFiles(io.github.panyam.agni.v1.webapi.StatMountFilesRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getStatMountFilesMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do ListenableFuture-style rpc calls to service WorkspaceService.
   * <pre>
   * WorkspaceService exposes the server's folders ("mounts") and their directory contents. The server
   * is started with its folders, and with --store and --uploads it can mount a GitHub repo at runtime
   * (agni issue 1735). Mounts are the security boundary. A client names an
   * artifact by a `mount://&lt;mount&gt;/&lt;path&gt;` URI. The URI's authority is a mount, never an absolute
   * host path.
   * </pre>
   */
  public static final class WorkspaceServiceFutureStub
      extends io.grpc.stub.AbstractFutureStub<WorkspaceServiceFutureStub> {
    private WorkspaceServiceFutureStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected WorkspaceServiceFutureStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new WorkspaceServiceFutureStub(channel, callOptions);
    }

    /**
     * <pre>
     * ListMounts returns the mounts the server is serving, in the order they were configured. It
     * never fails for a running server. Set opens to leave out each mount that holds nothing the
     * caller can open.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListMountsResponse> listMounts(
        io.github.panyam.agni.v1.webapi.ListMountsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListMountsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * GetMount returns one mount by its name, the handle ListMounts gives (agni issue 1734). A page
     * that opens on a mount's address reads that mount alone. A name the server does not serve is
     * NOT_FOUND.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Mount> getMount(
        io.github.panyam.agni.v1.webapi.GetMountRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetMountMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * CreateMount makes a mount at runtime over a source the request names, and the server keeps it
     * in --store so it is served again after a restart (agni issue 1735). A github:// source is
     * snapshotted at the commit its ref names, into --uploads, and served read-only. A server with no
     * --store or no --uploads is FAILED_PRECONDITION. A name already served is ALREADY_EXISTS. A
     * folder on the server's disk cannot be named here, since a client must not choose which host
     * path the server exposes, so a file:// source is INVALID_ARGUMENT. Use --mount for a folder.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Mount> createMount(
        io.github.panyam.agni.v1.webapi.CreateMountRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getCreateMountMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * DeleteMount stops serving a mount CreateMount made and forgets its record. A mount from the
     * server's flags is FAILED_PRECONDITION, and an unknown name is NOT_FOUND.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.DeleteMountResponse> deleteMount(
        io.github.panyam.agni.v1.webapi.DeleteMountRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getDeleteMountMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * CreateMountWebhook asks GitHub to send the pushes of a github mount's repo to url, signed with
     * the server's --github-webhook-secret (agni issue 1726). It goes through the mount's connection,
     * whose token must be allowed to manage the repo's webhooks. A hook already sending to url gets the
     * server's secret and the push event again, so a second call changes nothing else. A server with
     * no --github-webhook-secret is FAILED_PRECONDITION, and so is a mount with no connection or one
     * that isn't a GitHub repo. A token GitHub won't let manage the hooks is PERMISSION_DENIED.
     * On a SharePoint or OneDrive mount it asks Microsoft Graph to send the drive's changes to url
     * instead, with the server's --msgraph-client-state, and the server renews the subscription
     * before Graph ends it (agni issue 1729). Graph checks url at once, so the server must already be
     * reachable there over https. A second call for the same url renews the one subscription.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.MountWebhook> createMountWebhook(
        io.github.panyam.agni.v1.webapi.CreateMountWebhookRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getCreateMountWebhookMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ListDir lists one directory level inside a mount, with its subdirectories and its files. Each
     * file is labeled with the reader that would open it. The client addresses a location by an
     * artifact URI. The URI's authority is a mount, never an absolute host path, and the server
     * resolves it inside that mount. It is lazy, one level per call, so large trees remain
     * responsive. Set opens to leave out each subdirectory that holds nothing the caller can open,
     * at any depth.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListDirResponse> listDir(
        io.github.panyam.agni.v1.webapi.ListDirRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListDirMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ListDesignFiles lists every file a design's analysis reads (agni issue 853). A client may
     * analyse the design somewhere else, and the in-browser engine is the first such client. It can
     * then fetch exactly those files and nothing more. The list covers the design's folder, its
     * project's descriptor, and every config directory the project names. The client fetches each
     * file by its path under the server's read-only `/raw/&lt;mount&gt;/&lt;path&gt;` route. A set larger than
     * the server's bound (256 MB) is refused with its size. A board that big belongs on the server's
     * own engine.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListDesignFilesResponse> listDesignFiles(
        io.github.panyam.agni.v1.webapi.ListDesignFilesRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListDesignFilesMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ProposeDesigns takes a folder that declares no design, and groups its files into the designs
     * they make (agni issue 854). Imagine a page handed a drop of files. It must show what it will
     * read before it reads it. A folder already holding a `design.yaml` is reported as declared, and
     * the server does not guess again. Each proposal includes the `design.yaml` that would declare
     * it. Every file that no proposal reads is listed with the reason, so nothing is dropped silently.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ProposeDesignsResponse> proposeDesigns(
        io.github.panyam.agni.v1.webapi.ProposeDesignsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getProposeDesignsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * DeclareCompanion answers the design.yaml that declares a file as one of a design's companions,
     * such as a board a page attached with Snapshot.board_uri (agni issue 1367). It writes nothing.
     * A host whose mount a page can write, such as the browser's drop mount, saves the text, and on
     * any other the reader commits it. An existing descriptor keeps its comments and other keys, and
     * a new one names the design's entry and extends a project.yaml above it.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.DeclareCompanionResponse> declareCompanion(
        io.github.panyam.agni.v1.webapi.DeclareCompanionRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getDeclareCompanionMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * WriteMountFiles publishes files into a mount's source through agni, so people who hold no role
     * on the storage itself can still publish a board (agni issue 1910). The caller must match a write
     * grant on the mount's source (--grant-write, or write: in an access: entry). The server writes
     * with the mount's own connection, records who wrote what, and then moves the designs that follow
     * the folder, as a change notice would. A mount whose driver can't write answers failed_precondition.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.WriteMountFilesResponse> writeMountFiles(
        io.github.panyam.agni.v1.webapi.WriteMountFilesRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getWriteMountFilesMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ListMountWrites lists the writes WriteMountFiles made into a mount, newest first, as the audit
     * record of who published what (agni issue 1910).
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListMountWritesResponse> listMountWrites(
        io.github.panyam.agni.v1.webapi.ListMountWritesRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListMountWritesMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * StatMountFiles answers the current version of each file under a mount folder, so a client can
     * say which files a publish replaces and pass each version back as if_match (agni issue 2006). It
     * needs the same write grant WriteMountFiles does.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.StatMountFilesResponse> statMountFiles(
        io.github.panyam.agni.v1.webapi.StatMountFilesRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getStatMountFilesMethod(), getCallOptions()), request);
    }
  }

  private static final int METHODID_LIST_MOUNTS = 0;
  private static final int METHODID_GET_MOUNT = 1;
  private static final int METHODID_CREATE_MOUNT = 2;
  private static final int METHODID_DELETE_MOUNT = 3;
  private static final int METHODID_CREATE_MOUNT_WEBHOOK = 4;
  private static final int METHODID_LIST_DIR = 5;
  private static final int METHODID_LIST_DESIGN_FILES = 6;
  private static final int METHODID_PROPOSE_DESIGNS = 7;
  private static final int METHODID_DECLARE_COMPANION = 8;
  private static final int METHODID_WRITE_MOUNT_FILES = 9;
  private static final int METHODID_LIST_MOUNT_WRITES = 10;
  private static final int METHODID_STAT_MOUNT_FILES = 11;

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
        case METHODID_LIST_MOUNTS:
          serviceImpl.listMounts((io.github.panyam.agni.v1.webapi.ListMountsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListMountsResponse>) responseObserver);
          break;
        case METHODID_GET_MOUNT:
          serviceImpl.getMount((io.github.panyam.agni.v1.webapi.GetMountRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Mount>) responseObserver);
          break;
        case METHODID_CREATE_MOUNT:
          serviceImpl.createMount((io.github.panyam.agni.v1.webapi.CreateMountRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Mount>) responseObserver);
          break;
        case METHODID_DELETE_MOUNT:
          serviceImpl.deleteMount((io.github.panyam.agni.v1.webapi.DeleteMountRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.DeleteMountResponse>) responseObserver);
          break;
        case METHODID_CREATE_MOUNT_WEBHOOK:
          serviceImpl.createMountWebhook((io.github.panyam.agni.v1.webapi.CreateMountWebhookRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.MountWebhook>) responseObserver);
          break;
        case METHODID_LIST_DIR:
          serviceImpl.listDir((io.github.panyam.agni.v1.webapi.ListDirRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListDirResponse>) responseObserver);
          break;
        case METHODID_LIST_DESIGN_FILES:
          serviceImpl.listDesignFiles((io.github.panyam.agni.v1.webapi.ListDesignFilesRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListDesignFilesResponse>) responseObserver);
          break;
        case METHODID_PROPOSE_DESIGNS:
          serviceImpl.proposeDesigns((io.github.panyam.agni.v1.webapi.ProposeDesignsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ProposeDesignsResponse>) responseObserver);
          break;
        case METHODID_DECLARE_COMPANION:
          serviceImpl.declareCompanion((io.github.panyam.agni.v1.webapi.DeclareCompanionRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.DeclareCompanionResponse>) responseObserver);
          break;
        case METHODID_WRITE_MOUNT_FILES:
          serviceImpl.writeMountFiles((io.github.panyam.agni.v1.webapi.WriteMountFilesRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.WriteMountFilesResponse>) responseObserver);
          break;
        case METHODID_LIST_MOUNT_WRITES:
          serviceImpl.listMountWrites((io.github.panyam.agni.v1.webapi.ListMountWritesRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListMountWritesResponse>) responseObserver);
          break;
        case METHODID_STAT_MOUNT_FILES:
          serviceImpl.statMountFiles((io.github.panyam.agni.v1.webapi.StatMountFilesRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.StatMountFilesResponse>) responseObserver);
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
          getListMountsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListMountsRequest,
              io.github.panyam.agni.v1.webapi.ListMountsResponse>(
                service, METHODID_LIST_MOUNTS)))
        .addMethod(
          getGetMountMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetMountRequest,
              io.github.panyam.agni.v1.webapi.Mount>(
                service, METHODID_GET_MOUNT)))
        .addMethod(
          getCreateMountMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.CreateMountRequest,
              io.github.panyam.agni.v1.webapi.Mount>(
                service, METHODID_CREATE_MOUNT)))
        .addMethod(
          getDeleteMountMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.DeleteMountRequest,
              io.github.panyam.agni.v1.webapi.DeleteMountResponse>(
                service, METHODID_DELETE_MOUNT)))
        .addMethod(
          getCreateMountWebhookMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.CreateMountWebhookRequest,
              io.github.panyam.agni.v1.webapi.MountWebhook>(
                service, METHODID_CREATE_MOUNT_WEBHOOK)))
        .addMethod(
          getListDirMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListDirRequest,
              io.github.panyam.agni.v1.webapi.ListDirResponse>(
                service, METHODID_LIST_DIR)))
        .addMethod(
          getListDesignFilesMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListDesignFilesRequest,
              io.github.panyam.agni.v1.webapi.ListDesignFilesResponse>(
                service, METHODID_LIST_DESIGN_FILES)))
        .addMethod(
          getProposeDesignsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ProposeDesignsRequest,
              io.github.panyam.agni.v1.webapi.ProposeDesignsResponse>(
                service, METHODID_PROPOSE_DESIGNS)))
        .addMethod(
          getDeclareCompanionMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.DeclareCompanionRequest,
              io.github.panyam.agni.v1.webapi.DeclareCompanionResponse>(
                service, METHODID_DECLARE_COMPANION)))
        .addMethod(
          getWriteMountFilesMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.WriteMountFilesRequest,
              io.github.panyam.agni.v1.webapi.WriteMountFilesResponse>(
                service, METHODID_WRITE_MOUNT_FILES)))
        .addMethod(
          getListMountWritesMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListMountWritesRequest,
              io.github.panyam.agni.v1.webapi.ListMountWritesResponse>(
                service, METHODID_LIST_MOUNT_WRITES)))
        .addMethod(
          getStatMountFilesMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.StatMountFilesRequest,
              io.github.panyam.agni.v1.webapi.StatMountFilesResponse>(
                service, METHODID_STAT_MOUNT_FILES)))
        .build();
  }

  private static abstract class WorkspaceServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoFileDescriptorSupplier, io.grpc.protobuf.ProtoServiceDescriptorSupplier {
    WorkspaceServiceBaseDescriptorSupplier() {}

    @java.lang.Override
    public com.google.protobuf.Descriptors.FileDescriptor getFileDescriptor() {
      return io.github.panyam.agni.v1.webapi.WorkspaceProto.getDescriptor();
    }

    @java.lang.Override
    public com.google.protobuf.Descriptors.ServiceDescriptor getServiceDescriptor() {
      return getFileDescriptor().findServiceByName("WorkspaceService");
    }
  }

  private static final class WorkspaceServiceFileDescriptorSupplier
      extends WorkspaceServiceBaseDescriptorSupplier {
    WorkspaceServiceFileDescriptorSupplier() {}
  }

  private static final class WorkspaceServiceMethodDescriptorSupplier
      extends WorkspaceServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoMethodDescriptorSupplier {
    private final java.lang.String methodName;

    WorkspaceServiceMethodDescriptorSupplier(java.lang.String methodName) {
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
      synchronized (WorkspaceServiceGrpc.class) {
        result = serviceDescriptor;
        if (result == null) {
          serviceDescriptor = result = io.grpc.ServiceDescriptor.newBuilder(SERVICE_NAME)
              .setSchemaDescriptor(new WorkspaceServiceFileDescriptorSupplier())
              .addMethod(getListMountsMethod())
              .addMethod(getGetMountMethod())
              .addMethod(getCreateMountMethod())
              .addMethod(getDeleteMountMethod())
              .addMethod(getCreateMountWebhookMethod())
              .addMethod(getListDirMethod())
              .addMethod(getListDesignFilesMethod())
              .addMethod(getProposeDesignsMethod())
              .addMethod(getDeclareCompanionMethod())
              .addMethod(getWriteMountFilesMethod())
              .addMethod(getListMountWritesMethod())
              .addMethod(getStatMountFilesMethod())
              .build();
        }
      }
    }
    return result;
  }
}
