package id.wangku.app.data.local

import androidx.room.Entity
import androidx.room.PrimaryKey

/** Outbox: queued local operations pending a push (FIFO, batched ≤500). */
@Entity(tableName = "outbox")
data class OutboxEntity(
    @PrimaryKey(autoGenerate = true) val rowId: Long = 0,
    val op: String, // "upsert" | "delete"
    /** Full TxInput JSON for upsert; transaction id for delete. */
    val payload: String,
    /** The transaction id the op applies to (for drop-by-id after pull). */
    val txId: String,
    val createdAt: String,
)
