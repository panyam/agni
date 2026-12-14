package io.github.panyam.agni.v1.webapi;

import static io.grpc.MethodDescriptor.generateFullMethodName;

/**
 * <pre>
 * This file defines LibraryService, which keeps the libraries a server holds (agni issue 2451). A
 * library says how to read a design: where its symbols are, its part libraries, how its BOM's columns
 * map, and the naming lexicon that stamps properties on its nets at ingestion. A design without its
 * libraries reads wrong, so a design names its libraries, and a new revision copies them from its
 * predecessor. What a check runs is in a rule set instead (rulesets.proto).
 * A library is a resource (CONSTRAINTS C23). A report records each library's hash, so a later read can
 * say the design reads differently since.
 * </pre>
 */
@io.grpc.stub.annotations.GrpcGenerated
public final class LibraryServiceGrpc {

  private LibraryServiceGrpc() {}

  public static final java.lang.String SERVICE_NAME = "agni.v1.webapi.LibraryService";

  // Static method descriptors that strictly reflect the proto.
  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateLibraryRequest,
      io.github.panyam.agni.v1.webapi.Library> getCreateLibraryMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "CreateLibrary",
      requestType = io.github.panyam.agni.v1.webapi.CreateLibraryRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Library.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateLibraryRequest,
      io.github.panyam.agni.v1.webapi.Library> getCreateLibraryMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateLibraryRequest, io.github.panyam.agni.v1.webapi.Library> getCreateLibraryMethod;
    if ((getCreateLibraryMethod = LibraryServiceGrpc.getCreateLibraryMethod) == null) {
      synchronized (LibraryServiceGrpc.class) {
        if ((getCreateLibraryMethod = LibraryServiceGrpc.getCreateLibraryMethod) == null) {
          LibraryServiceGrpc.getCreateLibraryMethod = getCreateLibraryMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.CreateLibraryRequest, io.github.panyam.agni.v1.webapi.Library>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "CreateLibrary"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.CreateLibraryRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Library.getDefaultInstance()))
              .setSchemaDescriptor(new LibraryServiceMethodDescriptorSupplier("CreateLibrary"))
              .build();
        }
      }
    }
    return getCreateLibraryMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetLibraryRequest,
      io.github.panyam.agni.v1.webapi.Library> getGetLibraryMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetLibrary",
      requestType = io.github.panyam.agni.v1.webapi.GetLibraryRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Library.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetLibraryRequest,
      io.github.panyam.agni.v1.webapi.Library> getGetLibraryMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetLibraryRequest, io.github.panyam.agni.v1.webapi.Library> getGetLibraryMethod;
    if ((getGetLibraryMethod = LibraryServiceGrpc.getGetLibraryMethod) == null) {
      synchronized (LibraryServiceGrpc.class) {
        if ((getGetLibraryMethod = LibraryServiceGrpc.getGetLibraryMethod) == null) {
          LibraryServiceGrpc.getGetLibraryMethod = getGetLibraryMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetLibraryRequest, io.github.panyam.agni.v1.webapi.Library>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetLibrary"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetLibraryRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Library.getDefaultInstance()))
              .setSchemaDescriptor(new LibraryServiceMethodDescriptorSupplier("GetLibrary"))
              .build();
        }
      }
    }
    return getGetLibraryMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListLibrariesRequest,
      io.github.panyam.agni.v1.webapi.ListLibrariesResponse> getListLibrariesMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListLibraries",
      requestType = io.github.panyam.agni.v1.webapi.ListLibrariesRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListLibrariesResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListLibrariesRequest,
      io.github.panyam.agni.v1.webapi.ListLibrariesResponse> getListLibrariesMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListLibrariesRequest, io.github.panyam.agni.v1.webapi.ListLibrariesResponse> getListLibrariesMethod;
    if ((getListLibrariesMethod = LibraryServiceGrpc.getListLibrariesMethod) == null) {
      synchronized (LibraryServiceGrpc.class) {
        if ((getListLibrariesMethod = LibraryServiceGrpc.getListLibrariesMethod) == null) {
          LibraryServiceGrpc.getListLibrariesMethod = getListLibrariesMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListLibrariesRequest, io.github.panyam.agni.v1.webapi.ListLibrariesResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListLibraries"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListLibrariesRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListLibrariesResponse.getDefaultInstance()))
              .setSchemaDescriptor(new LibraryServiceMethodDescriptorSupplier("ListLibraries"))
              .build();
        }
      }
    }
    return getListLibrariesMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateLibraryRequest,
      io.github.panyam.agni.v1.webapi.Library> getUpdateLibraryMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "UpdateLibrary",
      requestType = io.github.panyam.agni.v1.webapi.UpdateLibraryRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Library.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateLibraryRequest,
      io.github.panyam.agni.v1.webapi.Library> getUpdateLibraryMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateLibraryRequest, io.github.panyam.agni.v1.webapi.Library> getUpdateLibraryMethod;
    if ((getUpdateLibraryMethod = LibraryServiceGrpc.getUpdateLibraryMethod) == null) {
      synchronized (LibraryServiceGrpc.class) {
        if ((getUpdateLibraryMethod = LibraryServiceGrpc.getUpdateLibraryMethod) == null) {
          LibraryServiceGrpc.getUpdateLibraryMethod = getUpdateLibraryMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.UpdateLibraryRequest, io.github.panyam.agni.v1.webapi.Library>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "UpdateLibrary"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.UpdateLibraryRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Library.getDefaultInstance()))
              .setSchemaDescriptor(new LibraryServiceMethodDescriptorSupplier("UpdateLibrary"))
              .build();
        }
      }
    }
    return getUpdateLibraryMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteLibraryRequest,
      com.google.protobuf.Empty> getDeleteLibraryMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "DeleteLibrary",
      requestType = io.github.panyam.agni.v1.webapi.DeleteLibraryRequest.class,
      responseType = com.google.protobuf.Empty.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteLibraryRequest,
      com.google.protobuf.Empty> getDeleteLibraryMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteLibraryRequest, com.google.protobuf.Empty> getDeleteLibraryMethod;
    if ((getDeleteLibraryMethod = LibraryServiceGrpc.getDeleteLibraryMethod) == null) {
      synchronized (LibraryServiceGrpc.class) {
        if ((getDeleteLibraryMethod = LibraryServiceGrpc.getDeleteLibraryMethod) == null) {
          LibraryServiceGrpc.getDeleteLibraryMethod = getDeleteLibraryMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.DeleteLibraryRequest, com.google.protobuf.Empty>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "DeleteLibrary"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.DeleteLibraryRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  com.google.protobuf.Empty.getDefaultInstance()))
              .setSchemaDescriptor(new LibraryServiceMethodDescriptorSupplier("DeleteLibrary"))
              .build();
        }
      }
    }
    return getDeleteLibraryMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ImportLibraryFilesRequest,
      io.github.panyam.agni.v1.webapi.Library> getImportLibraryFilesMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ImportLibraryFiles",
      requestType = io.github.panyam.agni.v1.webapi.ImportLibraryFilesRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Library.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ImportLibraryFilesRequest,
      io.github.panyam.agni.v1.webapi.Library> getImportLibraryFilesMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ImportLibraryFilesRequest, io.github.panyam.agni.v1.webapi.Library> getImportLibraryFilesMethod;
    if ((getImportLibraryFilesMethod = LibraryServiceGrpc.getImportLibraryFilesMethod) == null) {
      synchronized (LibraryServiceGrpc.class) {
        if ((getImportLibraryFilesMethod = LibraryServiceGrpc.getImportLibraryFilesMethod) == null) {
          LibraryServiceGrpc.getImportLibraryFilesMethod = getImportLibraryFilesMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ImportLibraryFilesRequest, io.github.panyam.agni.v1.webapi.Library>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ImportLibraryFiles"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ImportLibraryFilesRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Library.getDefaultInstance()))
              .setSchemaDescriptor(new LibraryServiceMethodDescriptorSupplier("ImportLibraryFiles"))
              .build();
        }
      }
    }
    return getImportLibraryFilesMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.LinkLibraryRequest,
      io.github.panyam.agni.v1.webapi.Library> getLinkLibraryMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "LinkLibrary",
      requestType = io.github.panyam.agni.v1.webapi.LinkLibraryRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Library.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.LinkLibraryRequest,
      io.github.panyam.agni.v1.webapi.Library> getLinkLibraryMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.LinkLibraryRequest, io.github.panyam.agni.v1.webapi.Library> getLinkLibraryMethod;
    if ((getLinkLibraryMethod = LibraryServiceGrpc.getLinkLibraryMethod) == null) {
      synchronized (LibraryServiceGrpc.class) {
        if ((getLinkLibraryMethod = LibraryServiceGrpc.getLinkLibraryMethod) == null) {
          LibraryServiceGrpc.getLinkLibraryMethod = getLinkLibraryMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.LinkLibraryRequest, io.github.panyam.agni.v1.webapi.Library>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "LinkLibrary"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.LinkLibraryRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Library.getDefaultInstance()))
              .setSchemaDescriptor(new LibraryServiceMethodDescriptorSupplier("LinkLibrary"))
              .build();
        }
      }
    }
    return getLinkLibraryMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UnlinkLibraryRequest,
      io.github.panyam.agni.v1.webapi.Library> getUnlinkLibraryMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "UnlinkLibrary",
      requestType = io.github.panyam.agni.v1.webapi.UnlinkLibraryRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.Library.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UnlinkLibraryRequest,
      io.github.panyam.agni.v1.webapi.Library> getUnlinkLibraryMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UnlinkLibraryRequest, io.github.panyam.agni.v1.webapi.Library> getUnlinkLibraryMethod;
    if ((getUnlinkLibraryMethod = LibraryServiceGrpc.getUnlinkLibraryMethod) == null) {
      synchronized (LibraryServiceGrpc.class) {
        if ((getUnlinkLibraryMethod = LibraryServiceGrpc.getUnlinkLibraryMethod) == null) {
          LibraryServiceGrpc.getUnlinkLibraryMethod = getUnlinkLibraryMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.UnlinkLibraryRequest, io.github.panyam.agni.v1.webapi.Library>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "UnlinkLibrary"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.UnlinkLibraryRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.Library.getDefaultInstance()))
              .setSchemaDescriptor(new LibraryServiceMethodDescriptorSupplier("UnlinkLibrary"))
              .build();
        }
      }
    }
    return getUnlinkLibraryMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.SyncLibraryRequest,
      io.github.panyam.agni.v1.webapi.SyncLibraryResponse> getSyncLibraryMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "SyncLibrary",
      requestType = io.github.panyam.agni.v1.webapi.SyncLibraryRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.SyncLibraryResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.SyncLibraryRequest,
      io.github.panyam.agni.v1.webapi.SyncLibraryResponse> getSyncLibraryMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.SyncLibraryRequest, io.github.panyam.agni.v1.webapi.SyncLibraryResponse> getSyncLibraryMethod;
    if ((getSyncLibraryMethod = LibraryServiceGrpc.getSyncLibraryMethod) == null) {
      synchronized (LibraryServiceGrpc.class) {
        if ((getSyncLibraryMethod = LibraryServiceGrpc.getSyncLibraryMethod) == null) {
          LibraryServiceGrpc.getSyncLibraryMethod = getSyncLibraryMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.SyncLibraryRequest, io.github.panyam.agni.v1.webapi.SyncLibraryResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "SyncLibrary"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.SyncLibraryRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.SyncLibraryResponse.getDefaultInstance()))
              .setSchemaDescriptor(new LibraryServiceMethodDescriptorSupplier("SyncLibrary"))
              .build();
        }
      }
    }
    return getSyncLibraryMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsRequest,
      io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsResponse> getListLibraryAssignmentsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListLibraryAssignments",
      requestType = io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsRequest,
      io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsResponse> getListLibraryAssignmentsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsRequest, io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsResponse> getListLibraryAssignmentsMethod;
    if ((getListLibraryAssignmentsMethod = LibraryServiceGrpc.getListLibraryAssignmentsMethod) == null) {
      synchronized (LibraryServiceGrpc.class) {
        if ((getListLibraryAssignmentsMethod = LibraryServiceGrpc.getListLibraryAssignmentsMethod) == null) {
          LibraryServiceGrpc.getListLibraryAssignmentsMethod = getListLibraryAssignmentsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsRequest, io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListLibraryAssignments"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new LibraryServiceMethodDescriptorSupplier("ListLibraryAssignments"))
              .build();
        }
      }
    }
    return getListLibraryAssignmentsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetLibraryAssignmentRequest,
      io.github.panyam.agni.v1.webapi.LibraryAssignment> getGetLibraryAssignmentMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetLibraryAssignment",
      requestType = io.github.panyam.agni.v1.webapi.GetLibraryAssignmentRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.LibraryAssignment.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetLibraryAssignmentRequest,
      io.github.panyam.agni.v1.webapi.LibraryAssignment> getGetLibraryAssignmentMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetLibraryAssignmentRequest, io.github.panyam.agni.v1.webapi.LibraryAssignment> getGetLibraryAssignmentMethod;
    if ((getGetLibraryAssignmentMethod = LibraryServiceGrpc.getGetLibraryAssignmentMethod) == null) {
      synchronized (LibraryServiceGrpc.class) {
        if ((getGetLibraryAssignmentMethod = LibraryServiceGrpc.getGetLibraryAssignmentMethod) == null) {
          LibraryServiceGrpc.getGetLibraryAssignmentMethod = getGetLibraryAssignmentMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetLibraryAssignmentRequest, io.github.panyam.agni.v1.webapi.LibraryAssignment>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetLibraryAssignment"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetLibraryAssignmentRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.LibraryAssignment.getDefaultInstance()))
              .setSchemaDescriptor(new LibraryServiceMethodDescriptorSupplier("GetLibraryAssignment"))
              .build();
        }
      }
    }
    return getGetLibraryAssignmentMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListLibraryKeysRequest,
      io.github.panyam.agni.v1.webapi.ListLibraryKeysResponse> getListLibraryKeysMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListLibraryKeys",
      requestType = io.github.panyam.agni.v1.webapi.ListLibraryKeysRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListLibraryKeysResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListLibraryKeysRequest,
      io.github.panyam.agni.v1.webapi.ListLibraryKeysResponse> getListLibraryKeysMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListLibraryKeysRequest, io.github.panyam.agni.v1.webapi.ListLibraryKeysResponse> getListLibraryKeysMethod;
    if ((getListLibraryKeysMethod = LibraryServiceGrpc.getListLibraryKeysMethod) == null) {
      synchronized (LibraryServiceGrpc.class) {
        if ((getListLibraryKeysMethod = LibraryServiceGrpc.getListLibraryKeysMethod) == null) {
          LibraryServiceGrpc.getListLibraryKeysMethod = getListLibraryKeysMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListLibraryKeysRequest, io.github.panyam.agni.v1.webapi.ListLibraryKeysResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListLibraryKeys"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListLibraryKeysRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListLibraryKeysResponse.getDefaultInstance()))
              .setSchemaDescriptor(new LibraryServiceMethodDescriptorSupplier("ListLibraryKeys"))
              .build();
        }
      }
    }
    return getListLibraryKeysMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetLibraryKeyRequest,
      io.github.panyam.agni.v1.webapi.LibraryKey> getGetLibraryKeyMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetLibraryKey",
      requestType = io.github.panyam.agni.v1.webapi.GetLibraryKeyRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.LibraryKey.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetLibraryKeyRequest,
      io.github.panyam.agni.v1.webapi.LibraryKey> getGetLibraryKeyMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetLibraryKeyRequest, io.github.panyam.agni.v1.webapi.LibraryKey> getGetLibraryKeyMethod;
    if ((getGetLibraryKeyMethod = LibraryServiceGrpc.getGetLibraryKeyMethod) == null) {
      synchronized (LibraryServiceGrpc.class) {
        if ((getGetLibraryKeyMethod = LibraryServiceGrpc.getGetLibraryKeyMethod) == null) {
          LibraryServiceGrpc.getGetLibraryKeyMethod = getGetLibraryKeyMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetLibraryKeyRequest, io.github.panyam.agni.v1.webapi.LibraryKey>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetLibraryKey"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetLibraryKeyRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.LibraryKey.getDefaultInstance()))
              .setSchemaDescriptor(new LibraryServiceMethodDescriptorSupplier("GetLibraryKey"))
              .build();
        }
      }
    }
    return getGetLibraryKeyMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.RenderLibraryRequest,
      io.github.panyam.agni.v1.webapi.RenderedPack> getRenderLibraryMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "RenderLibrary",
      requestType = io.github.panyam.agni.v1.webapi.RenderLibraryRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.RenderedPack.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.RenderLibraryRequest,
      io.github.panyam.agni.v1.webapi.RenderedPack> getRenderLibraryMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.RenderLibraryRequest, io.github.panyam.agni.v1.webapi.RenderedPack> getRenderLibraryMethod;
    if ((getRenderLibraryMethod = LibraryServiceGrpc.getRenderLibraryMethod) == null) {
      synchronized (LibraryServiceGrpc.class) {
        if ((getRenderLibraryMethod = LibraryServiceGrpc.getRenderLibraryMethod) == null) {
          LibraryServiceGrpc.getRenderLibraryMethod = getRenderLibraryMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.RenderLibraryRequest, io.github.panyam.agni.v1.webapi.RenderedPack>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "RenderLibrary"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.RenderLibraryRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.RenderedPack.getDefaultInstance()))
              .setSchemaDescriptor(new LibraryServiceMethodDescriptorSupplier("RenderLibrary"))
              .build();
        }
      }
    }
    return getRenderLibraryMethod;
  }

  /**
   * Creates a new async stub that supports all call types for the service
   */
  public static LibraryServiceStub newStub(io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<LibraryServiceStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<LibraryServiceStub>() {
        @java.lang.Override
        public LibraryServiceStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new LibraryServiceStub(channel, callOptions);
        }
      };
    return LibraryServiceStub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports all types of calls on the service
   */
  public static LibraryServiceBlockingV2Stub newBlockingV2Stub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<LibraryServiceBlockingV2Stub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<LibraryServiceBlockingV2Stub>() {
        @java.lang.Override
        public LibraryServiceBlockingV2Stub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new LibraryServiceBlockingV2Stub(channel, callOptions);
        }
      };
    return LibraryServiceBlockingV2Stub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports unary and streaming output calls on the service
   */
  public static LibraryServiceBlockingStub newBlockingStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<LibraryServiceBlockingStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<LibraryServiceBlockingStub>() {
        @java.lang.Override
        public LibraryServiceBlockingStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new LibraryServiceBlockingStub(channel, callOptions);
        }
      };
    return LibraryServiceBlockingStub.newStub(factory, channel);
  }

  /**
   * Creates a new ListenableFuture-style stub that supports unary calls on the service
   */
  public static LibraryServiceFutureStub newFutureStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<LibraryServiceFutureStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<LibraryServiceFutureStub>() {
        @java.lang.Override
        public LibraryServiceFutureStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new LibraryServiceFutureStub(channel, callOptions);
        }
      };
    return LibraryServiceFutureStub.newStub(factory, channel);
  }

  /**
   * <pre>
   * This file defines LibraryService, which keeps the libraries a server holds (agni issue 2451). A
   * library says how to read a design: where its symbols are, its part libraries, how its BOM's columns
   * map, and the naming lexicon that stamps properties on its nets at ingestion. A design without its
   * libraries reads wrong, so a design names its libraries, and a new revision copies them from its
   * predecessor. What a check runs is in a rule set instead (rulesets.proto).
   * A library is a resource (CONSTRAINTS C23). A report records each library's hash, so a later read can
   * say the design reads differently since.
   * </pre>
   */
  public interface AsyncService {

    /**
     * <pre>
     * CreateLibrary keeps a new library. An id a library already holds is ALREADY_EXISTS. A server
     * started without --store answers FAILED_PRECONDITION. A library with files needs --uploads too,
     * and contents the server lacks are FAILED_PRECONDITION with a BlobsMissing detail.
     * </pre>
     */
    default void createLibrary(io.github.panyam.agni.v1.webapi.CreateLibraryRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Library> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getCreateLibraryMethod(), responseObserver);
    }

    /**
     * <pre>
     * GetLibrary returns one library by resource name.
     * </pre>
     */
    default void getLibrary(io.github.panyam.agni.v1.webapi.GetLibraryRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Library> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetLibraryMethod(), responseObserver);
    }

    /**
     * <pre>
     * ListLibraries returns the libraries this server holds, ordered by name.
     * </pre>
     */
    default void listLibraries(io.github.panyam.agni.v1.webapi.ListLibrariesRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListLibrariesResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListLibrariesMethod(), responseObserver);
    }

    /**
     * <pre>
     * UpdateLibrary changes a library's title, config or files, the fields update_mask names. A
     * library's hash moves whenever its config or its files change.
     * </pre>
     */
    default void updateLibrary(io.github.panyam.agni.v1.webapi.UpdateLibraryRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Library> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getUpdateLibraryMethod(), responseObserver);
    }

    /**
     * <pre>
     * DeleteLibrary removes a library. A design that names it then fails to read, naming the library.
     * </pre>
     */
    default void deleteLibrary(io.github.panyam.agni.v1.webapi.DeleteLibraryRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getDeleteLibraryMethod(), responseObserver);
    }

    /**
     * <pre>
     * ImportLibraryFiles keeps the library a project folder's files make, creating it or replacing it
     * whole. The server reads the folder's project.yaml, takes its symbol, library, BOM and lexicon
     * sections, and keeps the files those name. Contents the server lacks are FAILED_PRECONDITION with a
     * BlobsMissing detail, so a client sends what is named and asks again until the call succeeds. A
     * folder with no project.yaml, one that extends another, or one whose project.yaml declares intent,
     * is INVALID_ARGUMENT. Intent belongs in a design's design.yaml.
     * </pre>
     */
    default void importLibraryFiles(io.github.panyam.agni.v1.webapi.ImportLibraryFilesRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Library> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getImportLibraryFilesMethod(), responseObserver);
    }

    /**
     * <pre>
     * LinkLibrary points a library at a project folder in a mount, at a ref, and reads it as
     * ImportLibraryFiles reads an uploaded folder. A ref that names a branch, or none, is followed: a
     * push webhook, a poll or SyncLibrary moves the library to the branch's new commit. A tag or a commit
     * is pinned. The caller must be able to read the mount, and a library read through a connection then
     * opens only for a caller whose own connection can read the same source. An unknown mount or path is
     * NOT_FOUND, the uploads mount is INVALID_ARGUMENT, and a source the server can't reach is
     * UNAVAILABLE.
     * </pre>
     */
    default void linkLibrary(io.github.panyam.agni.v1.webapi.LinkLibraryRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Library> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getLinkLibraryMethod(), responseObserver);
    }

    /**
     * <pre>
     * UnlinkLibrary makes a linked library an uploaded one. Its config and files stay as they are.
     * </pre>
     */
    default void unlinkLibrary(io.github.panyam.agni.v1.webapi.UnlinkLibraryRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Library> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getUnlinkLibraryMethod(), responseObserver);
    }

    /**
     * <pre>
     * SyncLibrary brings a followed library to its source's current version. A pinned library, or one
     * whose source hasn't moved, is left as it is. An uploaded library is INVALID_ARGUMENT.
     * </pre>
     */
    default void syncLibrary(io.github.panyam.agni.v1.webapi.SyncLibraryRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.SyncLibraryResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getSyncLibraryMethod(), responseObserver);
    }

    /**
     * <pre>
     * ListLibraryAssignments lists a library's assignments in its lexicon's order (agni 2421). Each is
     * a read-only child, "libraries/{library}/assignments/{assignment}", named by the assignment's
     * name. An edit goes through a draft.
     * </pre>
     */
    default void listLibraryAssignments(io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListLibraryAssignmentsMethod(), responseObserver);
    }

    /**
     * <pre>
     * GetLibraryAssignment returns one assignment. One the library does not have is NOT_FOUND.
     * </pre>
     */
    default void getLibraryAssignment(io.github.panyam.agni.v1.webapi.GetLibraryAssignmentRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryAssignment> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetLibraryAssignmentMethod(), responseObserver);
    }

    /**
     * <pre>
     * ListLibraryKeys lists the keys a library's lexicon declares, by name (agni 2413), each
     * "libraries/{library}/keys/{key}".
     * </pre>
     */
    default void listLibraryKeys(io.github.panyam.agni.v1.webapi.ListLibraryKeysRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListLibraryKeysResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListLibraryKeysMethod(), responseObserver);
    }

    /**
     * <pre>
     * GetLibraryKey returns one key. One the library does not declare is NOT_FOUND.
     * </pre>
     */
    default void getLibraryKey(io.github.panyam.agni.v1.webapi.GetLibraryKeyRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryKey> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetLibraryKeyMethod(), responseObserver);
    }

    /**
     * <pre>
     * RenderLibrary writes a library as the YAML a project.yaml holds, the stored library by name or a
     * config given as a value. It takes over from LexiconService.RenderConvention.
     * </pre>
     */
    default void renderLibrary(io.github.panyam.agni.v1.webapi.RenderLibraryRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RenderedPack> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getRenderLibraryMethod(), responseObserver);
    }
  }

  /**
   * Base class for the server implementation of the service LibraryService.
   * <pre>
   * This file defines LibraryService, which keeps the libraries a server holds (agni issue 2451). A
   * library says how to read a design: where its symbols are, its part libraries, how its BOM's columns
   * map, and the naming lexicon that stamps properties on its nets at ingestion. A design without its
   * libraries reads wrong, so a design names its libraries, and a new revision copies them from its
   * predecessor. What a check runs is in a rule set instead (rulesets.proto).
   * A library is a resource (CONSTRAINTS C23). A report records each library's hash, so a later read can
   * say the design reads differently since.
   * </pre>
   */
  public static abstract class LibraryServiceImplBase
      implements io.grpc.BindableService, AsyncService {

    @java.lang.Override public final io.grpc.ServerServiceDefinition bindService() {
      return LibraryServiceGrpc.bindService(this);
    }
  }

  /**
   * A stub to allow clients to do asynchronous rpc calls to service LibraryService.
   * <pre>
   * This file defines LibraryService, which keeps the libraries a server holds (agni issue 2451). A
   * library says how to read a design: where its symbols are, its part libraries, how its BOM's columns
   * map, and the naming lexicon that stamps properties on its nets at ingestion. A design without its
   * libraries reads wrong, so a design names its libraries, and a new revision copies them from its
   * predecessor. What a check runs is in a rule set instead (rulesets.proto).
   * A library is a resource (CONSTRAINTS C23). A report records each library's hash, so a later read can
   * say the design reads differently since.
   * </pre>
   */
  public static final class LibraryServiceStub
      extends io.grpc.stub.AbstractAsyncStub<LibraryServiceStub> {
    private LibraryServiceStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected LibraryServiceStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new LibraryServiceStub(channel, callOptions);
    }

    /**
     * <pre>
     * CreateLibrary keeps a new library. An id a library already holds is ALREADY_EXISTS. A server
     * started without --store answers FAILED_PRECONDITION. A library with files needs --uploads too,
     * and contents the server lacks are FAILED_PRECONDITION with a BlobsMissing detail.
     * </pre>
     */
    public void createLibrary(io.github.panyam.agni.v1.webapi.CreateLibraryRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Library> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getCreateLibraryMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * GetLibrary returns one library by resource name.
     * </pre>
     */
    public void getLibrary(io.github.panyam.agni.v1.webapi.GetLibraryRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Library> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetLibraryMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ListLibraries returns the libraries this server holds, ordered by name.
     * </pre>
     */
    public void listLibraries(io.github.panyam.agni.v1.webapi.ListLibrariesRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListLibrariesResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListLibrariesMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * UpdateLibrary changes a library's title, config or files, the fields update_mask names. A
     * library's hash moves whenever its config or its files change.
     * </pre>
     */
    public void updateLibrary(io.github.panyam.agni.v1.webapi.UpdateLibraryRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Library> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getUpdateLibraryMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * DeleteLibrary removes a library. A design that names it then fails to read, naming the library.
     * </pre>
     */
    public void deleteLibrary(io.github.panyam.agni.v1.webapi.DeleteLibraryRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getDeleteLibraryMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ImportLibraryFiles keeps the library a project folder's files make, creating it or replacing it
     * whole. The server reads the folder's project.yaml, takes its symbol, library, BOM and lexicon
     * sections, and keeps the files those name. Contents the server lacks are FAILED_PRECONDITION with a
     * BlobsMissing detail, so a client sends what is named and asks again until the call succeeds. A
     * folder with no project.yaml, one that extends another, or one whose project.yaml declares intent,
     * is INVALID_ARGUMENT. Intent belongs in a design's design.yaml.
     * </pre>
     */
    public void importLibraryFiles(io.github.panyam.agni.v1.webapi.ImportLibraryFilesRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Library> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getImportLibraryFilesMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * LinkLibrary points a library at a project folder in a mount, at a ref, and reads it as
     * ImportLibraryFiles reads an uploaded folder. A ref that names a branch, or none, is followed: a
     * push webhook, a poll or SyncLibrary moves the library to the branch's new commit. A tag or a commit
     * is pinned. The caller must be able to read the mount, and a library read through a connection then
     * opens only for a caller whose own connection can read the same source. An unknown mount or path is
     * NOT_FOUND, the uploads mount is INVALID_ARGUMENT, and a source the server can't reach is
     * UNAVAILABLE.
     * </pre>
     */
    public void linkLibrary(io.github.panyam.agni.v1.webapi.LinkLibraryRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Library> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getLinkLibraryMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * UnlinkLibrary makes a linked library an uploaded one. Its config and files stay as they are.
     * </pre>
     */
    public void unlinkLibrary(io.github.panyam.agni.v1.webapi.UnlinkLibraryRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Library> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getUnlinkLibraryMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * SyncLibrary brings a followed library to its source's current version. A pinned library, or one
     * whose source hasn't moved, is left as it is. An uploaded library is INVALID_ARGUMENT.
     * </pre>
     */
    public void syncLibrary(io.github.panyam.agni.v1.webapi.SyncLibraryRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.SyncLibraryResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getSyncLibraryMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ListLibraryAssignments lists a library's assignments in its lexicon's order (agni 2421). Each is
     * a read-only child, "libraries/{library}/assignments/{assignment}", named by the assignment's
     * name. An edit goes through a draft.
     * </pre>
     */
    public void listLibraryAssignments(io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListLibraryAssignmentsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * GetLibraryAssignment returns one assignment. One the library does not have is NOT_FOUND.
     * </pre>
     */
    public void getLibraryAssignment(io.github.panyam.agni.v1.webapi.GetLibraryAssignmentRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryAssignment> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetLibraryAssignmentMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ListLibraryKeys lists the keys a library's lexicon declares, by name (agni 2413), each
     * "libraries/{library}/keys/{key}".
     * </pre>
     */
    public void listLibraryKeys(io.github.panyam.agni.v1.webapi.ListLibraryKeysRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListLibraryKeysResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListLibraryKeysMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * GetLibraryKey returns one key. One the library does not declare is NOT_FOUND.
     * </pre>
     */
    public void getLibraryKey(io.github.panyam.agni.v1.webapi.GetLibraryKeyRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryKey> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetLibraryKeyMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * RenderLibrary writes a library as the YAML a project.yaml holds, the stored library by name or a
     * config given as a value. It takes over from LexiconService.RenderConvention.
     * </pre>
     */
    public void renderLibrary(io.github.panyam.agni.v1.webapi.RenderLibraryRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RenderedPack> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getRenderLibraryMethod(), getCallOptions()), request, responseObserver);
    }
  }

  /**
   * A stub to allow clients to do synchronous rpc calls to service LibraryService.
   * <pre>
   * This file defines LibraryService, which keeps the libraries a server holds (agni issue 2451). A
   * library says how to read a design: where its symbols are, its part libraries, how its BOM's columns
   * map, and the naming lexicon that stamps properties on its nets at ingestion. A design without its
   * libraries reads wrong, so a design names its libraries, and a new revision copies them from its
   * predecessor. What a check runs is in a rule set instead (rulesets.proto).
   * A library is a resource (CONSTRAINTS C23). A report records each library's hash, so a later read can
   * say the design reads differently since.
   * </pre>
   */
  public static final class LibraryServiceBlockingV2Stub
      extends io.grpc.stub.AbstractBlockingStub<LibraryServiceBlockingV2Stub> {
    private LibraryServiceBlockingV2Stub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected LibraryServiceBlockingV2Stub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new LibraryServiceBlockingV2Stub(channel, callOptions);
    }

    /**
     * <pre>
     * CreateLibrary keeps a new library. An id a library already holds is ALREADY_EXISTS. A server
     * started without --store answers FAILED_PRECONDITION. A library with files needs --uploads too,
     * and contents the server lacks are FAILED_PRECONDITION with a BlobsMissing detail.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Library createLibrary(io.github.panyam.agni.v1.webapi.CreateLibraryRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getCreateLibraryMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetLibrary returns one library by resource name.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Library getLibrary(io.github.panyam.agni.v1.webapi.GetLibraryRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetLibraryMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListLibraries returns the libraries this server holds, ordered by name.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListLibrariesResponse listLibraries(io.github.panyam.agni.v1.webapi.ListLibrariesRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListLibrariesMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateLibrary changes a library's title, config or files, the fields update_mask names. A
     * library's hash moves whenever its config or its files change.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Library updateLibrary(io.github.panyam.agni.v1.webapi.UpdateLibraryRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getUpdateLibraryMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteLibrary removes a library. A design that names it then fails to read, naming the library.
     * </pre>
     */
    public com.google.protobuf.Empty deleteLibrary(io.github.panyam.agni.v1.webapi.DeleteLibraryRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getDeleteLibraryMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ImportLibraryFiles keeps the library a project folder's files make, creating it or replacing it
     * whole. The server reads the folder's project.yaml, takes its symbol, library, BOM and lexicon
     * sections, and keeps the files those name. Contents the server lacks are FAILED_PRECONDITION with a
     * BlobsMissing detail, so a client sends what is named and asks again until the call succeeds. A
     * folder with no project.yaml, one that extends another, or one whose project.yaml declares intent,
     * is INVALID_ARGUMENT. Intent belongs in a design's design.yaml.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Library importLibraryFiles(io.github.panyam.agni.v1.webapi.ImportLibraryFilesRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getImportLibraryFilesMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * LinkLibrary points a library at a project folder in a mount, at a ref, and reads it as
     * ImportLibraryFiles reads an uploaded folder. A ref that names a branch, or none, is followed: a
     * push webhook, a poll or SyncLibrary moves the library to the branch's new commit. A tag or a commit
     * is pinned. The caller must be able to read the mount, and a library read through a connection then
     * opens only for a caller whose own connection can read the same source. An unknown mount or path is
     * NOT_FOUND, the uploads mount is INVALID_ARGUMENT, and a source the server can't reach is
     * UNAVAILABLE.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Library linkLibrary(io.github.panyam.agni.v1.webapi.LinkLibraryRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getLinkLibraryMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UnlinkLibrary makes a linked library an uploaded one. Its config and files stay as they are.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Library unlinkLibrary(io.github.panyam.agni.v1.webapi.UnlinkLibraryRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getUnlinkLibraryMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * SyncLibrary brings a followed library to its source's current version. A pinned library, or one
     * whose source hasn't moved, is left as it is. An uploaded library is INVALID_ARGUMENT.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.SyncLibraryResponse syncLibrary(io.github.panyam.agni.v1.webapi.SyncLibraryRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getSyncLibraryMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListLibraryAssignments lists a library's assignments in its lexicon's order (agni 2421). Each is
     * a read-only child, "libraries/{library}/assignments/{assignment}", named by the assignment's
     * name. An edit goes through a draft.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsResponse listLibraryAssignments(io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListLibraryAssignmentsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetLibraryAssignment returns one assignment. One the library does not have is NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LibraryAssignment getLibraryAssignment(io.github.panyam.agni.v1.webapi.GetLibraryAssignmentRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetLibraryAssignmentMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListLibraryKeys lists the keys a library's lexicon declares, by name (agni 2413), each
     * "libraries/{library}/keys/{key}".
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListLibraryKeysResponse listLibraryKeys(io.github.panyam.agni.v1.webapi.ListLibraryKeysRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListLibraryKeysMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetLibraryKey returns one key. One the library does not declare is NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LibraryKey getLibraryKey(io.github.panyam.agni.v1.webapi.GetLibraryKeyRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetLibraryKeyMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * RenderLibrary writes a library as the YAML a project.yaml holds, the stored library by name or a
     * config given as a value. It takes over from LexiconService.RenderConvention.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RenderedPack renderLibrary(io.github.panyam.agni.v1.webapi.RenderLibraryRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getRenderLibraryMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do limited synchronous rpc calls to service LibraryService.
   * <pre>
   * This file defines LibraryService, which keeps the libraries a server holds (agni issue 2451). A
   * library says how to read a design: where its symbols are, its part libraries, how its BOM's columns
   * map, and the naming lexicon that stamps properties on its nets at ingestion. A design without its
   * libraries reads wrong, so a design names its libraries, and a new revision copies them from its
   * predecessor. What a check runs is in a rule set instead (rulesets.proto).
   * A library is a resource (CONSTRAINTS C23). A report records each library's hash, so a later read can
   * say the design reads differently since.
   * </pre>
   */
  public static final class LibraryServiceBlockingStub
      extends io.grpc.stub.AbstractBlockingStub<LibraryServiceBlockingStub> {
    private LibraryServiceBlockingStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected LibraryServiceBlockingStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new LibraryServiceBlockingStub(channel, callOptions);
    }

    /**
     * <pre>
     * CreateLibrary keeps a new library. An id a library already holds is ALREADY_EXISTS. A server
     * started without --store answers FAILED_PRECONDITION. A library with files needs --uploads too,
     * and contents the server lacks are FAILED_PRECONDITION with a BlobsMissing detail.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Library createLibrary(io.github.panyam.agni.v1.webapi.CreateLibraryRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getCreateLibraryMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetLibrary returns one library by resource name.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Library getLibrary(io.github.panyam.agni.v1.webapi.GetLibraryRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetLibraryMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListLibraries returns the libraries this server holds, ordered by name.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListLibrariesResponse listLibraries(io.github.panyam.agni.v1.webapi.ListLibrariesRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListLibrariesMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateLibrary changes a library's title, config or files, the fields update_mask names. A
     * library's hash moves whenever its config or its files change.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Library updateLibrary(io.github.panyam.agni.v1.webapi.UpdateLibraryRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getUpdateLibraryMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteLibrary removes a library. A design that names it then fails to read, naming the library.
     * </pre>
     */
    public com.google.protobuf.Empty deleteLibrary(io.github.panyam.agni.v1.webapi.DeleteLibraryRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getDeleteLibraryMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ImportLibraryFiles keeps the library a project folder's files make, creating it or replacing it
     * whole. The server reads the folder's project.yaml, takes its symbol, library, BOM and lexicon
     * sections, and keeps the files those name. Contents the server lacks are FAILED_PRECONDITION with a
     * BlobsMissing detail, so a client sends what is named and asks again until the call succeeds. A
     * folder with no project.yaml, one that extends another, or one whose project.yaml declares intent,
     * is INVALID_ARGUMENT. Intent belongs in a design's design.yaml.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Library importLibraryFiles(io.github.panyam.agni.v1.webapi.ImportLibraryFilesRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getImportLibraryFilesMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * LinkLibrary points a library at a project folder in a mount, at a ref, and reads it as
     * ImportLibraryFiles reads an uploaded folder. A ref that names a branch, or none, is followed: a
     * push webhook, a poll or SyncLibrary moves the library to the branch's new commit. A tag or a commit
     * is pinned. The caller must be able to read the mount, and a library read through a connection then
     * opens only for a caller whose own connection can read the same source. An unknown mount or path is
     * NOT_FOUND, the uploads mount is INVALID_ARGUMENT, and a source the server can't reach is
     * UNAVAILABLE.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Library linkLibrary(io.github.panyam.agni.v1.webapi.LinkLibraryRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getLinkLibraryMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UnlinkLibrary makes a linked library an uploaded one. Its config and files stay as they are.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.Library unlinkLibrary(io.github.panyam.agni.v1.webapi.UnlinkLibraryRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getUnlinkLibraryMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * SyncLibrary brings a followed library to its source's current version. A pinned library, or one
     * whose source hasn't moved, is left as it is. An uploaded library is INVALID_ARGUMENT.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.SyncLibraryResponse syncLibrary(io.github.panyam.agni.v1.webapi.SyncLibraryRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getSyncLibraryMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListLibraryAssignments lists a library's assignments in its lexicon's order (agni 2421). Each is
     * a read-only child, "libraries/{library}/assignments/{assignment}", named by the assignment's
     * name. An edit goes through a draft.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsResponse listLibraryAssignments(io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListLibraryAssignmentsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetLibraryAssignment returns one assignment. One the library does not have is NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LibraryAssignment getLibraryAssignment(io.github.panyam.agni.v1.webapi.GetLibraryAssignmentRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetLibraryAssignmentMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListLibraryKeys lists the keys a library's lexicon declares, by name (agni 2413), each
     * "libraries/{library}/keys/{key}".
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListLibraryKeysResponse listLibraryKeys(io.github.panyam.agni.v1.webapi.ListLibraryKeysRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListLibraryKeysMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetLibraryKey returns one key. One the library does not declare is NOT_FOUND.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.LibraryKey getLibraryKey(io.github.panyam.agni.v1.webapi.GetLibraryKeyRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetLibraryKeyMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * RenderLibrary writes a library as the YAML a project.yaml holds, the stored library by name or a
     * config given as a value. It takes over from LexiconService.RenderConvention.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RenderedPack renderLibrary(io.github.panyam.agni.v1.webapi.RenderLibraryRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getRenderLibraryMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do ListenableFuture-style rpc calls to service LibraryService.
   * <pre>
   * This file defines LibraryService, which keeps the libraries a server holds (agni issue 2451). A
   * library says how to read a design: where its symbols are, its part libraries, how its BOM's columns
   * map, and the naming lexicon that stamps properties on its nets at ingestion. A design without its
   * libraries reads wrong, so a design names its libraries, and a new revision copies them from its
   * predecessor. What a check runs is in a rule set instead (rulesets.proto).
   * A library is a resource (CONSTRAINTS C23). A report records each library's hash, so a later read can
   * say the design reads differently since.
   * </pre>
   */
  public static final class LibraryServiceFutureStub
      extends io.grpc.stub.AbstractFutureStub<LibraryServiceFutureStub> {
    private LibraryServiceFutureStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected LibraryServiceFutureStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new LibraryServiceFutureStub(channel, callOptions);
    }

    /**
     * <pre>
     * CreateLibrary keeps a new library. An id a library already holds is ALREADY_EXISTS. A server
     * started without --store answers FAILED_PRECONDITION. A library with files needs --uploads too,
     * and contents the server lacks are FAILED_PRECONDITION with a BlobsMissing detail.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Library> createLibrary(
        io.github.panyam.agni.v1.webapi.CreateLibraryRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getCreateLibraryMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * GetLibrary returns one library by resource name.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Library> getLibrary(
        io.github.panyam.agni.v1.webapi.GetLibraryRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetLibraryMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ListLibraries returns the libraries this server holds, ordered by name.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListLibrariesResponse> listLibraries(
        io.github.panyam.agni.v1.webapi.ListLibrariesRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListLibrariesMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * UpdateLibrary changes a library's title, config or files, the fields update_mask names. A
     * library's hash moves whenever its config or its files change.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Library> updateLibrary(
        io.github.panyam.agni.v1.webapi.UpdateLibraryRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getUpdateLibraryMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * DeleteLibrary removes a library. A design that names it then fails to read, naming the library.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<com.google.protobuf.Empty> deleteLibrary(
        io.github.panyam.agni.v1.webapi.DeleteLibraryRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getDeleteLibraryMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ImportLibraryFiles keeps the library a project folder's files make, creating it or replacing it
     * whole. The server reads the folder's project.yaml, takes its symbol, library, BOM and lexicon
     * sections, and keeps the files those name. Contents the server lacks are FAILED_PRECONDITION with a
     * BlobsMissing detail, so a client sends what is named and asks again until the call succeeds. A
     * folder with no project.yaml, one that extends another, or one whose project.yaml declares intent,
     * is INVALID_ARGUMENT. Intent belongs in a design's design.yaml.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Library> importLibraryFiles(
        io.github.panyam.agni.v1.webapi.ImportLibraryFilesRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getImportLibraryFilesMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * LinkLibrary points a library at a project folder in a mount, at a ref, and reads it as
     * ImportLibraryFiles reads an uploaded folder. A ref that names a branch, or none, is followed: a
     * push webhook, a poll or SyncLibrary moves the library to the branch's new commit. A tag or a commit
     * is pinned. The caller must be able to read the mount, and a library read through a connection then
     * opens only for a caller whose own connection can read the same source. An unknown mount or path is
     * NOT_FOUND, the uploads mount is INVALID_ARGUMENT, and a source the server can't reach is
     * UNAVAILABLE.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Library> linkLibrary(
        io.github.panyam.agni.v1.webapi.LinkLibraryRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getLinkLibraryMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * UnlinkLibrary makes a linked library an uploaded one. Its config and files stay as they are.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.Library> unlinkLibrary(
        io.github.panyam.agni.v1.webapi.UnlinkLibraryRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getUnlinkLibraryMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * SyncLibrary brings a followed library to its source's current version. A pinned library, or one
     * whose source hasn't moved, is left as it is. An uploaded library is INVALID_ARGUMENT.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.SyncLibraryResponse> syncLibrary(
        io.github.panyam.agni.v1.webapi.SyncLibraryRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getSyncLibraryMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ListLibraryAssignments lists a library's assignments in its lexicon's order (agni 2421). Each is
     * a read-only child, "libraries/{library}/assignments/{assignment}", named by the assignment's
     * name. An edit goes through a draft.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsResponse> listLibraryAssignments(
        io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListLibraryAssignmentsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * GetLibraryAssignment returns one assignment. One the library does not have is NOT_FOUND.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.LibraryAssignment> getLibraryAssignment(
        io.github.panyam.agni.v1.webapi.GetLibraryAssignmentRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetLibraryAssignmentMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ListLibraryKeys lists the keys a library's lexicon declares, by name (agni 2413), each
     * "libraries/{library}/keys/{key}".
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListLibraryKeysResponse> listLibraryKeys(
        io.github.panyam.agni.v1.webapi.ListLibraryKeysRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListLibraryKeysMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * GetLibraryKey returns one key. One the library does not declare is NOT_FOUND.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.LibraryKey> getLibraryKey(
        io.github.panyam.agni.v1.webapi.GetLibraryKeyRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetLibraryKeyMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * RenderLibrary writes a library as the YAML a project.yaml holds, the stored library by name or a
     * config given as a value. It takes over from LexiconService.RenderConvention.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.RenderedPack> renderLibrary(
        io.github.panyam.agni.v1.webapi.RenderLibraryRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getRenderLibraryMethod(), getCallOptions()), request);
    }
  }

  private static final int METHODID_CREATE_LIBRARY = 0;
  private static final int METHODID_GET_LIBRARY = 1;
  private static final int METHODID_LIST_LIBRARIES = 2;
  private static final int METHODID_UPDATE_LIBRARY = 3;
  private static final int METHODID_DELETE_LIBRARY = 4;
  private static final int METHODID_IMPORT_LIBRARY_FILES = 5;
  private static final int METHODID_LINK_LIBRARY = 6;
  private static final int METHODID_UNLINK_LIBRARY = 7;
  private static final int METHODID_SYNC_LIBRARY = 8;
  private static final int METHODID_LIST_LIBRARY_ASSIGNMENTS = 9;
  private static final int METHODID_GET_LIBRARY_ASSIGNMENT = 10;
  private static final int METHODID_LIST_LIBRARY_KEYS = 11;
  private static final int METHODID_GET_LIBRARY_KEY = 12;
  private static final int METHODID_RENDER_LIBRARY = 13;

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
        case METHODID_CREATE_LIBRARY:
          serviceImpl.createLibrary((io.github.panyam.agni.v1.webapi.CreateLibraryRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Library>) responseObserver);
          break;
        case METHODID_GET_LIBRARY:
          serviceImpl.getLibrary((io.github.panyam.agni.v1.webapi.GetLibraryRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Library>) responseObserver);
          break;
        case METHODID_LIST_LIBRARIES:
          serviceImpl.listLibraries((io.github.panyam.agni.v1.webapi.ListLibrariesRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListLibrariesResponse>) responseObserver);
          break;
        case METHODID_UPDATE_LIBRARY:
          serviceImpl.updateLibrary((io.github.panyam.agni.v1.webapi.UpdateLibraryRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Library>) responseObserver);
          break;
        case METHODID_DELETE_LIBRARY:
          serviceImpl.deleteLibrary((io.github.panyam.agni.v1.webapi.DeleteLibraryRequest) request,
              (io.grpc.stub.StreamObserver<com.google.protobuf.Empty>) responseObserver);
          break;
        case METHODID_IMPORT_LIBRARY_FILES:
          serviceImpl.importLibraryFiles((io.github.panyam.agni.v1.webapi.ImportLibraryFilesRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Library>) responseObserver);
          break;
        case METHODID_LINK_LIBRARY:
          serviceImpl.linkLibrary((io.github.panyam.agni.v1.webapi.LinkLibraryRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Library>) responseObserver);
          break;
        case METHODID_UNLINK_LIBRARY:
          serviceImpl.unlinkLibrary((io.github.panyam.agni.v1.webapi.UnlinkLibraryRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.Library>) responseObserver);
          break;
        case METHODID_SYNC_LIBRARY:
          serviceImpl.syncLibrary((io.github.panyam.agni.v1.webapi.SyncLibraryRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.SyncLibraryResponse>) responseObserver);
          break;
        case METHODID_LIST_LIBRARY_ASSIGNMENTS:
          serviceImpl.listLibraryAssignments((io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsResponse>) responseObserver);
          break;
        case METHODID_GET_LIBRARY_ASSIGNMENT:
          serviceImpl.getLibraryAssignment((io.github.panyam.agni.v1.webapi.GetLibraryAssignmentRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryAssignment>) responseObserver);
          break;
        case METHODID_LIST_LIBRARY_KEYS:
          serviceImpl.listLibraryKeys((io.github.panyam.agni.v1.webapi.ListLibraryKeysRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListLibraryKeysResponse>) responseObserver);
          break;
        case METHODID_GET_LIBRARY_KEY:
          serviceImpl.getLibraryKey((io.github.panyam.agni.v1.webapi.GetLibraryKeyRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.LibraryKey>) responseObserver);
          break;
        case METHODID_RENDER_LIBRARY:
          serviceImpl.renderLibrary((io.github.panyam.agni.v1.webapi.RenderLibraryRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RenderedPack>) responseObserver);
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
          getCreateLibraryMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.CreateLibraryRequest,
              io.github.panyam.agni.v1.webapi.Library>(
                service, METHODID_CREATE_LIBRARY)))
        .addMethod(
          getGetLibraryMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetLibraryRequest,
              io.github.panyam.agni.v1.webapi.Library>(
                service, METHODID_GET_LIBRARY)))
        .addMethod(
          getListLibrariesMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListLibrariesRequest,
              io.github.panyam.agni.v1.webapi.ListLibrariesResponse>(
                service, METHODID_LIST_LIBRARIES)))
        .addMethod(
          getUpdateLibraryMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.UpdateLibraryRequest,
              io.github.panyam.agni.v1.webapi.Library>(
                service, METHODID_UPDATE_LIBRARY)))
        .addMethod(
          getDeleteLibraryMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.DeleteLibraryRequest,
              com.google.protobuf.Empty>(
                service, METHODID_DELETE_LIBRARY)))
        .addMethod(
          getImportLibraryFilesMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ImportLibraryFilesRequest,
              io.github.panyam.agni.v1.webapi.Library>(
                service, METHODID_IMPORT_LIBRARY_FILES)))
        .addMethod(
          getLinkLibraryMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.LinkLibraryRequest,
              io.github.panyam.agni.v1.webapi.Library>(
                service, METHODID_LINK_LIBRARY)))
        .addMethod(
          getUnlinkLibraryMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.UnlinkLibraryRequest,
              io.github.panyam.agni.v1.webapi.Library>(
                service, METHODID_UNLINK_LIBRARY)))
        .addMethod(
          getSyncLibraryMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.SyncLibraryRequest,
              io.github.panyam.agni.v1.webapi.SyncLibraryResponse>(
                service, METHODID_SYNC_LIBRARY)))
        .addMethod(
          getListLibraryAssignmentsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsRequest,
              io.github.panyam.agni.v1.webapi.ListLibraryAssignmentsResponse>(
                service, METHODID_LIST_LIBRARY_ASSIGNMENTS)))
        .addMethod(
          getGetLibraryAssignmentMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetLibraryAssignmentRequest,
              io.github.panyam.agni.v1.webapi.LibraryAssignment>(
                service, METHODID_GET_LIBRARY_ASSIGNMENT)))
        .addMethod(
          getListLibraryKeysMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListLibraryKeysRequest,
              io.github.panyam.agni.v1.webapi.ListLibraryKeysResponse>(
                service, METHODID_LIST_LIBRARY_KEYS)))
        .addMethod(
          getGetLibraryKeyMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetLibraryKeyRequest,
              io.github.panyam.agni.v1.webapi.LibraryKey>(
                service, METHODID_GET_LIBRARY_KEY)))
        .addMethod(
          getRenderLibraryMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.RenderLibraryRequest,
              io.github.panyam.agni.v1.webapi.RenderedPack>(
                service, METHODID_RENDER_LIBRARY)))
        .build();
  }

  private static abstract class LibraryServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoFileDescriptorSupplier, io.grpc.protobuf.ProtoServiceDescriptorSupplier {
    LibraryServiceBaseDescriptorSupplier() {}

    @java.lang.Override
    public com.google.protobuf.Descriptors.FileDescriptor getFileDescriptor() {
      return io.github.panyam.agni.v1.webapi.LibrariesProto.getDescriptor();
    }

    @java.lang.Override
    public com.google.protobuf.Descriptors.ServiceDescriptor getServiceDescriptor() {
      return getFileDescriptor().findServiceByName("LibraryService");
    }
  }

  private static final class LibraryServiceFileDescriptorSupplier
      extends LibraryServiceBaseDescriptorSupplier {
    LibraryServiceFileDescriptorSupplier() {}
  }

  private static final class LibraryServiceMethodDescriptorSupplier
      extends LibraryServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoMethodDescriptorSupplier {
    private final java.lang.String methodName;

    LibraryServiceMethodDescriptorSupplier(java.lang.String methodName) {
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
      synchronized (LibraryServiceGrpc.class) {
        result = serviceDescriptor;
        if (result == null) {
          serviceDescriptor = result = io.grpc.ServiceDescriptor.newBuilder(SERVICE_NAME)
              .setSchemaDescriptor(new LibraryServiceFileDescriptorSupplier())
              .addMethod(getCreateLibraryMethod())
              .addMethod(getGetLibraryMethod())
              .addMethod(getListLibrariesMethod())
              .addMethod(getUpdateLibraryMethod())
              .addMethod(getDeleteLibraryMethod())
              .addMethod(getImportLibraryFilesMethod())
              .addMethod(getLinkLibraryMethod())
              .addMethod(getUnlinkLibraryMethod())
              .addMethod(getSyncLibraryMethod())
              .addMethod(getListLibraryAssignmentsMethod())
              .addMethod(getGetLibraryAssignmentMethod())
              .addMethod(getListLibraryKeysMethod())
              .addMethod(getGetLibraryKeyMethod())
              .addMethod(getRenderLibraryMethod())
              .build();
        }
      }
    }
    return result;
  }
}
