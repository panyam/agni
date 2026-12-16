package io.github.panyam.agni.client;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.google.protobuf.Any;
import io.github.panyam.agni.v1.webapi.PartsUnprepared;
import io.grpc.Status;
import io.grpc.protobuf.StatusProto;
import java.util.Optional;
import org.junit.jupiter.api.Test;

class AgniErrorsTest {
  @Test
  void partsUnpreparedReadsAServeRoleRefusal() {
    PartsUnprepared pu =
        PartsUnprepared.newBuilder().setSnapshot("snapshots/s1").setProducer("board").build();
    Throwable refused =
        StatusProto.toStatusRuntimeException(
            com.google.rpc.Status.newBuilder()
                .setCode(Status.Code.FAILED_PRECONDITION.value())
                .setMessage("unprepared")
                .addDetails(Any.pack(pu))
                .build());

    assertEquals(Optional.of("failed_precondition"), AgniErrors.code(refused));
    assertEquals(Optional.of(pu), AgniErrors.partsUnprepared(refused));
    assertTrue(AgniErrors.snapshotUnavailable(refused).isEmpty());
    assertTrue(AgniErrors.partsUnprepared(Status.NOT_FOUND.asRuntimeException()).isEmpty());
  }
}
