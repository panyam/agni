package io.github.panyam.agni.v1.webapi;

import static io.grpc.MethodDescriptor.generateFullMethodName;

/**
 * <pre>
 * SymbolPackService keeps "symbolPacks/{pack}".
 * </pre>
 */
@io.grpc.stub.annotations.GrpcGenerated
public final class SymbolPackServiceGrpc {

  private SymbolPackServiceGrpc() {}

  public static final java.lang.String SERVICE_NAME = "agni.v1.webapi.SymbolPackService";

  // Static method descriptors that strictly reflect the proto.
  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateSymbolPackRequest,
      io.github.panyam.agni.v1.webapi.SymbolPack> getCreateSymbolPackMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "CreateSymbolPack",
      requestType = io.github.panyam.agni.v1.webapi.CreateSymbolPackRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.SymbolPack.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateSymbolPackRequest,
      io.github.panyam.agni.v1.webapi.SymbolPack> getCreateSymbolPackMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateSymbolPackRequest, io.github.panyam.agni.v1.webapi.SymbolPack> getCreateSymbolPackMethod;
    if ((getCreateSymbolPackMethod = SymbolPackServiceGrpc.getCreateSymbolPackMethod) == null) {
      synchronized (SymbolPackServiceGrpc.class) {
        if ((getCreateSymbolPackMethod = SymbolPackServiceGrpc.getCreateSymbolPackMethod) == null) {
          SymbolPackServiceGrpc.getCreateSymbolPackMethod = getCreateSymbolPackMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.CreateSymbolPackRequest, io.github.panyam.agni.v1.webapi.SymbolPack>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "CreateSymbolPack"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.CreateSymbolPackRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.SymbolPack.getDefaultInstance()))
              .setSchemaDescriptor(new SymbolPackServiceMethodDescriptorSupplier("CreateSymbolPack"))
              .build();
        }
      }
    }
    return getCreateSymbolPackMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetSymbolPackRequest,
      io.github.panyam.agni.v1.webapi.SymbolPack> getGetSymbolPackMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetSymbolPack",
      requestType = io.github.panyam.agni.v1.webapi.GetSymbolPackRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.SymbolPack.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetSymbolPackRequest,
      io.github.panyam.agni.v1.webapi.SymbolPack> getGetSymbolPackMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetSymbolPackRequest, io.github.panyam.agni.v1.webapi.SymbolPack> getGetSymbolPackMethod;
    if ((getGetSymbolPackMethod = SymbolPackServiceGrpc.getGetSymbolPackMethod) == null) {
      synchronized (SymbolPackServiceGrpc.class) {
        if ((getGetSymbolPackMethod = SymbolPackServiceGrpc.getGetSymbolPackMethod) == null) {
          SymbolPackServiceGrpc.getGetSymbolPackMethod = getGetSymbolPackMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetSymbolPackRequest, io.github.panyam.agni.v1.webapi.SymbolPack>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetSymbolPack"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetSymbolPackRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.SymbolPack.getDefaultInstance()))
              .setSchemaDescriptor(new SymbolPackServiceMethodDescriptorSupplier("GetSymbolPack"))
              .build();
        }
      }
    }
    return getGetSymbolPackMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListSymbolPacksRequest,
      io.github.panyam.agni.v1.webapi.ListSymbolPacksResponse> getListSymbolPacksMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListSymbolPacks",
      requestType = io.github.panyam.agni.v1.webapi.ListSymbolPacksRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListSymbolPacksResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListSymbolPacksRequest,
      io.github.panyam.agni.v1.webapi.ListSymbolPacksResponse> getListSymbolPacksMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListSymbolPacksRequest, io.github.panyam.agni.v1.webapi.ListSymbolPacksResponse> getListSymbolPacksMethod;
    if ((getListSymbolPacksMethod = SymbolPackServiceGrpc.getListSymbolPacksMethod) == null) {
      synchronized (SymbolPackServiceGrpc.class) {
        if ((getListSymbolPacksMethod = SymbolPackServiceGrpc.getListSymbolPacksMethod) == null) {
          SymbolPackServiceGrpc.getListSymbolPacksMethod = getListSymbolPacksMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListSymbolPacksRequest, io.github.panyam.agni.v1.webapi.ListSymbolPacksResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListSymbolPacks"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListSymbolPacksRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListSymbolPacksResponse.getDefaultInstance()))
              .setSchemaDescriptor(new SymbolPackServiceMethodDescriptorSupplier("ListSymbolPacks"))
              .build();
        }
      }
    }
    return getListSymbolPacksMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetSymbolPacksRequest,
      io.github.panyam.agni.v1.webapi.BatchGetSymbolPacksResponse> getBatchGetSymbolPacksMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "BatchGetSymbolPacks",
      requestType = io.github.panyam.agni.v1.webapi.BatchGetSymbolPacksRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.BatchGetSymbolPacksResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetSymbolPacksRequest,
      io.github.panyam.agni.v1.webapi.BatchGetSymbolPacksResponse> getBatchGetSymbolPacksMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetSymbolPacksRequest, io.github.panyam.agni.v1.webapi.BatchGetSymbolPacksResponse> getBatchGetSymbolPacksMethod;
    if ((getBatchGetSymbolPacksMethod = SymbolPackServiceGrpc.getBatchGetSymbolPacksMethod) == null) {
      synchronized (SymbolPackServiceGrpc.class) {
        if ((getBatchGetSymbolPacksMethod = SymbolPackServiceGrpc.getBatchGetSymbolPacksMethod) == null) {
          SymbolPackServiceGrpc.getBatchGetSymbolPacksMethod = getBatchGetSymbolPacksMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.BatchGetSymbolPacksRequest, io.github.panyam.agni.v1.webapi.BatchGetSymbolPacksResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "BatchGetSymbolPacks"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchGetSymbolPacksRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchGetSymbolPacksResponse.getDefaultInstance()))
              .setSchemaDescriptor(new SymbolPackServiceMethodDescriptorSupplier("BatchGetSymbolPacks"))
              .build();
        }
      }
    }
    return getBatchGetSymbolPacksMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateSymbolPackRequest,
      io.github.panyam.agni.v1.webapi.SymbolPack> getUpdateSymbolPackMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "UpdateSymbolPack",
      requestType = io.github.panyam.agni.v1.webapi.UpdateSymbolPackRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.SymbolPack.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateSymbolPackRequest,
      io.github.panyam.agni.v1.webapi.SymbolPack> getUpdateSymbolPackMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateSymbolPackRequest, io.github.panyam.agni.v1.webapi.SymbolPack> getUpdateSymbolPackMethod;
    if ((getUpdateSymbolPackMethod = SymbolPackServiceGrpc.getUpdateSymbolPackMethod) == null) {
      synchronized (SymbolPackServiceGrpc.class) {
        if ((getUpdateSymbolPackMethod = SymbolPackServiceGrpc.getUpdateSymbolPackMethod) == null) {
          SymbolPackServiceGrpc.getUpdateSymbolPackMethod = getUpdateSymbolPackMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.UpdateSymbolPackRequest, io.github.panyam.agni.v1.webapi.SymbolPack>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "UpdateSymbolPack"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.UpdateSymbolPackRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.SymbolPack.getDefaultInstance()))
              .setSchemaDescriptor(new SymbolPackServiceMethodDescriptorSupplier("UpdateSymbolPack"))
              .build();
        }
      }
    }
    return getUpdateSymbolPackMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteSymbolPackRequest,
      com.google.protobuf.Empty> getDeleteSymbolPackMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "DeleteSymbolPack",
      requestType = io.github.panyam.agni.v1.webapi.DeleteSymbolPackRequest.class,
      responseType = com.google.protobuf.Empty.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteSymbolPackRequest,
      com.google.protobuf.Empty> getDeleteSymbolPackMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteSymbolPackRequest, com.google.protobuf.Empty> getDeleteSymbolPackMethod;
    if ((getDeleteSymbolPackMethod = SymbolPackServiceGrpc.getDeleteSymbolPackMethod) == null) {
      synchronized (SymbolPackServiceGrpc.class) {
        if ((getDeleteSymbolPackMethod = SymbolPackServiceGrpc.getDeleteSymbolPackMethod) == null) {
          SymbolPackServiceGrpc.getDeleteSymbolPackMethod = getDeleteSymbolPackMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.DeleteSymbolPackRequest, com.google.protobuf.Empty>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "DeleteSymbolPack"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.DeleteSymbolPackRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  com.google.protobuf.Empty.getDefaultInstance()))
              .setSchemaDescriptor(new SymbolPackServiceMethodDescriptorSupplier("DeleteSymbolPack"))
              .build();
        }
      }
    }
    return getDeleteSymbolPackMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ImportSymbolPackFilesRequest,
      io.github.panyam.agni.v1.webapi.SymbolPack> getImportSymbolPackFilesMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ImportSymbolPackFiles",
      requestType = io.github.panyam.agni.v1.webapi.ImportSymbolPackFilesRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.SymbolPack.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ImportSymbolPackFilesRequest,
      io.github.panyam.agni.v1.webapi.SymbolPack> getImportSymbolPackFilesMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ImportSymbolPackFilesRequest, io.github.panyam.agni.v1.webapi.SymbolPack> getImportSymbolPackFilesMethod;
    if ((getImportSymbolPackFilesMethod = SymbolPackServiceGrpc.getImportSymbolPackFilesMethod) == null) {
      synchronized (SymbolPackServiceGrpc.class) {
        if ((getImportSymbolPackFilesMethod = SymbolPackServiceGrpc.getImportSymbolPackFilesMethod) == null) {
          SymbolPackServiceGrpc.getImportSymbolPackFilesMethod = getImportSymbolPackFilesMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ImportSymbolPackFilesRequest, io.github.panyam.agni.v1.webapi.SymbolPack>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ImportSymbolPackFiles"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ImportSymbolPackFilesRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.SymbolPack.getDefaultInstance()))
              .setSchemaDescriptor(new SymbolPackServiceMethodDescriptorSupplier("ImportSymbolPackFiles"))
              .build();
        }
      }
    }
    return getImportSymbolPackFilesMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetSymbolRequest,
      io.github.panyam.agni.v1.webapi.Symbol> getGetSymbolMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetSymbol",
      requestType = io.github.panyam.agni.v1.webapi.GetSymbolRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Symbol.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetSymbolRequest,
      io.github.panyam.agni.v1.webapi.Symbol> getGetSymbolMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetSymbolRequest, io.github.panyam.agni.v1.webapi.Symbol> getGetSymbolMethod;
    if ((getGetSymbolMethod = SymbolPackServiceGrpc.getGetSymbolMethod) == null) {
      synchronized (SymbolPackServiceGrpc.class) {
        if ((getGetSymbolMethod = SymbolPackServiceGrpc.getGetSymbolMethod) == null) {
          SymbolPackServiceGrpc.getGetSymbolMethod = getGetSymbolMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetSymbolRequest, io.github.panyam.agni.v1.webapi.Symbol>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetSymbol"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetSymbolRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Symbol.getDefaultInstance()))
              .setSchemaDescriptor(new SymbolPackServiceMethodDescriptorSupplier("GetSymbol"))
              .build();
        }
      }
    }
    return getGetSymbolMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetSymbolsRequest,
      io.github.panyam.agni.v1.webapi.BatchGetSymbolsResponse> getBatchGetSymbolsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "BatchGetSymbols",
      requestType = io.github.panyam.agni.v1.webapi.BatchGetSymbolsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.BatchGetSymbolsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetSymbolsRequest,
      io.github.panyam.agni.v1.webapi.BatchGetSymbolsResponse> getBatchGetSymbolsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchGetSymbolsRequest, io.github.panyam.agni.v1.webapi.BatchGetSymbolsResponse> getBatchGetSymbolsMethod;
    if ((getBatchGetSymbolsMethod = SymbolPackServiceGrpc.getBatchGetSymbolsMethod) == null) {
      synchronized (SymbolPackServiceGrpc.class) {
        if ((getBatchGetSymbolsMethod = SymbolPackServiceGrpc.getBatchGetSymbolsMethod) == null) {
          SymbolPackServiceGrpc.getBatchGetSymbolsMethod = getBatchGetSymbolsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.BatchGetSymbolsRequest, io.github.panyam.agni.v1.webapi.BatchGetSymbolsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "BatchGetSymbols"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchGetSymbolsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchGetSymbolsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new SymbolPackServiceMethodDescriptorSupplier("BatchGetSymbols"))
              .build();
        }
      }
    }
    return getBatchGetSymbolsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListSymbolsRequest,
      io.github.panyam.agni.v1.webapi.ListSymbolsResponse> getListSymbolsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListSymbols",
      requestType = io.github.panyam.agni.v1.webapi.ListSymbolsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListSymbolsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListSymbolsRequest,
      io.github.panyam.agni.v1.webapi.ListSymbolsResponse> getListSymbolsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListSymbolsRequest, io.github.panyam.agni.v1.webapi.ListSymbolsResponse> getListSymbolsMethod;
    if ((getListSymbolsMethod = SymbolPackServiceGrpc.getListSymbolsMethod) == null) {
      synchronized (SymbolPackServiceGrpc.class) {
        if ((getListSymbolsMethod = SymbolPackServiceGrpc.getListSymbolsMethod) == null) {
          SymbolPackServiceGrpc.getListSymbolsMethod = getListSymbolsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListSymbolsRequest, io.github.panyam.agni.v1.webapi.ListSymbolsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListSymbols"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListSymbolsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListSymbolsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new SymbolPackServiceMethodDescriptorSupplier("ListSymbols"))
              .build();
        }
      }
    }
    return getListSymbolsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateSymbolRequest,
      io.github.panyam.agni.v1.webapi.Symbol> getCreateSymbolMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "CreateSymbol",
      requestType = io.github.panyam.agni.v1.webapi.CreateSymbolRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Symbol.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateSymbolRequest,
      io.github.panyam.agni.v1.webapi.Symbol> getCreateSymbolMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateSymbolRequest, io.github.panyam.agni.v1.webapi.Symbol> getCreateSymbolMethod;
    if ((getCreateSymbolMethod = SymbolPackServiceGrpc.getCreateSymbolMethod) == null) {
      synchronized (SymbolPackServiceGrpc.class) {
        if ((getCreateSymbolMethod = SymbolPackServiceGrpc.getCreateSymbolMethod) == null) {
          SymbolPackServiceGrpc.getCreateSymbolMethod = getCreateSymbolMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.CreateSymbolRequest, io.github.panyam.agni.v1.webapi.Symbol>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "CreateSymbol"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.CreateSymbolRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Symbol.getDefaultInstance()))
              .setSchemaDescriptor(new SymbolPackServiceMethodDescriptorSupplier("CreateSymbol"))
              .build();
        }
      }
    }
    return getCreateSymbolMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateSymbolRequest,
      io.github.panyam.agni.v1.webapi.Symbol> getUpdateSymbolMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "UpdateSymbol",
      requestType = io.github.panyam.agni.v1.webapi.UpdateSymbolRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Symbol.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateSymbolRequest,
      io.github.panyam.agni.v1.webapi.Symbol> getUpdateSymbolMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateSymbolRequest, io.github.panyam.agni.v1.webapi.Symbol> getUpdateSymbolMethod;
    if ((getUpdateSymbolMethod = SymbolPackServiceGrpc.getUpdateSymbolMethod) == null) {
      synchronized (SymbolPackServiceGrpc.class) {
        if ((getUpdateSymbolMethod = SymbolPackServiceGrpc.getUpdateSymbolMethod) == null) {
          SymbolPackServiceGrpc.getUpdateSymbolMethod = getUpdateSymbolMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.UpdateSymbolRequest, io.github.panyam.agni.v1.webapi.Symbol>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "UpdateSymbol"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.UpdateSymbolRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Symbol.getDefaultInstance()))
              .setSchemaDescriptor(new SymbolPackServiceMethodDescriptorSupplier("UpdateSymbol"))
              .build();
        }
      }
    }
    return getUpdateSymbolMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteSymbolRequest,
      com.google.protobuf.Empty> getDeleteSymbolMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "DeleteSymbol",
      requestType = io.github.panyam.agni.v1.webapi.DeleteSymbolRequest.class,
      responseType = com.google.protobuf.Empty.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteSymbolRequest,
      com.google.protobuf.Empty> getDeleteSymbolMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteSymbolRequest, com.google.protobuf.Empty> getDeleteSymbolMethod;
    if ((getDeleteSymbolMethod = SymbolPackServiceGrpc.getDeleteSymbolMethod) == null) {
      synchronized (SymbolPackServiceGrpc.class) {
        if ((getDeleteSymbolMethod = SymbolPackServiceGrpc.getDeleteSymbolMethod) == null) {
          SymbolPackServiceGrpc.getDeleteSymbolMethod = getDeleteSymbolMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.DeleteSymbolRequest, com.google.protobuf.Empty>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "DeleteSymbol"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.DeleteSymbolRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  com.google.protobuf.Empty.getDefaultInstance()))
              .setSchemaDescriptor(new SymbolPackServiceMethodDescriptorSupplier("DeleteSymbol"))
              .build();
        }
      }
    }
    return getDeleteSymbolMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateSymbolsRequest,
      io.github.panyam.agni.v1.webapi.BatchUpdateSymbolsResponse> getBatchUpdateSymbolsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "BatchUpdateSymbols",
      requestType = io.github.panyam.agni.v1.webapi.BatchUpdateSymbolsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.BatchUpdateSymbolsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateSymbolsRequest,
      io.github.panyam.agni.v1.webapi.BatchUpdateSymbolsResponse> getBatchUpdateSymbolsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.BatchUpdateSymbolsRequest, io.github.panyam.agni.v1.webapi.BatchUpdateSymbolsResponse> getBatchUpdateSymbolsMethod;
    if ((getBatchUpdateSymbolsMethod = SymbolPackServiceGrpc.getBatchUpdateSymbolsMethod) == null) {
      synchronized (SymbolPackServiceGrpc.class) {
        if ((getBatchUpdateSymbolsMethod = SymbolPackServiceGrpc.getBatchUpdateSymbolsMethod) == null) {
          SymbolPackServiceGrpc.getBatchUpdateSymbolsMethod = getBatchUpdateSymbolsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.BatchUpdateSymbolsRequest, io.github.panyam.agni.v1.webapi.BatchUpdateSymbolsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "BatchUpdateSymbols"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchUpdateSymbolsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.BatchUpdateSymbolsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new SymbolPackServiceMethodDescriptorSupplier("BatchUpdateSymbols"))
              .build();
        }
      }
    }
    return getBatchUpdateSymbolsMethod;
  }

  /**
   * Creates a new async stub that supports all call types for the service
   */
  public static SymbolPackServiceStub newStub(io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<SymbolPackServiceStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<SymbolPackServiceStub>() {
        @java.lang.Override
        public SymbolPackServiceStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new SymbolPackServiceStub(channel, callOptions);
        }
      };
    return SymbolPackServiceStub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports all types of calls on the service
   */
  public static SymbolPackServiceBlockingV2Stub newBlockingV2Stub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<SymbolPackServiceBlockingV2Stub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<SymbolPackServiceBlockingV2Stub>() {
        @java.lang.Override
        public SymbolPackServiceBlockingV2Stub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new SymbolPackServiceBlockingV2Stub(channel, callOptions);
        }
      };
    return SymbolPackServiceBlockingV2Stub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports unary and streaming output calls on the service
   */
  public static SymbolPackServiceBlockingStub newBlockingStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<SymbolPackServiceBlockingStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<SymbolPackServiceBlockingStub>() {
        @java.lang.Override
        public SymbolPackServiceBlockingStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new SymbolPackServiceBlockingStub(channel, callOptions);
        }
      };
    return SymbolPackServiceBlockingStub.newStub(factory, channel);
  }

  /**
   * Creates a new ListenableFuture-style stub that supports unary calls on the service
   */
  public static SymbolPackServiceFutureStub newFutureStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<SymbolPackServiceFutureStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<SymbolPackServiceFutureStub>() {
        @java.lang.Override
        public SymbolPackServiceFutureStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new SymbolPackServiceFutureStub(channel, callOptions);
        }
      };
    return SymbolPackServiceFutureStub.newStub(factory, channel);
  }

  /**
   * <pre>
   * SymbolPackService keeps "symbolPacks/{pack}".
   * </pre>
   */
  public interface AsyncService {

    /**
     * <pre>
     * CreateSymbolPack keeps a new pack. A source that does not resolve is INVALID_ARGUMENT, naming
     * what it looked for.
     * </pre>
     */
    default void createSymbolPack(io.github.panyam.agni.v1.webapi.CreateSymbolPackRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.SymbolPack> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getCreateSymbolPackMethod(), responseObserver);
    }

    /**
     * <pre>
     * GetSymbolPack returns one pack, as a draft leaves it when one is named.
     * </pre>
     */
    default void getSymbolPack(io.github.panyam.agni.v1.webapi.GetSymbolPackRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.SymbolPack> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetSymbolPackMethod(), responseObserver);
    }

    /**
     * <pre>
     * ListSymbolPacks lists the server's packs by name.
     * </pre>
     */
    default void listSymbolPacks(io.github.panyam.agni.v1.webapi.ListSymbolPacksRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListSymbolPacksResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListSymbolPacksMethod(), responseObserver);
    }

    /**
     * <pre>
     * BatchGetSymbolPacks returns the packs names lists, in that order. A pack the server lacks fails
     * the batch with NOT_FOUND.
     * </pre>
     */
    default void batchGetSymbolPacks(io.github.panyam.agni.v1.webapi.BatchGetSymbolPacksRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetSymbolPacksResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getBatchGetSymbolPacksMethod(), responseObserver);
    }

    /**
     * <pre>
     * UpdateSymbolPack writes the fields update_mask names into the draft. An empty mask replaces the
     * whole config. A source that does not resolve is INVALID_ARGUMENT.
     * </pre>
     */
    default void updateSymbolPack(io.github.panyam.agni.v1.webapi.UpdateSymbolPackRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.SymbolPack> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getUpdateSymbolPackMethod(), responseObserver);
    }

    /**
     * <pre>
     * DeleteSymbolPack removes a pack and its drafts.
     * </pre>
     */
    default void deleteSymbolPack(io.github.panyam.agni.v1.webapi.DeleteSymbolPackRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getDeleteSymbolPackMethod(), responseObserver);
    }

    /**
     * <pre>
     * ImportSymbolPackFiles makes a pack's own files the ones given, creating the pack when it is
     * missing. Its source becomes its own files.
     * </pre>
     */
    default void importSymbolPackFiles(io.github.panyam.agni.v1.webapi.ImportSymbolPackFilesRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.SymbolPack> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getImportSymbolPackFilesMethod(), responseObserver);
    }

    /**
     * <pre>
     * GetSymbol answers one key, "symbolPacks/{pack}/symbols/{key}" with the key path-escaped. A key
     * the pack does not answer is NOT_FOUND.
     * </pre>
     */
    default void getSymbol(io.github.panyam.agni.v1.webapi.GetSymbolRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Symbol> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetSymbolMethod(), responseObserver);
    }

    /**
     * <pre>
     * BatchGetSymbols answers several keys at once, in order. A key the pack does not answer is left
     * out of symbols and listed in missing, since a design asks for symbols other packs may answer.
     * </pre>
     */
    default void batchGetSymbols(io.github.panyam.agni.v1.webapi.BatchGetSymbolsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetSymbolsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getBatchGetSymbolsMethod(), responseObserver);
    }

    /**
     * <pre>
     * ListSymbols lists the keys a pack answers, by key, without their content.
     * </pre>
     */
    default void listSymbols(io.github.panyam.agni.v1.webapi.ListSymbolsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListSymbolsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListSymbolsMethod(), responseObserver);
    }

    /**
     * <pre>
     * CreateSymbol adds a symbol to a pack's own files, in the draft. A key the draft's pack answers
     * is ALREADY_EXISTS. A pack whose source is a mount folder is FAILED_PRECONDITION, since its
     * symbols change at the mount.
     * </pre>
     */
    default void createSymbol(io.github.panyam.agni.v1.webapi.CreateSymbolRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Symbol> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getCreateSymbolMethod(), responseObserver);
    }

    /**
     * <pre>
     * UpdateSymbol replaces a symbol's content, in the draft. A key the pack does not answer is
     * NOT_FOUND, unless allow_missing adds it.
     * </pre>
     */
    default void updateSymbol(io.github.panyam.agni.v1.webapi.UpdateSymbolRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Symbol> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getUpdateSymbolMethod(), responseObserver);
    }

    /**
     * <pre>
     * DeleteSymbol removes a symbol from a pack's own files, in the draft.
     * </pre>
     */
    default void deleteSymbol(io.github.panyam.agni.v1.webapi.DeleteSymbolRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getDeleteSymbolMethod(), responseObserver);
    }

    /**
     * <pre>
     * BatchUpdateSymbols applies several updates to one draft, in order, as one write.
     * </pre>
     */
    default void batchUpdateSymbols(io.github.panyam.agni.v1.webapi.BatchUpdateSymbolsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchUpdateSymbolsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getBatchUpdateSymbolsMethod(), responseObserver);
    }
  }

  /**
   * Base class for the server implementation of the service SymbolPackService.
   * <pre>
   * SymbolPackService keeps "symbolPacks/{pack}".
   * </pre>
   */
  public static abstract class SymbolPackServiceImplBase
      implements io.grpc.BindableService, AsyncService {

    @java.lang.Override public final io.grpc.ServerServiceDefinition bindService() {
      return SymbolPackServiceGrpc.bindService(this);
    }
  }

  /**
   * A stub to allow clients to do asynchronous rpc calls to service SymbolPackService.
   * <pre>
   * SymbolPackService keeps "symbolPacks/{pack}".
   * </pre>
   */
  public static final class SymbolPackServiceStub
      extends io.grpc.stub.AbstractAsyncStub<SymbolPackServiceStub> {
    private SymbolPackServiceStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected SymbolPackServiceStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new SymbolPackServiceStub(channel, callOptions);
    }

    /**
     * <pre>
     * CreateSymbolPack keeps a new pack. A source that does not resolve is INVALID_ARGUMENT, naming
     * what it looked for.
     * </pre>
     */
    public void createSymbolPack(io.github.panyam.agni.v1.webapi.CreateSymbolPackRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.SymbolPack> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getCreateSymbolPackMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * GetSymbolPack returns one pack, as a draft leaves it when one is named.
     * </pre>
     */
    public void getSymbolPack(io.github.panyam.agni.v1.webapi.GetSymbolPackRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.SymbolPack> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetSymbolPackMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ListSymbolPacks lists the server's packs by name.
     * </pre>
     */
    public void listSymbolPacks(io.github.panyam.agni.v1.webapi.ListSymbolPacksRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListSymbolPacksResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListSymbolPacksMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * BatchGetSymbolPacks returns the packs names lists, in that order. A pack the server lacks fails
     * the batch with NOT_FOUND.
     * </pre>
     */
    public void batchGetSymbolPacks(io.github.panyam.agni.v1.webapi.BatchGetSymbolPacksRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetSymbolPacksResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getBatchGetSymbolPacksMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * UpdateSymbolPack writes the fields update_mask names into the draft. An empty mask replaces the
     * whole config. A source that does not resolve is INVALID_ARGUMENT.
     * </pre>
     */
    public void updateSymbolPack(io.github.panyam.agni.v1.webapi.UpdateSymbolPackRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.SymbolPack> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getUpdateSymbolPackMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * DeleteSymbolPack removes a pack and its drafts.
     * </pre>
     */
    public void deleteSymbolPack(io.github.panyam.agni.v1.webapi.DeleteSymbolPackRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getDeleteSymbolPackMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ImportSymbolPackFiles makes a pack's own files the ones given, creating the pack when it is
     * missing. Its source becomes its own files.
     * </pre>
     */
    public void importSymbolPackFiles(io.github.panyam.agni.v1.webapi.ImportSymbolPackFilesRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.SymbolPack> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getImportSymbolPackFilesMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * GetSymbol answers one key, "symbolPacks/{pack}/symbols/{key}" with the key path-escaped. A key
     * the pack does not answer is NOT_FOUND.
     * </pre>
     */
    public void getSymbol(io.github.panyam.agni.v1.webapi.GetSymbolRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Symbol> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetSymbolMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * BatchGetSymbols answers several keys at once, in order. A key the pack does not answer is left
     * out of symbols and listed in missing, since a design asks for symbols other packs may answer.
     * </pre>
     */
    public void batchGetSymbols(io.github.panyam.agni.v1.webapi.BatchGetSymbolsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetSymbolsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getBatchGetSymbolsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ListSymbols lists the keys a pack answers, by key, without their content.
     * </pre>
     */
    public void listSymbols(io.github.panyam.agni.v1.webapi.ListSymbolsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListSymbolsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListSymbolsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * CreateSymbol adds a symbol to a pack's own files, in the draft. A key the draft's pack answers
     * is ALREADY_EXISTS. A pack whose source is a mount folder is FAILED_PRECONDITION, since its
     * symbols change at the mount.
     * </pre>
     */
    public void createSymbol(io.github.panyam.agni.v1.webapi.CreateSymbolRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Symbol> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getCreateSymbolMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * UpdateSymbol replaces a symbol's content, in the draft. A key the pack does not answer is
     * NOT_FOUND, unless allow_missing adds it.
     * </pre>
     */
    public void updateSymbol(io.github.panyam.agni.v1.webapi.UpdateSymbolRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Symbol> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getUpdateSymbolMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * DeleteSymbol removes a symbol from a pack's own files, in the draft.
     * </pre>
     */
    public void deleteSymbol(io.github.panyam.agni.v1.webapi.DeleteSymbolRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getDeleteSymbolMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * BatchUpdateSymbols applies several updates to one draft, in order, as one write.
     * </pre>
     */
    public void batchUpdateSymbols(io.github.panyam.agni.v1.webapi.BatchUpdateSymbolsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchUpdateSymbolsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getBatchUpdateSymbolsMethod(), getCallOptions()), request, responseObserver);
    }
  }

  /**
   * A stub to allow clients to do synchronous rpc calls to service SymbolPackService.
   * <pre>
   * SymbolPackService keeps "symbolPacks/{pack}".
   * </pre>
   */
  public static final class SymbolPackServiceBlockingV2Stub
      extends io.grpc.stub.AbstractBlockingStub<SymbolPackServiceBlockingV2Stub> {
    private SymbolPackServiceBlockingV2Stub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected SymbolPackServiceBlockingV2Stub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new SymbolPackServiceBlockingV2Stub(channel, callOptions);
    }

    /**
     * <pre>
     * CreateSymbolPack keeps a new pack. A source that does not resolve is INVALID_ARGUMENT, naming
     * what it looked for.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.SymbolPack createSymbolPack(io.github.panyam.agni.v1.webapi.CreateSymbolPackRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getCreateSymbolPackMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetSymbolPack returns one pack, as a draft leaves it when one is named.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.SymbolPack getSymbolPack(io.github.panyam.agni.v1.webapi.GetSymbolPackRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetSymbolPackMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListSymbolPacks lists the server's packs by name.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListSymbolPacksResponse listSymbolPacks(io.github.panyam.agni.v1.webapi.ListSymbolPacksRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListSymbolPacksMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchGetSymbolPacks returns the packs names lists, in that order. A pack the server lacks fails
     * the batch with NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchGetSymbolPacksResponse batchGetSymbolPacks(io.github.panyam.agni.v1.webapi.BatchGetSymbolPacksRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getBatchGetSymbolPacksMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateSymbolPack writes the fields update_mask names into the draft. An empty mask replaces the
     * whole config. A source that does not resolve is INVALID_ARGUMENT.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.SymbolPack updateSymbolPack(io.github.panyam.agni.v1.webapi.UpdateSymbolPackRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getUpdateSymbolPackMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteSymbolPack removes a pack and its drafts.
     * </pre>
     */
    public com.google.protobuf.Empty deleteSymbolPack(io.github.panyam.agni.v1.webapi.DeleteSymbolPackRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getDeleteSymbolPackMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ImportSymbolPackFiles makes a pack's own files the ones given, creating the pack when it is
     * missing. Its source becomes its own files.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.SymbolPack importSymbolPackFiles(io.github.panyam.agni.v1.webapi.ImportSymbolPackFilesRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getImportSymbolPackFilesMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetSymbol answers one key, "symbolPacks/{pack}/symbols/{key}" with the key path-escaped. A key
     * the pack does not answer is NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Symbol getSymbol(io.github.panyam.agni.v1.webapi.GetSymbolRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetSymbolMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchGetSymbols answers several keys at once, in order. A key the pack does not answer is left
     * out of symbols and listed in missing, since a design asks for symbols other packs may answer.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchGetSymbolsResponse batchGetSymbols(io.github.panyam.agni.v1.webapi.BatchGetSymbolsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getBatchGetSymbolsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListSymbols lists the keys a pack answers, by key, without their content.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListSymbolsResponse listSymbols(io.github.panyam.agni.v1.webapi.ListSymbolsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListSymbolsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * CreateSymbol adds a symbol to a pack's own files, in the draft. A key the draft's pack answers
     * is ALREADY_EXISTS. A pack whose source is a mount folder is FAILED_PRECONDITION, since its
     * symbols change at the mount.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Symbol createSymbol(io.github.panyam.agni.v1.webapi.CreateSymbolRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getCreateSymbolMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateSymbol replaces a symbol's content, in the draft. A key the pack does not answer is
     * NOT_FOUND, unless allow_missing adds it.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Symbol updateSymbol(io.github.panyam.agni.v1.webapi.UpdateSymbolRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getUpdateSymbolMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteSymbol removes a symbol from a pack's own files, in the draft.
     * </pre>
     */
    public com.google.protobuf.Empty deleteSymbol(io.github.panyam.agni.v1.webapi.DeleteSymbolRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getDeleteSymbolMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchUpdateSymbols applies several updates to one draft, in order, as one write.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchUpdateSymbolsResponse batchUpdateSymbols(io.github.panyam.agni.v1.webapi.BatchUpdateSymbolsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getBatchUpdateSymbolsMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do limited synchronous rpc calls to service SymbolPackService.
   * <pre>
   * SymbolPackService keeps "symbolPacks/{pack}".
   * </pre>
   */
  public static final class SymbolPackServiceBlockingStub
      extends io.grpc.stub.AbstractBlockingStub<SymbolPackServiceBlockingStub> {
    private SymbolPackServiceBlockingStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected SymbolPackServiceBlockingStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new SymbolPackServiceBlockingStub(channel, callOptions);
    }

    /**
     * <pre>
     * CreateSymbolPack keeps a new pack. A source that does not resolve is INVALID_ARGUMENT, naming
     * what it looked for.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.SymbolPack createSymbolPack(io.github.panyam.agni.v1.webapi.CreateSymbolPackRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getCreateSymbolPackMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetSymbolPack returns one pack, as a draft leaves it when one is named.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.SymbolPack getSymbolPack(io.github.panyam.agni.v1.webapi.GetSymbolPackRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetSymbolPackMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListSymbolPacks lists the server's packs by name.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListSymbolPacksResponse listSymbolPacks(io.github.panyam.agni.v1.webapi.ListSymbolPacksRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListSymbolPacksMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchGetSymbolPacks returns the packs names lists, in that order. A pack the server lacks fails
     * the batch with NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchGetSymbolPacksResponse batchGetSymbolPacks(io.github.panyam.agni.v1.webapi.BatchGetSymbolPacksRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getBatchGetSymbolPacksMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateSymbolPack writes the fields update_mask names into the draft. An empty mask replaces the
     * whole config. A source that does not resolve is INVALID_ARGUMENT.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.SymbolPack updateSymbolPack(io.github.panyam.agni.v1.webapi.UpdateSymbolPackRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getUpdateSymbolPackMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteSymbolPack removes a pack and its drafts.
     * </pre>
     */
    public com.google.protobuf.Empty deleteSymbolPack(io.github.panyam.agni.v1.webapi.DeleteSymbolPackRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getDeleteSymbolPackMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ImportSymbolPackFiles makes a pack's own files the ones given, creating the pack when it is
     * missing. Its source becomes its own files.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.SymbolPack importSymbolPackFiles(io.github.panyam.agni.v1.webapi.ImportSymbolPackFilesRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getImportSymbolPackFilesMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetSymbol answers one key, "symbolPacks/{pack}/symbols/{key}" with the key path-escaped. A key
     * the pack does not answer is NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Symbol getSymbol(io.github.panyam.agni.v1.webapi.GetSymbolRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetSymbolMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchGetSymbols answers several keys at once, in order. A key the pack does not answer is left
     * out of symbols and listed in missing, since a design asks for symbols other packs may answer.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchGetSymbolsResponse batchGetSymbols(io.github.panyam.agni.v1.webapi.BatchGetSymbolsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getBatchGetSymbolsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListSymbols lists the keys a pack answers, by key, without their content.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListSymbolsResponse listSymbols(io.github.panyam.agni.v1.webapi.ListSymbolsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListSymbolsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * CreateSymbol adds a symbol to a pack's own files, in the draft. A key the draft's pack answers
     * is ALREADY_EXISTS. A pack whose source is a mount folder is FAILED_PRECONDITION, since its
     * symbols change at the mount.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Symbol createSymbol(io.github.panyam.agni.v1.webapi.CreateSymbolRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getCreateSymbolMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateSymbol replaces a symbol's content, in the draft. A key the pack does not answer is
     * NOT_FOUND, unless allow_missing adds it.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Symbol updateSymbol(io.github.panyam.agni.v1.webapi.UpdateSymbolRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getUpdateSymbolMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteSymbol removes a symbol from a pack's own files, in the draft.
     * </pre>
     */
    public com.google.protobuf.Empty deleteSymbol(io.github.panyam.agni.v1.webapi.DeleteSymbolRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getDeleteSymbolMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * BatchUpdateSymbols applies several updates to one draft, in order, as one write.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.BatchUpdateSymbolsResponse batchUpdateSymbols(io.github.panyam.agni.v1.webapi.BatchUpdateSymbolsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getBatchUpdateSymbolsMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do ListenableFuture-style rpc calls to service SymbolPackService.
   * <pre>
   * SymbolPackService keeps "symbolPacks/{pack}".
   * </pre>
   */
  public static final class SymbolPackServiceFutureStub
      extends io.grpc.stub.AbstractFutureStub<SymbolPackServiceFutureStub> {
    private SymbolPackServiceFutureStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected SymbolPackServiceFutureStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new SymbolPackServiceFutureStub(channel, callOptions);
    }

    /**
     * <pre>
     * CreateSymbolPack keeps a new pack. A source that does not resolve is INVALID_ARGUMENT, naming
     * what it looked for.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.SymbolPack> createSymbolPack(
        io.github.panyam.agni.v1.webapi.CreateSymbolPackRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getCreateSymbolPackMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * GetSymbolPack returns one pack, as a draft leaves it when one is named.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.SymbolPack> getSymbolPack(
        io.github.panyam.agni.v1.webapi.GetSymbolPackRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetSymbolPackMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ListSymbolPacks lists the server's packs by name.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListSymbolPacksResponse> listSymbolPacks(
        io.github.panyam.agni.v1.webapi.ListSymbolPacksRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListSymbolPacksMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * BatchGetSymbolPacks returns the packs names lists, in that order. A pack the server lacks fails
     * the batch with NOT_FOUND.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.BatchGetSymbolPacksResponse> batchGetSymbolPacks(
        io.github.panyam.agni.v1.webapi.BatchGetSymbolPacksRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getBatchGetSymbolPacksMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * UpdateSymbolPack writes the fields update_mask names into the draft. An empty mask replaces the
     * whole config. A source that does not resolve is INVALID_ARGUMENT.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.SymbolPack> updateSymbolPack(
        io.github.panyam.agni.v1.webapi.UpdateSymbolPackRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getUpdateSymbolPackMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * DeleteSymbolPack removes a pack and its drafts.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<com.google.protobuf.Empty> deleteSymbolPack(
        io.github.panyam.agni.v1.webapi.DeleteSymbolPackRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getDeleteSymbolPackMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ImportSymbolPackFiles makes a pack's own files the ones given, creating the pack when it is
     * missing. Its source becomes its own files.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.SymbolPack> importSymbolPackFiles(
        io.github.panyam.agni.v1.webapi.ImportSymbolPackFilesRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getImportSymbolPackFilesMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * GetSymbol answers one key, "symbolPacks/{pack}/symbols/{key}" with the key path-escaped. A key
     * the pack does not answer is NOT_FOUND.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Symbol> getSymbol(
        io.github.panyam.agni.v1.webapi.GetSymbolRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetSymbolMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * BatchGetSymbols answers several keys at once, in order. A key the pack does not answer is left
     * out of symbols and listed in missing, since a design asks for symbols other packs may answer.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.BatchGetSymbolsResponse> batchGetSymbols(
        io.github.panyam.agni.v1.webapi.BatchGetSymbolsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getBatchGetSymbolsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ListSymbols lists the keys a pack answers, by key, without their content.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListSymbolsResponse> listSymbols(
        io.github.panyam.agni.v1.webapi.ListSymbolsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListSymbolsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * CreateSymbol adds a symbol to a pack's own files, in the draft. A key the draft's pack answers
     * is ALREADY_EXISTS. A pack whose source is a mount folder is FAILED_PRECONDITION, since its
     * symbols change at the mount.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Symbol> createSymbol(
        io.github.panyam.agni.v1.webapi.CreateSymbolRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getCreateSymbolMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * UpdateSymbol replaces a symbol's content, in the draft. A key the pack does not answer is
     * NOT_FOUND, unless allow_missing adds it.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Symbol> updateSymbol(
        io.github.panyam.agni.v1.webapi.UpdateSymbolRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getUpdateSymbolMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * DeleteSymbol removes a symbol from a pack's own files, in the draft.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<com.google.protobuf.Empty> deleteSymbol(
        io.github.panyam.agni.v1.webapi.DeleteSymbolRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getDeleteSymbolMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * BatchUpdateSymbols applies several updates to one draft, in order, as one write.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.BatchUpdateSymbolsResponse> batchUpdateSymbols(
        io.github.panyam.agni.v1.webapi.BatchUpdateSymbolsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getBatchUpdateSymbolsMethod(), getCallOptions()), request);
    }
  }

  private static final int METHODID_CREATE_SYMBOL_PACK = 0;
  private static final int METHODID_GET_SYMBOL_PACK = 1;
  private static final int METHODID_LIST_SYMBOL_PACKS = 2;
  private static final int METHODID_BATCH_GET_SYMBOL_PACKS = 3;
  private static final int METHODID_UPDATE_SYMBOL_PACK = 4;
  private static final int METHODID_DELETE_SYMBOL_PACK = 5;
  private static final int METHODID_IMPORT_SYMBOL_PACK_FILES = 6;
  private static final int METHODID_GET_SYMBOL = 7;
  private static final int METHODID_BATCH_GET_SYMBOLS = 8;
  private static final int METHODID_LIST_SYMBOLS = 9;
  private static final int METHODID_CREATE_SYMBOL = 10;
  private static final int METHODID_UPDATE_SYMBOL = 11;
  private static final int METHODID_DELETE_SYMBOL = 12;
  private static final int METHODID_BATCH_UPDATE_SYMBOLS = 13;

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
        case METHODID_CREATE_SYMBOL_PACK:
          serviceImpl.createSymbolPack((io.github.panyam.agni.v1.webapi.CreateSymbolPackRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.SymbolPack>) responseObserver);
          break;
        case METHODID_GET_SYMBOL_PACK:
          serviceImpl.getSymbolPack((io.github.panyam.agni.v1.webapi.GetSymbolPackRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.SymbolPack>) responseObserver);
          break;
        case METHODID_LIST_SYMBOL_PACKS:
          serviceImpl.listSymbolPacks((io.github.panyam.agni.v1.webapi.ListSymbolPacksRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListSymbolPacksResponse>) responseObserver);
          break;
        case METHODID_BATCH_GET_SYMBOL_PACKS:
          serviceImpl.batchGetSymbolPacks((io.github.panyam.agni.v1.webapi.BatchGetSymbolPacksRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetSymbolPacksResponse>) responseObserver);
          break;
        case METHODID_UPDATE_SYMBOL_PACK:
          serviceImpl.updateSymbolPack((io.github.panyam.agni.v1.webapi.UpdateSymbolPackRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.SymbolPack>) responseObserver);
          break;
        case METHODID_DELETE_SYMBOL_PACK:
          serviceImpl.deleteSymbolPack((io.github.panyam.agni.v1.webapi.DeleteSymbolPackRequest) request,
              (io.grpc.stub.StreamObserver<com.google.protobuf.Empty>) responseObserver);
          break;
        case METHODID_IMPORT_SYMBOL_PACK_FILES:
          serviceImpl.importSymbolPackFiles((io.github.panyam.agni.v1.webapi.ImportSymbolPackFilesRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.SymbolPack>) responseObserver);
          break;
        case METHODID_GET_SYMBOL:
          serviceImpl.getSymbol((io.github.panyam.agni.v1.webapi.GetSymbolRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Symbol>) responseObserver);
          break;
        case METHODID_BATCH_GET_SYMBOLS:
          serviceImpl.batchGetSymbols((io.github.panyam.agni.v1.webapi.BatchGetSymbolsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchGetSymbolsResponse>) responseObserver);
          break;
        case METHODID_LIST_SYMBOLS:
          serviceImpl.listSymbols((io.github.panyam.agni.v1.webapi.ListSymbolsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListSymbolsResponse>) responseObserver);
          break;
        case METHODID_CREATE_SYMBOL:
          serviceImpl.createSymbol((io.github.panyam.agni.v1.webapi.CreateSymbolRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Symbol>) responseObserver);
          break;
        case METHODID_UPDATE_SYMBOL:
          serviceImpl.updateSymbol((io.github.panyam.agni.v1.webapi.UpdateSymbolRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Symbol>) responseObserver);
          break;
        case METHODID_DELETE_SYMBOL:
          serviceImpl.deleteSymbol((io.github.panyam.agni.v1.webapi.DeleteSymbolRequest) request,
              (io.grpc.stub.StreamObserver<com.google.protobuf.Empty>) responseObserver);
          break;
        case METHODID_BATCH_UPDATE_SYMBOLS:
          serviceImpl.batchUpdateSymbols((io.github.panyam.agni.v1.webapi.BatchUpdateSymbolsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.BatchUpdateSymbolsResponse>) responseObserver);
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
          getCreateSymbolPackMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.CreateSymbolPackRequest,
              io.github.panyam.agni.v1.webapi.SymbolPack>(
                service, METHODID_CREATE_SYMBOL_PACK)))
        .addMethod(
          getGetSymbolPackMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetSymbolPackRequest,
              io.github.panyam.agni.v1.webapi.SymbolPack>(
                service, METHODID_GET_SYMBOL_PACK)))
        .addMethod(
          getListSymbolPacksMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListSymbolPacksRequest,
              io.github.panyam.agni.v1.webapi.ListSymbolPacksResponse>(
                service, METHODID_LIST_SYMBOL_PACKS)))
        .addMethod(
          getBatchGetSymbolPacksMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.BatchGetSymbolPacksRequest,
              io.github.panyam.agni.v1.webapi.BatchGetSymbolPacksResponse>(
                service, METHODID_BATCH_GET_SYMBOL_PACKS)))
        .addMethod(
          getUpdateSymbolPackMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.UpdateSymbolPackRequest,
              io.github.panyam.agni.v1.webapi.SymbolPack>(
                service, METHODID_UPDATE_SYMBOL_PACK)))
        .addMethod(
          getDeleteSymbolPackMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.DeleteSymbolPackRequest,
              com.google.protobuf.Empty>(
                service, METHODID_DELETE_SYMBOL_PACK)))
        .addMethod(
          getImportSymbolPackFilesMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ImportSymbolPackFilesRequest,
              io.github.panyam.agni.v1.webapi.SymbolPack>(
                service, METHODID_IMPORT_SYMBOL_PACK_FILES)))
        .addMethod(
          getGetSymbolMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetSymbolRequest,
              io.github.panyam.agni.v1.webapi.Symbol>(
                service, METHODID_GET_SYMBOL)))
        .addMethod(
          getBatchGetSymbolsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.BatchGetSymbolsRequest,
              io.github.panyam.agni.v1.webapi.BatchGetSymbolsResponse>(
                service, METHODID_BATCH_GET_SYMBOLS)))
        .addMethod(
          getListSymbolsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListSymbolsRequest,
              io.github.panyam.agni.v1.webapi.ListSymbolsResponse>(
                service, METHODID_LIST_SYMBOLS)))
        .addMethod(
          getCreateSymbolMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.CreateSymbolRequest,
              io.github.panyam.agni.v1.webapi.Symbol>(
                service, METHODID_CREATE_SYMBOL)))
        .addMethod(
          getUpdateSymbolMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.UpdateSymbolRequest,
              io.github.panyam.agni.v1.webapi.Symbol>(
                service, METHODID_UPDATE_SYMBOL)))
        .addMethod(
          getDeleteSymbolMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.DeleteSymbolRequest,
              com.google.protobuf.Empty>(
                service, METHODID_DELETE_SYMBOL)))
        .addMethod(
          getBatchUpdateSymbolsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.BatchUpdateSymbolsRequest,
              io.github.panyam.agni.v1.webapi.BatchUpdateSymbolsResponse>(
                service, METHODID_BATCH_UPDATE_SYMBOLS)))
        .build();
  }

  private static abstract class SymbolPackServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoFileDescriptorSupplier, io.grpc.protobuf.ProtoServiceDescriptorSupplier {
    SymbolPackServiceBaseDescriptorSupplier() {}

    @java.lang.Override
    public com.google.protobuf.Descriptors.FileDescriptor getFileDescriptor() {
      return io.github.panyam.agni.v1.webapi.SymbolPacksProto.getDescriptor();
    }

    @java.lang.Override
    public com.google.protobuf.Descriptors.ServiceDescriptor getServiceDescriptor() {
      return getFileDescriptor().findServiceByName("SymbolPackService");
    }
  }

  private static final class SymbolPackServiceFileDescriptorSupplier
      extends SymbolPackServiceBaseDescriptorSupplier {
    SymbolPackServiceFileDescriptorSupplier() {}
  }

  private static final class SymbolPackServiceMethodDescriptorSupplier
      extends SymbolPackServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoMethodDescriptorSupplier {
    private final java.lang.String methodName;

    SymbolPackServiceMethodDescriptorSupplier(java.lang.String methodName) {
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
      synchronized (SymbolPackServiceGrpc.class) {
        result = serviceDescriptor;
        if (result == null) {
          serviceDescriptor = result = io.grpc.ServiceDescriptor.newBuilder(SERVICE_NAME)
              .setSchemaDescriptor(new SymbolPackServiceFileDescriptorSupplier())
              .addMethod(getCreateSymbolPackMethod())
              .addMethod(getGetSymbolPackMethod())
              .addMethod(getListSymbolPacksMethod())
              .addMethod(getBatchGetSymbolPacksMethod())
              .addMethod(getUpdateSymbolPackMethod())
              .addMethod(getDeleteSymbolPackMethod())
              .addMethod(getImportSymbolPackFilesMethod())
              .addMethod(getGetSymbolMethod())
              .addMethod(getBatchGetSymbolsMethod())
              .addMethod(getListSymbolsMethod())
              .addMethod(getCreateSymbolMethod())
              .addMethod(getUpdateSymbolMethod())
              .addMethod(getDeleteSymbolMethod())
              .addMethod(getBatchUpdateSymbolsMethod())
              .build();
        }
      }
    }
    return result;
  }
}
