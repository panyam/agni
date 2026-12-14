package io.github.panyam.agni.v1.webapi;

import static io.grpc.MethodDescriptor.generateFullMethodName;

/**
 * <pre>
 * This file defines RuleSetService, which keeps the rule sets a server holds (agni issue 2451). A rule
 * set says what to check a design for: rules, query sets, interface profiles, datasheet parameters,
 * review checklists and naming rules. A design needs none of it to read, so a design names no rule
 * set. A project names default rule sets, and a check, a snapshot or a report names more. How to read
 * the design is in a library instead (libraries.proto).
 * A rule set is a resource (CONSTRAINTS C23). A report records each rule set's hash, so a later read
 * can say the rules changed since.
 * </pre>
 */
@io.grpc.stub.annotations.GrpcGenerated
public final class RuleSetServiceGrpc {

  private RuleSetServiceGrpc() {}

  public static final java.lang.String SERVICE_NAME = "agni.v1.webapi.RuleSetService";

  // Static method descriptors that strictly reflect the proto.
  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateRuleSetRequest,
      io.github.panyam.agni.v1.webapi.RuleSet> getCreateRuleSetMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "CreateRuleSet",
      requestType = io.github.panyam.agni.v1.webapi.CreateRuleSetRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.RuleSet.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateRuleSetRequest,
      io.github.panyam.agni.v1.webapi.RuleSet> getCreateRuleSetMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.CreateRuleSetRequest, io.github.panyam.agni.v1.webapi.RuleSet> getCreateRuleSetMethod;
    if ((getCreateRuleSetMethod = RuleSetServiceGrpc.getCreateRuleSetMethod) == null) {
      synchronized (RuleSetServiceGrpc.class) {
        if ((getCreateRuleSetMethod = RuleSetServiceGrpc.getCreateRuleSetMethod) == null) {
          RuleSetServiceGrpc.getCreateRuleSetMethod = getCreateRuleSetMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.CreateRuleSetRequest, io.github.panyam.agni.v1.webapi.RuleSet>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "CreateRuleSet"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.CreateRuleSetRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.RuleSet.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetServiceMethodDescriptorSupplier("CreateRuleSet"))
              .build();
        }
      }
    }
    return getCreateRuleSetMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetRuleSetRequest,
      io.github.panyam.agni.v1.webapi.RuleSet> getGetRuleSetMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetRuleSet",
      requestType = io.github.panyam.agni.v1.webapi.GetRuleSetRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.RuleSet.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetRuleSetRequest,
      io.github.panyam.agni.v1.webapi.RuleSet> getGetRuleSetMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetRuleSetRequest, io.github.panyam.agni.v1.webapi.RuleSet> getGetRuleSetMethod;
    if ((getGetRuleSetMethod = RuleSetServiceGrpc.getGetRuleSetMethod) == null) {
      synchronized (RuleSetServiceGrpc.class) {
        if ((getGetRuleSetMethod = RuleSetServiceGrpc.getGetRuleSetMethod) == null) {
          RuleSetServiceGrpc.getGetRuleSetMethod = getGetRuleSetMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetRuleSetRequest, io.github.panyam.agni.v1.webapi.RuleSet>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetRuleSet"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetRuleSetRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.RuleSet.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetServiceMethodDescriptorSupplier("GetRuleSet"))
              .build();
        }
      }
    }
    return getGetRuleSetMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListRuleSetsRequest,
      io.github.panyam.agni.v1.webapi.ListRuleSetsResponse> getListRuleSetsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListRuleSets",
      requestType = io.github.panyam.agni.v1.webapi.ListRuleSetsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListRuleSetsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListRuleSetsRequest,
      io.github.panyam.agni.v1.webapi.ListRuleSetsResponse> getListRuleSetsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListRuleSetsRequest, io.github.panyam.agni.v1.webapi.ListRuleSetsResponse> getListRuleSetsMethod;
    if ((getListRuleSetsMethod = RuleSetServiceGrpc.getListRuleSetsMethod) == null) {
      synchronized (RuleSetServiceGrpc.class) {
        if ((getListRuleSetsMethod = RuleSetServiceGrpc.getListRuleSetsMethod) == null) {
          RuleSetServiceGrpc.getListRuleSetsMethod = getListRuleSetsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListRuleSetsRequest, io.github.panyam.agni.v1.webapi.ListRuleSetsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListRuleSets"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListRuleSetsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListRuleSetsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetServiceMethodDescriptorSupplier("ListRuleSets"))
              .build();
        }
      }
    }
    return getListRuleSetsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateRuleSetRequest,
      io.github.panyam.agni.v1.webapi.RuleSet> getUpdateRuleSetMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "UpdateRuleSet",
      requestType = io.github.panyam.agni.v1.webapi.UpdateRuleSetRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.RuleSet.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateRuleSetRequest,
      io.github.panyam.agni.v1.webapi.RuleSet> getUpdateRuleSetMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UpdateRuleSetRequest, io.github.panyam.agni.v1.webapi.RuleSet> getUpdateRuleSetMethod;
    if ((getUpdateRuleSetMethod = RuleSetServiceGrpc.getUpdateRuleSetMethod) == null) {
      synchronized (RuleSetServiceGrpc.class) {
        if ((getUpdateRuleSetMethod = RuleSetServiceGrpc.getUpdateRuleSetMethod) == null) {
          RuleSetServiceGrpc.getUpdateRuleSetMethod = getUpdateRuleSetMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.UpdateRuleSetRequest, io.github.panyam.agni.v1.webapi.RuleSet>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "UpdateRuleSet"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.UpdateRuleSetRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.RuleSet.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetServiceMethodDescriptorSupplier("UpdateRuleSet"))
              .build();
        }
      }
    }
    return getUpdateRuleSetMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteRuleSetRequest,
      com.google.protobuf.Empty> getDeleteRuleSetMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "DeleteRuleSet",
      requestType = io.github.panyam.agni.v1.webapi.DeleteRuleSetRequest.class,
      responseType = com.google.protobuf.Empty.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteRuleSetRequest,
      com.google.protobuf.Empty> getDeleteRuleSetMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.DeleteRuleSetRequest, com.google.protobuf.Empty> getDeleteRuleSetMethod;
    if ((getDeleteRuleSetMethod = RuleSetServiceGrpc.getDeleteRuleSetMethod) == null) {
      synchronized (RuleSetServiceGrpc.class) {
        if ((getDeleteRuleSetMethod = RuleSetServiceGrpc.getDeleteRuleSetMethod) == null) {
          RuleSetServiceGrpc.getDeleteRuleSetMethod = getDeleteRuleSetMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.DeleteRuleSetRequest, com.google.protobuf.Empty>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "DeleteRuleSet"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.DeleteRuleSetRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  com.google.protobuf.Empty.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetServiceMethodDescriptorSupplier("DeleteRuleSet"))
              .build();
        }
      }
    }
    return getDeleteRuleSetMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ImportRuleSetFilesRequest,
      io.github.panyam.agni.v1.webapi.RuleSet> getImportRuleSetFilesMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ImportRuleSetFiles",
      requestType = io.github.panyam.agni.v1.webapi.ImportRuleSetFilesRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.RuleSet.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ImportRuleSetFilesRequest,
      io.github.panyam.agni.v1.webapi.RuleSet> getImportRuleSetFilesMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ImportRuleSetFilesRequest, io.github.panyam.agni.v1.webapi.RuleSet> getImportRuleSetFilesMethod;
    if ((getImportRuleSetFilesMethod = RuleSetServiceGrpc.getImportRuleSetFilesMethod) == null) {
      synchronized (RuleSetServiceGrpc.class) {
        if ((getImportRuleSetFilesMethod = RuleSetServiceGrpc.getImportRuleSetFilesMethod) == null) {
          RuleSetServiceGrpc.getImportRuleSetFilesMethod = getImportRuleSetFilesMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ImportRuleSetFilesRequest, io.github.panyam.agni.v1.webapi.RuleSet>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ImportRuleSetFiles"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ImportRuleSetFilesRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.RuleSet.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetServiceMethodDescriptorSupplier("ImportRuleSetFiles"))
              .build();
        }
      }
    }
    return getImportRuleSetFilesMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.LinkRuleSetRequest,
      io.github.panyam.agni.v1.webapi.RuleSet> getLinkRuleSetMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "LinkRuleSet",
      requestType = io.github.panyam.agni.v1.webapi.LinkRuleSetRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.RuleSet.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.LinkRuleSetRequest,
      io.github.panyam.agni.v1.webapi.RuleSet> getLinkRuleSetMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.LinkRuleSetRequest, io.github.panyam.agni.v1.webapi.RuleSet> getLinkRuleSetMethod;
    if ((getLinkRuleSetMethod = RuleSetServiceGrpc.getLinkRuleSetMethod) == null) {
      synchronized (RuleSetServiceGrpc.class) {
        if ((getLinkRuleSetMethod = RuleSetServiceGrpc.getLinkRuleSetMethod) == null) {
          RuleSetServiceGrpc.getLinkRuleSetMethod = getLinkRuleSetMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.LinkRuleSetRequest, io.github.panyam.agni.v1.webapi.RuleSet>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "LinkRuleSet"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.LinkRuleSetRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.RuleSet.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetServiceMethodDescriptorSupplier("LinkRuleSet"))
              .build();
        }
      }
    }
    return getLinkRuleSetMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UnlinkRuleSetRequest,
      io.github.panyam.agni.v1.webapi.RuleSet> getUnlinkRuleSetMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "UnlinkRuleSet",
      requestType = io.github.panyam.agni.v1.webapi.UnlinkRuleSetRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.RuleSet.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UnlinkRuleSetRequest,
      io.github.panyam.agni.v1.webapi.RuleSet> getUnlinkRuleSetMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.UnlinkRuleSetRequest, io.github.panyam.agni.v1.webapi.RuleSet> getUnlinkRuleSetMethod;
    if ((getUnlinkRuleSetMethod = RuleSetServiceGrpc.getUnlinkRuleSetMethod) == null) {
      synchronized (RuleSetServiceGrpc.class) {
        if ((getUnlinkRuleSetMethod = RuleSetServiceGrpc.getUnlinkRuleSetMethod) == null) {
          RuleSetServiceGrpc.getUnlinkRuleSetMethod = getUnlinkRuleSetMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.UnlinkRuleSetRequest, io.github.panyam.agni.v1.webapi.RuleSet>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "UnlinkRuleSet"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.UnlinkRuleSetRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.RuleSet.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetServiceMethodDescriptorSupplier("UnlinkRuleSet"))
              .build();
        }
      }
    }
    return getUnlinkRuleSetMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.SyncRuleSetRequest,
      io.github.panyam.agni.v1.webapi.SyncRuleSetResponse> getSyncRuleSetMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "SyncRuleSet",
      requestType = io.github.panyam.agni.v1.webapi.SyncRuleSetRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.SyncRuleSetResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.SyncRuleSetRequest,
      io.github.panyam.agni.v1.webapi.SyncRuleSetResponse> getSyncRuleSetMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.SyncRuleSetRequest, io.github.panyam.agni.v1.webapi.SyncRuleSetResponse> getSyncRuleSetMethod;
    if ((getSyncRuleSetMethod = RuleSetServiceGrpc.getSyncRuleSetMethod) == null) {
      synchronized (RuleSetServiceGrpc.class) {
        if ((getSyncRuleSetMethod = RuleSetServiceGrpc.getSyncRuleSetMethod) == null) {
          RuleSetServiceGrpc.getSyncRuleSetMethod = getSyncRuleSetMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.SyncRuleSetRequest, io.github.panyam.agni.v1.webapi.SyncRuleSetResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "SyncRuleSet"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.SyncRuleSetRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.SyncRuleSetResponse.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetServiceMethodDescriptorSupplier("SyncRuleSet"))
              .build();
        }
      }
    }
    return getSyncRuleSetMethod;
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
    if ((getListRuleSetEdgeClassesMethod = RuleSetServiceGrpc.getListRuleSetEdgeClassesMethod) == null) {
      synchronized (RuleSetServiceGrpc.class) {
        if ((getListRuleSetEdgeClassesMethod = RuleSetServiceGrpc.getListRuleSetEdgeClassesMethod) == null) {
          RuleSetServiceGrpc.getListRuleSetEdgeClassesMethod = getListRuleSetEdgeClassesMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest, io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListRuleSetEdgeClasses"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetServiceMethodDescriptorSupplier("ListRuleSetEdgeClasses"))
              .build();
        }
      }
    }
    return getListRuleSetEdgeClassesMethod;
  }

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
    if ((getGetRuleSetEdgeClassMethod = RuleSetServiceGrpc.getGetRuleSetEdgeClassMethod) == null) {
      synchronized (RuleSetServiceGrpc.class) {
        if ((getGetRuleSetEdgeClassMethod = RuleSetServiceGrpc.getGetRuleSetEdgeClassMethod) == null) {
          RuleSetServiceGrpc.getGetRuleSetEdgeClassMethod = getGetRuleSetEdgeClassMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest, io.github.panyam.agni.v1.webapi.RuleSetEdgeClass>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetRuleSetEdgeClass"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.RuleSetEdgeClass.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetServiceMethodDescriptorSupplier("GetRuleSetEdgeClass"))
              .build();
        }
      }
    }
    return getGetRuleSetEdgeClassMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest,
      io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse> getListRuleSetGroupKindsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListRuleSetGroupKinds",
      requestType = io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest,
      io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse> getListRuleSetGroupKindsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest, io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse> getListRuleSetGroupKindsMethod;
    if ((getListRuleSetGroupKindsMethod = RuleSetServiceGrpc.getListRuleSetGroupKindsMethod) == null) {
      synchronized (RuleSetServiceGrpc.class) {
        if ((getListRuleSetGroupKindsMethod = RuleSetServiceGrpc.getListRuleSetGroupKindsMethod) == null) {
          RuleSetServiceGrpc.getListRuleSetGroupKindsMethod = getListRuleSetGroupKindsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest, io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListRuleSetGroupKinds"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetServiceMethodDescriptorSupplier("ListRuleSetGroupKinds"))
              .build();
        }
      }
    }
    return getListRuleSetGroupKindsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest,
      io.github.panyam.agni.v1.webapi.RuleSetGroupKind> getGetRuleSetGroupKindMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetRuleSetGroupKind",
      requestType = io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.RuleSetGroupKind.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest,
      io.github.panyam.agni.v1.webapi.RuleSetGroupKind> getGetRuleSetGroupKindMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest, io.github.panyam.agni.v1.webapi.RuleSetGroupKind> getGetRuleSetGroupKindMethod;
    if ((getGetRuleSetGroupKindMethod = RuleSetServiceGrpc.getGetRuleSetGroupKindMethod) == null) {
      synchronized (RuleSetServiceGrpc.class) {
        if ((getGetRuleSetGroupKindMethod = RuleSetServiceGrpc.getGetRuleSetGroupKindMethod) == null) {
          RuleSetServiceGrpc.getGetRuleSetGroupKindMethod = getGetRuleSetGroupKindMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest, io.github.panyam.agni.v1.webapi.RuleSetGroupKind>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetRuleSetGroupKind"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.RuleSetGroupKind.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetServiceMethodDescriptorSupplier("GetRuleSetGroupKind"))
              .build();
        }
      }
    }
    return getGetRuleSetGroupKindMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest,
      io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse> getListRuleSetAssertsMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "ListRuleSetAsserts",
      requestType = io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest,
      io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse> getListRuleSetAssertsMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest, io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse> getListRuleSetAssertsMethod;
    if ((getListRuleSetAssertsMethod = RuleSetServiceGrpc.getListRuleSetAssertsMethod) == null) {
      synchronized (RuleSetServiceGrpc.class) {
        if ((getListRuleSetAssertsMethod = RuleSetServiceGrpc.getListRuleSetAssertsMethod) == null) {
          RuleSetServiceGrpc.getListRuleSetAssertsMethod = getListRuleSetAssertsMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest, io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "ListRuleSetAsserts"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetServiceMethodDescriptorSupplier("ListRuleSetAsserts"))
              .build();
        }
      }
    }
    return getListRuleSetAssertsMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest,
      io.github.panyam.agni.v1.webapi.RuleSetAssert> getGetRuleSetAssertMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "GetRuleSetAssert",
      requestType = io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.RuleSetAssert.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest,
      io.github.panyam.agni.v1.webapi.RuleSetAssert> getGetRuleSetAssertMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest, io.github.panyam.agni.v1.webapi.RuleSetAssert> getGetRuleSetAssertMethod;
    if ((getGetRuleSetAssertMethod = RuleSetServiceGrpc.getGetRuleSetAssertMethod) == null) {
      synchronized (RuleSetServiceGrpc.class) {
        if ((getGetRuleSetAssertMethod = RuleSetServiceGrpc.getGetRuleSetAssertMethod) == null) {
          RuleSetServiceGrpc.getGetRuleSetAssertMethod = getGetRuleSetAssertMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest, io.github.panyam.agni.v1.webapi.RuleSetAssert>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "GetRuleSetAssert"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.RuleSetAssert.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetServiceMethodDescriptorSupplier("GetRuleSetAssert"))
              .build();
        }
      }
    }
    return getGetRuleSetAssertMethod;
  }

  private static volatile io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.RenderRuleSetRequest,
      io.github.panyam.agni.v1.webapi.RenderedPack> getRenderRuleSetMethod;

  @io.grpc.stub.annotations.RpcMethod(
      fullMethodName = SERVICE_NAME + '/' + "RenderRuleSet",
      requestType = io.github.panyam.agni.v1.webapi.RenderRuleSetRequest.class,
      responseType = io.github.panyam.agni.v1.webapi.RenderedPack.class,
      methodType = io.grpc.MethodDescriptor.MethodType.UNARY)
  public static io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.RenderRuleSetRequest,
      io.github.panyam.agni.v1.webapi.RenderedPack> getRenderRuleSetMethod() {
    io.grpc.MethodDescriptor<io.github.panyam.agni.v1.webapi.RenderRuleSetRequest, io.github.panyam.agni.v1.webapi.RenderedPack> getRenderRuleSetMethod;
    if ((getRenderRuleSetMethod = RuleSetServiceGrpc.getRenderRuleSetMethod) == null) {
      synchronized (RuleSetServiceGrpc.class) {
        if ((getRenderRuleSetMethod = RuleSetServiceGrpc.getRenderRuleSetMethod) == null) {
          RuleSetServiceGrpc.getRenderRuleSetMethod = getRenderRuleSetMethod =
              io.grpc.MethodDescriptor.<io.github.panyam.agni.v1.webapi.RenderRuleSetRequest, io.github.panyam.agni.v1.webapi.RenderedPack>newBuilder()
              .setType(io.grpc.MethodDescriptor.MethodType.UNARY)
              .setFullMethodName(generateFullMethodName(SERVICE_NAME, "RenderRuleSet"))
              .setSampledToLocalTracing(true)
              .setRequestMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.RenderRuleSetRequest.getDefaultInstance()))
              .setResponseMarshaller(io.grpc.protobuf.ProtoUtils.marshaller(
                  io.github.panyam.agni.v1.webapi.RenderedPack.getDefaultInstance()))
              .setSchemaDescriptor(new RuleSetServiceMethodDescriptorSupplier("RenderRuleSet"))
              .build();
        }
      }
    }
    return getRenderRuleSetMethod;
  }

  /**
   * Creates a new async stub that supports all call types for the service
   */
  public static RuleSetServiceStub newStub(io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<RuleSetServiceStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<RuleSetServiceStub>() {
        @java.lang.Override
        public RuleSetServiceStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new RuleSetServiceStub(channel, callOptions);
        }
      };
    return RuleSetServiceStub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports all types of calls on the service
   */
  public static RuleSetServiceBlockingV2Stub newBlockingV2Stub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<RuleSetServiceBlockingV2Stub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<RuleSetServiceBlockingV2Stub>() {
        @java.lang.Override
        public RuleSetServiceBlockingV2Stub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new RuleSetServiceBlockingV2Stub(channel, callOptions);
        }
      };
    return RuleSetServiceBlockingV2Stub.newStub(factory, channel);
  }

  /**
   * Creates a new blocking-style stub that supports unary and streaming output calls on the service
   */
  public static RuleSetServiceBlockingStub newBlockingStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<RuleSetServiceBlockingStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<RuleSetServiceBlockingStub>() {
        @java.lang.Override
        public RuleSetServiceBlockingStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new RuleSetServiceBlockingStub(channel, callOptions);
        }
      };
    return RuleSetServiceBlockingStub.newStub(factory, channel);
  }

  /**
   * Creates a new ListenableFuture-style stub that supports unary calls on the service
   */
  public static RuleSetServiceFutureStub newFutureStub(
      io.grpc.Channel channel) {
    io.grpc.stub.AbstractStub.StubFactory<RuleSetServiceFutureStub> factory =
      new io.grpc.stub.AbstractStub.StubFactory<RuleSetServiceFutureStub>() {
        @java.lang.Override
        public RuleSetServiceFutureStub newStub(io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
          return new RuleSetServiceFutureStub(channel, callOptions);
        }
      };
    return RuleSetServiceFutureStub.newStub(factory, channel);
  }

  /**
   * <pre>
   * This file defines RuleSetService, which keeps the rule sets a server holds (agni issue 2451). A rule
   * set says what to check a design for: rules, query sets, interface profiles, datasheet parameters,
   * review checklists and naming rules. A design needs none of it to read, so a design names no rule
   * set. A project names default rule sets, and a check, a snapshot or a report names more. How to read
   * the design is in a library instead (libraries.proto).
   * A rule set is a resource (CONSTRAINTS C23). A report records each rule set's hash, so a later read
   * can say the rules changed since.
   * </pre>
   */
  public interface AsyncService {

    /**
     * <pre>
     * CreateRuleSet keeps a new rule set. An id a rule set already holds is ALREADY_EXISTS. A server
     * started without --store answers FAILED_PRECONDITION. A rule set with files needs --uploads too,
     * and contents the server lacks are FAILED_PRECONDITION with a BlobsMissing detail.
     * </pre>
     */
    default void createRuleSet(io.github.panyam.agni.v1.webapi.CreateRuleSetRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSet> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getCreateRuleSetMethod(), responseObserver);
    }

    /**
     * <pre>
     * GetRuleSet returns one rule set by resource name.
     * </pre>
     */
    default void getRuleSet(io.github.panyam.agni.v1.webapi.GetRuleSetRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSet> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetRuleSetMethod(), responseObserver);
    }

    /**
     * <pre>
     * ListRuleSets returns the rule sets this server holds, ordered by name.
     * </pre>
     */
    default void listRuleSets(io.github.panyam.agni.v1.webapi.ListRuleSetsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListRuleSetsMethod(), responseObserver);
    }

    /**
     * <pre>
     * UpdateRuleSet changes a rule set's title, config or files, the fields update_mask names. A rule
     * set's hash moves whenever its config or its files change.
     * </pre>
     */
    default void updateRuleSet(io.github.panyam.agni.v1.webapi.UpdateRuleSetRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSet> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getUpdateRuleSetMethod(), responseObserver);
    }

    /**
     * <pre>
     * DeleteRuleSet removes a rule set. A snapshot or a project that names it then fails to read,
     * naming the rule set.
     * </pre>
     */
    default void deleteRuleSet(io.github.panyam.agni.v1.webapi.DeleteRuleSetRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getDeleteRuleSetMethod(), responseObserver);
    }

    /**
     * <pre>
     * ImportRuleSetFiles keeps the rule set a project folder's files make, creating it or replacing it
     * whole. The server reads the folder's project.yaml, takes its rule, query set, profile, param,
     * checklist and naming rule sections, and keeps the files those name. Errors are as for
     * ImportLibraryFiles.
     * </pre>
     */
    default void importRuleSetFiles(io.github.panyam.agni.v1.webapi.ImportRuleSetFilesRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSet> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getImportRuleSetFilesMethod(), responseObserver);
    }

    /**
     * <pre>
     * LinkRuleSet points a rule set at a project folder in a mount, at a ref, as LinkLibrary does for a
     * library, with the same errors.
     * </pre>
     */
    default void linkRuleSet(io.github.panyam.agni.v1.webapi.LinkRuleSetRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSet> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getLinkRuleSetMethod(), responseObserver);
    }

    /**
     * <pre>
     * UnlinkRuleSet makes a linked rule set an uploaded one. Its config and files stay as they are.
     * </pre>
     */
    default void unlinkRuleSet(io.github.panyam.agni.v1.webapi.UnlinkRuleSetRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSet> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getUnlinkRuleSetMethod(), responseObserver);
    }

    /**
     * <pre>
     * SyncRuleSet brings a followed rule set to its source's current version. A pinned rule set, or one
     * whose source hasn't moved, is left as it is. An uploaded rule set is INVALID_ARGUMENT.
     * </pre>
     */
    default void syncRuleSet(io.github.panyam.agni.v1.webapi.SyncRuleSetRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.SyncRuleSetResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getSyncRuleSetMethod(), responseObserver);
    }

    /**
     * <pre>
     * The rule set's edge classes, group kinds and asserts, each a read-only child named by its name
     * (agni 2421): "rulesets/{rule_set}/edge-classes/{class}", ".../group-kinds/{kind}" and
     * ".../asserts/{assert}". A List is in name order, asserts in the rule set's order, and a Get of
     * one the rule set does not have is NOT_FOUND. An edit goes through a draft.
     * </pre>
     */
    default void listRuleSetEdgeClasses(io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListRuleSetEdgeClassesMethod(), responseObserver);
    }

    /**
     */
    default void getRuleSetEdgeClass(io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetEdgeClass> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetRuleSetEdgeClassMethod(), responseObserver);
    }

    /**
     */
    default void listRuleSetGroupKinds(io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListRuleSetGroupKindsMethod(), responseObserver);
    }

    /**
     */
    default void getRuleSetGroupKind(io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetGroupKind> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetRuleSetGroupKindMethod(), responseObserver);
    }

    /**
     */
    default void listRuleSetAsserts(io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getListRuleSetAssertsMethod(), responseObserver);
    }

    /**
     */
    default void getRuleSetAssert(io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetAssert> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getGetRuleSetAssertMethod(), responseObserver);
    }

    /**
     * <pre>
     * RenderRuleSet writes a rule set as the YAML a project.yaml holds, the stored one by name or a
     * config given as a value.
     * </pre>
     */
    default void renderRuleSet(io.github.panyam.agni.v1.webapi.RenderRuleSetRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RenderedPack> responseObserver) {
      io.grpc.stub.ServerCalls.asyncUnimplementedUnaryCall(getRenderRuleSetMethod(), responseObserver);
    }
  }

  /**
   * Base class for the server implementation of the service RuleSetService.
   * <pre>
   * This file defines RuleSetService, which keeps the rule sets a server holds (agni issue 2451). A rule
   * set says what to check a design for: rules, query sets, interface profiles, datasheet parameters,
   * review checklists and naming rules. A design needs none of it to read, so a design names no rule
   * set. A project names default rule sets, and a check, a snapshot or a report names more. How to read
   * the design is in a library instead (libraries.proto).
   * A rule set is a resource (CONSTRAINTS C23). A report records each rule set's hash, so a later read
   * can say the rules changed since.
   * </pre>
   */
  public static abstract class RuleSetServiceImplBase
      implements io.grpc.BindableService, AsyncService {

    @java.lang.Override public final io.grpc.ServerServiceDefinition bindService() {
      return RuleSetServiceGrpc.bindService(this);
    }
  }

  /**
   * A stub to allow clients to do asynchronous rpc calls to service RuleSetService.
   * <pre>
   * This file defines RuleSetService, which keeps the rule sets a server holds (agni issue 2451). A rule
   * set says what to check a design for: rules, query sets, interface profiles, datasheet parameters,
   * review checklists and naming rules. A design needs none of it to read, so a design names no rule
   * set. A project names default rule sets, and a check, a snapshot or a report names more. How to read
   * the design is in a library instead (libraries.proto).
   * A rule set is a resource (CONSTRAINTS C23). A report records each rule set's hash, so a later read
   * can say the rules changed since.
   * </pre>
   */
  public static final class RuleSetServiceStub
      extends io.grpc.stub.AbstractAsyncStub<RuleSetServiceStub> {
    private RuleSetServiceStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected RuleSetServiceStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new RuleSetServiceStub(channel, callOptions);
    }

    /**
     * <pre>
     * CreateRuleSet keeps a new rule set. An id a rule set already holds is ALREADY_EXISTS. A server
     * started without --store answers FAILED_PRECONDITION. A rule set with files needs --uploads too,
     * and contents the server lacks are FAILED_PRECONDITION with a BlobsMissing detail.
     * </pre>
     */
    public void createRuleSet(io.github.panyam.agni.v1.webapi.CreateRuleSetRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSet> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getCreateRuleSetMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * GetRuleSet returns one rule set by resource name.
     * </pre>
     */
    public void getRuleSet(io.github.panyam.agni.v1.webapi.GetRuleSetRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSet> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetRuleSetMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ListRuleSets returns the rule sets this server holds, ordered by name.
     * </pre>
     */
    public void listRuleSets(io.github.panyam.agni.v1.webapi.ListRuleSetsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListRuleSetsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * UpdateRuleSet changes a rule set's title, config or files, the fields update_mask names. A rule
     * set's hash moves whenever its config or its files change.
     * </pre>
     */
    public void updateRuleSet(io.github.panyam.agni.v1.webapi.UpdateRuleSetRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSet> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getUpdateRuleSetMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * DeleteRuleSet removes a rule set. A snapshot or a project that names it then fails to read,
     * naming the rule set.
     * </pre>
     */
    public void deleteRuleSet(io.github.panyam.agni.v1.webapi.DeleteRuleSetRequest request,
        io.grpc.stub.StreamObserver<com.google.protobuf.Empty> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getDeleteRuleSetMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * ImportRuleSetFiles keeps the rule set a project folder's files make, creating it or replacing it
     * whole. The server reads the folder's project.yaml, takes its rule, query set, profile, param,
     * checklist and naming rule sections, and keeps the files those name. Errors are as for
     * ImportLibraryFiles.
     * </pre>
     */
    public void importRuleSetFiles(io.github.panyam.agni.v1.webapi.ImportRuleSetFilesRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSet> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getImportRuleSetFilesMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * LinkRuleSet points a rule set at a project folder in a mount, at a ref, as LinkLibrary does for a
     * library, with the same errors.
     * </pre>
     */
    public void linkRuleSet(io.github.panyam.agni.v1.webapi.LinkRuleSetRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSet> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getLinkRuleSetMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * UnlinkRuleSet makes a linked rule set an uploaded one. Its config and files stay as they are.
     * </pre>
     */
    public void unlinkRuleSet(io.github.panyam.agni.v1.webapi.UnlinkRuleSetRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSet> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getUnlinkRuleSetMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * SyncRuleSet brings a followed rule set to its source's current version. A pinned rule set, or one
     * whose source hasn't moved, is left as it is. An uploaded rule set is INVALID_ARGUMENT.
     * </pre>
     */
    public void syncRuleSet(io.github.panyam.agni.v1.webapi.SyncRuleSetRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.SyncRuleSetResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getSyncRuleSetMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * The rule set's edge classes, group kinds and asserts, each a read-only child named by its name
     * (agni 2421): "rulesets/{rule_set}/edge-classes/{class}", ".../group-kinds/{kind}" and
     * ".../asserts/{assert}". A List is in name order, asserts in the rule set's order, and a Get of
     * one the rule set does not have is NOT_FOUND. An edit goes through a draft.
     * </pre>
     */
    public void listRuleSetEdgeClasses(io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListRuleSetEdgeClassesMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void getRuleSetEdgeClass(io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetEdgeClass> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetRuleSetEdgeClassMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void listRuleSetGroupKinds(io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListRuleSetGroupKindsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void getRuleSetGroupKind(io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetGroupKind> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetRuleSetGroupKindMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void listRuleSetAsserts(io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getListRuleSetAssertsMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     */
    public void getRuleSetAssert(io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetAssert> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getGetRuleSetAssertMethod(), getCallOptions()), request, responseObserver);
    }

    /**
     * <pre>
     * RenderRuleSet writes a rule set as the YAML a project.yaml holds, the stored one by name or a
     * config given as a value.
     * </pre>
     */
    public void renderRuleSet(io.github.panyam.agni.v1.webapi.RenderRuleSetRequest request,
        io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RenderedPack> responseObserver) {
      io.grpc.stub.ClientCalls.asyncUnaryCall(
          getChannel().newCall(getRenderRuleSetMethod(), getCallOptions()), request, responseObserver);
    }
  }

  /**
   * A stub to allow clients to do synchronous rpc calls to service RuleSetService.
   * <pre>
   * This file defines RuleSetService, which keeps the rule sets a server holds (agni issue 2451). A rule
   * set says what to check a design for: rules, query sets, interface profiles, datasheet parameters,
   * review checklists and naming rules. A design needs none of it to read, so a design names no rule
   * set. A project names default rule sets, and a check, a snapshot or a report names more. How to read
   * the design is in a library instead (libraries.proto).
   * A rule set is a resource (CONSTRAINTS C23). A report records each rule set's hash, so a later read
   * can say the rules changed since.
   * </pre>
   */
  public static final class RuleSetServiceBlockingV2Stub
      extends io.grpc.stub.AbstractBlockingStub<RuleSetServiceBlockingV2Stub> {
    private RuleSetServiceBlockingV2Stub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected RuleSetServiceBlockingV2Stub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new RuleSetServiceBlockingV2Stub(channel, callOptions);
    }

    /**
     * <pre>
     * CreateRuleSet keeps a new rule set. An id a rule set already holds is ALREADY_EXISTS. A server
     * started without --store answers FAILED_PRECONDITION. A rule set with files needs --uploads too,
     * and contents the server lacks are FAILED_PRECONDITION with a BlobsMissing detail.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RuleSet createRuleSet(io.github.panyam.agni.v1.webapi.CreateRuleSetRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getCreateRuleSetMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetRuleSet returns one rule set by resource name.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RuleSet getRuleSet(io.github.panyam.agni.v1.webapi.GetRuleSetRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetRuleSetMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListRuleSets returns the rule sets this server holds, ordered by name.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListRuleSetsResponse listRuleSets(io.github.panyam.agni.v1.webapi.ListRuleSetsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListRuleSetsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateRuleSet changes a rule set's title, config or files, the fields update_mask names. A rule
     * set's hash moves whenever its config or its files change.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RuleSet updateRuleSet(io.github.panyam.agni.v1.webapi.UpdateRuleSetRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getUpdateRuleSetMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteRuleSet removes a rule set. A snapshot or a project that names it then fails to read,
     * naming the rule set.
     * </pre>
     */
    public com.google.protobuf.Empty deleteRuleSet(io.github.panyam.agni.v1.webapi.DeleteRuleSetRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getDeleteRuleSetMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ImportRuleSetFiles keeps the rule set a project folder's files make, creating it or replacing it
     * whole. The server reads the folder's project.yaml, takes its rule, query set, profile, param,
     * checklist and naming rule sections, and keeps the files those name. Errors are as for
     * ImportLibraryFiles.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RuleSet importRuleSetFiles(io.github.panyam.agni.v1.webapi.ImportRuleSetFilesRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getImportRuleSetFilesMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * LinkRuleSet points a rule set at a project folder in a mount, at a ref, as LinkLibrary does for a
     * library, with the same errors.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RuleSet linkRuleSet(io.github.panyam.agni.v1.webapi.LinkRuleSetRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getLinkRuleSetMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UnlinkRuleSet makes a linked rule set an uploaded one. Its config and files stay as they are.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RuleSet unlinkRuleSet(io.github.panyam.agni.v1.webapi.UnlinkRuleSetRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getUnlinkRuleSetMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * SyncRuleSet brings a followed rule set to its source's current version. A pinned rule set, or one
     * whose source hasn't moved, is left as it is. An uploaded rule set is INVALID_ARGUMENT.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.SyncRuleSetResponse syncRuleSet(io.github.panyam.agni.v1.webapi.SyncRuleSetRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getSyncRuleSetMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * The rule set's edge classes, group kinds and asserts, each a read-only child named by its name
     * (agni 2421): "rulesets/{rule_set}/edge-classes/{class}", ".../group-kinds/{kind}" and
     * ".../asserts/{assert}". A List is in name order, asserts in the rule set's order, and a Get of
     * one the rule set does not have is NOT_FOUND. An edit goes through a draft.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse listRuleSetEdgeClasses(io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListRuleSetEdgeClassesMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.RuleSetEdgeClass getRuleSetEdgeClass(io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetRuleSetEdgeClassMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse listRuleSetGroupKinds(io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListRuleSetGroupKindsMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.RuleSetGroupKind getRuleSetGroupKind(io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetRuleSetGroupKindMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse listRuleSetAsserts(io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getListRuleSetAssertsMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.RuleSetAssert getRuleSetAssert(io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getGetRuleSetAssertMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * RenderRuleSet writes a rule set as the YAML a project.yaml holds, the stored one by name or a
     * config given as a value.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RenderedPack renderRuleSet(io.github.panyam.agni.v1.webapi.RenderRuleSetRequest request) throws io.grpc.StatusException {
      return io.grpc.stub.ClientCalls.blockingV2UnaryCall(
          getChannel(), getRenderRuleSetMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do limited synchronous rpc calls to service RuleSetService.
   * <pre>
   * This file defines RuleSetService, which keeps the rule sets a server holds (agni issue 2451). A rule
   * set says what to check a design for: rules, query sets, interface profiles, datasheet parameters,
   * review checklists and naming rules. A design needs none of it to read, so a design names no rule
   * set. A project names default rule sets, and a check, a snapshot or a report names more. How to read
   * the design is in a library instead (libraries.proto).
   * A rule set is a resource (CONSTRAINTS C23). A report records each rule set's hash, so a later read
   * can say the rules changed since.
   * </pre>
   */
  public static final class RuleSetServiceBlockingStub
      extends io.grpc.stub.AbstractBlockingStub<RuleSetServiceBlockingStub> {
    private RuleSetServiceBlockingStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected RuleSetServiceBlockingStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new RuleSetServiceBlockingStub(channel, callOptions);
    }

    /**
     * <pre>
     * CreateRuleSet keeps a new rule set. An id a rule set already holds is ALREADY_EXISTS. A server
     * started without --store answers FAILED_PRECONDITION. A rule set with files needs --uploads too,
     * and contents the server lacks are FAILED_PRECONDITION with a BlobsMissing detail.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RuleSet createRuleSet(io.github.panyam.agni.v1.webapi.CreateRuleSetRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getCreateRuleSetMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * GetRuleSet returns one rule set by resource name.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RuleSet getRuleSet(io.github.panyam.agni.v1.webapi.GetRuleSetRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetRuleSetMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ListRuleSets returns the rule sets this server holds, ordered by name.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListRuleSetsResponse listRuleSets(io.github.panyam.agni.v1.webapi.ListRuleSetsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListRuleSetsMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UpdateRuleSet changes a rule set's title, config or files, the fields update_mask names. A rule
     * set's hash moves whenever its config or its files change.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RuleSet updateRuleSet(io.github.panyam.agni.v1.webapi.UpdateRuleSetRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getUpdateRuleSetMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * DeleteRuleSet removes a rule set. A snapshot or a project that names it then fails to read,
     * naming the rule set.
     * </pre>
     */
    public com.google.protobuf.Empty deleteRuleSet(io.github.panyam.agni.v1.webapi.DeleteRuleSetRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getDeleteRuleSetMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * ImportRuleSetFiles keeps the rule set a project folder's files make, creating it or replacing it
     * whole. The server reads the folder's project.yaml, takes its rule, query set, profile, param,
     * checklist and naming rule sections, and keeps the files those name. Errors are as for
     * ImportLibraryFiles.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RuleSet importRuleSetFiles(io.github.panyam.agni.v1.webapi.ImportRuleSetFilesRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getImportRuleSetFilesMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * LinkRuleSet points a rule set at a project folder in a mount, at a ref, as LinkLibrary does for a
     * library, with the same errors.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RuleSet linkRuleSet(io.github.panyam.agni.v1.webapi.LinkRuleSetRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getLinkRuleSetMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * UnlinkRuleSet makes a linked rule set an uploaded one. Its config and files stay as they are.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RuleSet unlinkRuleSet(io.github.panyam.agni.v1.webapi.UnlinkRuleSetRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getUnlinkRuleSetMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * SyncRuleSet brings a followed rule set to its source's current version. A pinned rule set, or one
     * whose source hasn't moved, is left as it is. An uploaded rule set is INVALID_ARGUMENT.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.SyncRuleSetResponse syncRuleSet(io.github.panyam.agni.v1.webapi.SyncRuleSetRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getSyncRuleSetMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * The rule set's edge classes, group kinds and asserts, each a read-only child named by its name
     * (agni 2421): "rulesets/{rule_set}/edge-classes/{class}", ".../group-kinds/{kind}" and
     * ".../asserts/{assert}". A List is in name order, asserts in the rule set's order, and a Get of
     * one the rule set does not have is NOT_FOUND. An edit goes through a draft.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse listRuleSetEdgeClasses(io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListRuleSetEdgeClassesMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.RuleSetEdgeClass getRuleSetEdgeClass(io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetRuleSetEdgeClassMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse listRuleSetGroupKinds(io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListRuleSetGroupKindsMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.RuleSetGroupKind getRuleSetGroupKind(io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetRuleSetGroupKindMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse listRuleSetAsserts(io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getListRuleSetAssertsMethod(), getCallOptions(), request);
    }

    /**
     */
    public io.github.panyam.agni.v1.webapi.RuleSetAssert getRuleSetAssert(io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getGetRuleSetAssertMethod(), getCallOptions(), request);
    }

    /**
     * <pre>
     * RenderRuleSet writes a rule set as the YAML a project.yaml holds, the stored one by name or a
     * config given as a value.
     * </pre>
     */
    public io.github.panyam.agni.v1.webapi.RenderedPack renderRuleSet(io.github.panyam.agni.v1.webapi.RenderRuleSetRequest request) {
      return io.grpc.stub.ClientCalls.blockingUnaryCall(
          getChannel(), getRenderRuleSetMethod(), getCallOptions(), request);
    }
  }

  /**
   * A stub to allow clients to do ListenableFuture-style rpc calls to service RuleSetService.
   * <pre>
   * This file defines RuleSetService, which keeps the rule sets a server holds (agni issue 2451). A rule
   * set says what to check a design for: rules, query sets, interface profiles, datasheet parameters,
   * review checklists and naming rules. A design needs none of it to read, so a design names no rule
   * set. A project names default rule sets, and a check, a snapshot or a report names more. How to read
   * the design is in a library instead (libraries.proto).
   * A rule set is a resource (CONSTRAINTS C23). A report records each rule set's hash, so a later read
   * can say the rules changed since.
   * </pre>
   */
  public static final class RuleSetServiceFutureStub
      extends io.grpc.stub.AbstractFutureStub<RuleSetServiceFutureStub> {
    private RuleSetServiceFutureStub(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      super(channel, callOptions);
    }

    @java.lang.Override
    protected RuleSetServiceFutureStub build(
        io.grpc.Channel channel, io.grpc.CallOptions callOptions) {
      return new RuleSetServiceFutureStub(channel, callOptions);
    }

    /**
     * <pre>
     * CreateRuleSet keeps a new rule set. An id a rule set already holds is ALREADY_EXISTS. A server
     * started without --store answers FAILED_PRECONDITION. A rule set with files needs --uploads too,
     * and contents the server lacks are FAILED_PRECONDITION with a BlobsMissing detail.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.RuleSet> createRuleSet(
        io.github.panyam.agni.v1.webapi.CreateRuleSetRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getCreateRuleSetMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * GetRuleSet returns one rule set by resource name.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.RuleSet> getRuleSet(
        io.github.panyam.agni.v1.webapi.GetRuleSetRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetRuleSetMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ListRuleSets returns the rule sets this server holds, ordered by name.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListRuleSetsResponse> listRuleSets(
        io.github.panyam.agni.v1.webapi.ListRuleSetsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListRuleSetsMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * UpdateRuleSet changes a rule set's title, config or files, the fields update_mask names. A rule
     * set's hash moves whenever its config or its files change.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.RuleSet> updateRuleSet(
        io.github.panyam.agni.v1.webapi.UpdateRuleSetRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getUpdateRuleSetMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * DeleteRuleSet removes a rule set. A snapshot or a project that names it then fails to read,
     * naming the rule set.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<com.google.protobuf.Empty> deleteRuleSet(
        io.github.panyam.agni.v1.webapi.DeleteRuleSetRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getDeleteRuleSetMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * ImportRuleSetFiles keeps the rule set a project folder's files make, creating it or replacing it
     * whole. The server reads the folder's project.yaml, takes its rule, query set, profile, param,
     * checklist and naming rule sections, and keeps the files those name. Errors are as for
     * ImportLibraryFiles.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.RuleSet> importRuleSetFiles(
        io.github.panyam.agni.v1.webapi.ImportRuleSetFilesRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getImportRuleSetFilesMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * LinkRuleSet points a rule set at a project folder in a mount, at a ref, as LinkLibrary does for a
     * library, with the same errors.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.RuleSet> linkRuleSet(
        io.github.panyam.agni.v1.webapi.LinkRuleSetRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getLinkRuleSetMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * UnlinkRuleSet makes a linked rule set an uploaded one. Its config and files stay as they are.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.RuleSet> unlinkRuleSet(
        io.github.panyam.agni.v1.webapi.UnlinkRuleSetRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getUnlinkRuleSetMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * SyncRuleSet brings a followed rule set to its source's current version. A pinned rule set, or one
     * whose source hasn't moved, is left as it is. An uploaded rule set is INVALID_ARGUMENT.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.SyncRuleSetResponse> syncRuleSet(
        io.github.panyam.agni.v1.webapi.SyncRuleSetRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getSyncRuleSetMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * The rule set's edge classes, group kinds and asserts, each a read-only child named by its name
     * (agni 2421): "rulesets/{rule_set}/edge-classes/{class}", ".../group-kinds/{kind}" and
     * ".../asserts/{assert}". A List is in name order, asserts in the rule set's order, and a Get of
     * one the rule set does not have is NOT_FOUND. An edit goes through a draft.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse> listRuleSetEdgeClasses(
        io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListRuleSetEdgeClassesMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.RuleSetEdgeClass> getRuleSetEdgeClass(
        io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetRuleSetEdgeClassMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse> listRuleSetGroupKinds(
        io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListRuleSetGroupKindsMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.RuleSetGroupKind> getRuleSetGroupKind(
        io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetRuleSetGroupKindMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse> listRuleSetAsserts(
        io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getListRuleSetAssertsMethod(), getCallOptions()), request);
    }

    /**
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.RuleSetAssert> getRuleSetAssert(
        io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getGetRuleSetAssertMethod(), getCallOptions()), request);
    }

    /**
     * <pre>
     * RenderRuleSet writes a rule set as the YAML a project.yaml holds, the stored one by name or a
     * config given as a value.
     * </pre>
     */
    public com.google.common.util.concurrent.ListenableFuture<io.github.panyam.agni.v1.webapi.RenderedPack> renderRuleSet(
        io.github.panyam.agni.v1.webapi.RenderRuleSetRequest request) {
      return io.grpc.stub.ClientCalls.futureUnaryCall(
          getChannel().newCall(getRenderRuleSetMethod(), getCallOptions()), request);
    }
  }

  private static final int METHODID_CREATE_RULE_SET = 0;
  private static final int METHODID_GET_RULE_SET = 1;
  private static final int METHODID_LIST_RULE_SETS = 2;
  private static final int METHODID_UPDATE_RULE_SET = 3;
  private static final int METHODID_DELETE_RULE_SET = 4;
  private static final int METHODID_IMPORT_RULE_SET_FILES = 5;
  private static final int METHODID_LINK_RULE_SET = 6;
  private static final int METHODID_UNLINK_RULE_SET = 7;
  private static final int METHODID_SYNC_RULE_SET = 8;
  private static final int METHODID_LIST_RULE_SET_EDGE_CLASSES = 9;
  private static final int METHODID_GET_RULE_SET_EDGE_CLASS = 10;
  private static final int METHODID_LIST_RULE_SET_GROUP_KINDS = 11;
  private static final int METHODID_GET_RULE_SET_GROUP_KIND = 12;
  private static final int METHODID_LIST_RULE_SET_ASSERTS = 13;
  private static final int METHODID_GET_RULE_SET_ASSERT = 14;
  private static final int METHODID_RENDER_RULE_SET = 15;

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
        case METHODID_CREATE_RULE_SET:
          serviceImpl.createRuleSet((io.github.panyam.agni.v1.webapi.CreateRuleSetRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSet>) responseObserver);
          break;
        case METHODID_GET_RULE_SET:
          serviceImpl.getRuleSet((io.github.panyam.agni.v1.webapi.GetRuleSetRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSet>) responseObserver);
          break;
        case METHODID_LIST_RULE_SETS:
          serviceImpl.listRuleSets((io.github.panyam.agni.v1.webapi.ListRuleSetsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetsResponse>) responseObserver);
          break;
        case METHODID_UPDATE_RULE_SET:
          serviceImpl.updateRuleSet((io.github.panyam.agni.v1.webapi.UpdateRuleSetRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSet>) responseObserver);
          break;
        case METHODID_DELETE_RULE_SET:
          serviceImpl.deleteRuleSet((io.github.panyam.agni.v1.webapi.DeleteRuleSetRequest) request,
              (io.grpc.stub.StreamObserver<com.google.protobuf.Empty>) responseObserver);
          break;
        case METHODID_IMPORT_RULE_SET_FILES:
          serviceImpl.importRuleSetFiles((io.github.panyam.agni.v1.webapi.ImportRuleSetFilesRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSet>) responseObserver);
          break;
        case METHODID_LINK_RULE_SET:
          serviceImpl.linkRuleSet((io.github.panyam.agni.v1.webapi.LinkRuleSetRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSet>) responseObserver);
          break;
        case METHODID_UNLINK_RULE_SET:
          serviceImpl.unlinkRuleSet((io.github.panyam.agni.v1.webapi.UnlinkRuleSetRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSet>) responseObserver);
          break;
        case METHODID_SYNC_RULE_SET:
          serviceImpl.syncRuleSet((io.github.panyam.agni.v1.webapi.SyncRuleSetRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.SyncRuleSetResponse>) responseObserver);
          break;
        case METHODID_LIST_RULE_SET_EDGE_CLASSES:
          serviceImpl.listRuleSetEdgeClasses((io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse>) responseObserver);
          break;
        case METHODID_GET_RULE_SET_EDGE_CLASS:
          serviceImpl.getRuleSetEdgeClass((io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetEdgeClass>) responseObserver);
          break;
        case METHODID_LIST_RULE_SET_GROUP_KINDS:
          serviceImpl.listRuleSetGroupKinds((io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse>) responseObserver);
          break;
        case METHODID_GET_RULE_SET_GROUP_KIND:
          serviceImpl.getRuleSetGroupKind((io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetGroupKind>) responseObserver);
          break;
        case METHODID_LIST_RULE_SET_ASSERTS:
          serviceImpl.listRuleSetAsserts((io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse>) responseObserver);
          break;
        case METHODID_GET_RULE_SET_ASSERT:
          serviceImpl.getRuleSetAssert((io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest) request,
              (io.grpc.stub.StreamObserver<io.github.panyam.agni.v1.webapi.RuleSetAssert>) responseObserver);
          break;
        case METHODID_RENDER_RULE_SET:
          serviceImpl.renderRuleSet((io.github.panyam.agni.v1.webapi.RenderRuleSetRequest) request,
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
          getCreateRuleSetMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.CreateRuleSetRequest,
              io.github.panyam.agni.v1.webapi.RuleSet>(
                service, METHODID_CREATE_RULE_SET)))
        .addMethod(
          getGetRuleSetMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetRuleSetRequest,
              io.github.panyam.agni.v1.webapi.RuleSet>(
                service, METHODID_GET_RULE_SET)))
        .addMethod(
          getListRuleSetsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListRuleSetsRequest,
              io.github.panyam.agni.v1.webapi.ListRuleSetsResponse>(
                service, METHODID_LIST_RULE_SETS)))
        .addMethod(
          getUpdateRuleSetMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.UpdateRuleSetRequest,
              io.github.panyam.agni.v1.webapi.RuleSet>(
                service, METHODID_UPDATE_RULE_SET)))
        .addMethod(
          getDeleteRuleSetMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.DeleteRuleSetRequest,
              com.google.protobuf.Empty>(
                service, METHODID_DELETE_RULE_SET)))
        .addMethod(
          getImportRuleSetFilesMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ImportRuleSetFilesRequest,
              io.github.panyam.agni.v1.webapi.RuleSet>(
                service, METHODID_IMPORT_RULE_SET_FILES)))
        .addMethod(
          getLinkRuleSetMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.LinkRuleSetRequest,
              io.github.panyam.agni.v1.webapi.RuleSet>(
                service, METHODID_LINK_RULE_SET)))
        .addMethod(
          getUnlinkRuleSetMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.UnlinkRuleSetRequest,
              io.github.panyam.agni.v1.webapi.RuleSet>(
                service, METHODID_UNLINK_RULE_SET)))
        .addMethod(
          getSyncRuleSetMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.SyncRuleSetRequest,
              io.github.panyam.agni.v1.webapi.SyncRuleSetResponse>(
                service, METHODID_SYNC_RULE_SET)))
        .addMethod(
          getListRuleSetEdgeClassesMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest,
              io.github.panyam.agni.v1.webapi.ListRuleSetEdgeClassesResponse>(
                service, METHODID_LIST_RULE_SET_EDGE_CLASSES)))
        .addMethod(
          getGetRuleSetEdgeClassMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest,
              io.github.panyam.agni.v1.webapi.RuleSetEdgeClass>(
                service, METHODID_GET_RULE_SET_EDGE_CLASS)))
        .addMethod(
          getListRuleSetGroupKindsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest,
              io.github.panyam.agni.v1.webapi.ListRuleSetGroupKindsResponse>(
                service, METHODID_LIST_RULE_SET_GROUP_KINDS)))
        .addMethod(
          getGetRuleSetGroupKindMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest,
              io.github.panyam.agni.v1.webapi.RuleSetGroupKind>(
                service, METHODID_GET_RULE_SET_GROUP_KIND)))
        .addMethod(
          getListRuleSetAssertsMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.ListRuleSetPartsRequest,
              io.github.panyam.agni.v1.webapi.ListRuleSetAssertsResponse>(
                service, METHODID_LIST_RULE_SET_ASSERTS)))
        .addMethod(
          getGetRuleSetAssertMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.GetRuleSetPartRequest,
              io.github.panyam.agni.v1.webapi.RuleSetAssert>(
                service, METHODID_GET_RULE_SET_ASSERT)))
        .addMethod(
          getRenderRuleSetMethod(),
          io.grpc.stub.ServerCalls.asyncUnaryCall(
            new MethodHandlers<
              io.github.panyam.agni.v1.webapi.RenderRuleSetRequest,
              io.github.panyam.agni.v1.webapi.RenderedPack>(
                service, METHODID_RENDER_RULE_SET)))
        .build();
  }

  private static abstract class RuleSetServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoFileDescriptorSupplier, io.grpc.protobuf.ProtoServiceDescriptorSupplier {
    RuleSetServiceBaseDescriptorSupplier() {}

    @java.lang.Override
    public com.google.protobuf.Descriptors.FileDescriptor getFileDescriptor() {
      return io.github.panyam.agni.v1.webapi.RulesetsProto.getDescriptor();
    }

    @java.lang.Override
    public com.google.protobuf.Descriptors.ServiceDescriptor getServiceDescriptor() {
      return getFileDescriptor().findServiceByName("RuleSetService");
    }
  }

  private static final class RuleSetServiceFileDescriptorSupplier
      extends RuleSetServiceBaseDescriptorSupplier {
    RuleSetServiceFileDescriptorSupplier() {}
  }

  private static final class RuleSetServiceMethodDescriptorSupplier
      extends RuleSetServiceBaseDescriptorSupplier
      implements io.grpc.protobuf.ProtoMethodDescriptorSupplier {
    private final java.lang.String methodName;

    RuleSetServiceMethodDescriptorSupplier(java.lang.String methodName) {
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
      synchronized (RuleSetServiceGrpc.class) {
        result = serviceDescriptor;
        if (result == null) {
          serviceDescriptor = result = io.grpc.ServiceDescriptor.newBuilder(SERVICE_NAME)
              .setSchemaDescriptor(new RuleSetServiceFileDescriptorSupplier())
              .addMethod(getCreateRuleSetMethod())
              .addMethod(getGetRuleSetMethod())
              .addMethod(getListRuleSetsMethod())
              .addMethod(getUpdateRuleSetMethod())
              .addMethod(getDeleteRuleSetMethod())
              .addMethod(getImportRuleSetFilesMethod())
              .addMethod(getLinkRuleSetMethod())
              .addMethod(getUnlinkRuleSetMethod())
              .addMethod(getSyncRuleSetMethod())
              .addMethod(getListRuleSetEdgeClassesMethod())
              .addMethod(getGetRuleSetEdgeClassMethod())
              .addMethod(getListRuleSetGroupKindsMethod())
              .addMethod(getGetRuleSetGroupKindMethod())
              .addMethod(getListRuleSetAssertsMethod())
              .addMethod(getGetRuleSetAssertMethod())
              .addMethod(getRenderRuleSetMethod())
              .build();
        }
      }
    }
    return result;
  }
}
