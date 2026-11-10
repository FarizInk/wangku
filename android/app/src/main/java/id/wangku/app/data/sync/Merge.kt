package id.wangku.app.data.sync


/** What the merge decides for one pulled transaction. */
enum class SyncAction {
    /** Upsert the server row over the local copy, drop any queued local op. */
    ApplyServer,

    /** Keep the local pending row; its outbox op stays queued. */
    KeepLocal,
}

/** Row shape distilled from TransactionEntity for pure-table testing. */
data class SimulationRow(
    val id: String,
    val updatedAt: String,
    val needsPush: Boolean,
    val deleted: Boolean,
    val amount: Long = 0,
)

/**
 * LWW merge (Review Focus #1): timestamps carry the decision.
 * Rule: apply the server copy UNLESS the local row is pending (needs_push)
 * AND strictly NEWER than the server row. A tie (`>=`) resolves to the
 * server — matching the backend's `stored >= incoming ⇒ stale` behavior —
 * which guarantees the same final state on both machines. Pulled tombstones
 * always win over a NON-pending local row; over a pending one they apply
 * only when strictly newer (else the local edit still deserves its push).
 */
fun decide(local: SimulationRow?, server: SimulationRow, isQueued: Boolean, serverDeleted: Boolean): SyncAction {
    if (local == null) return SyncAction.ApplyServer

    val serverIsNewer = local.updatedAt < server.updatedAt
    val tie = local.updatedAt == server.updatedAt

    if (!local.needsPush && !isQueued) {
        // Nothing local is pending: the server copy always rules.
        return SyncAction.ApplyServer
    }
    if (serverDeleted) {
        return if (serverIsNewer || (!tie && local.updatedAt < server.updatedAt)) SyncAction.ApplyServer
        else if (tie) SyncAction.ApplyServer // tie: server wins
        else SyncAction.KeepLocal
    }
    return if (serverIsNewer || tie) SyncAction.ApplyServer else SyncAction.KeepLocal
}
