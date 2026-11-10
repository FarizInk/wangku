package id.wangku.app.core

import java.util.UUID

/** Single source of client-generated ids (so tests/tasks don't hardcode). */
object Ids {
    fun newUuid(): String = UUID.randomUUID().toString()
}
