package id.wangku.app.data.local

import id.wangku.app.domain.CategoryRecord
import id.wangku.app.domain.ItemRecord
import id.wangku.app.domain.TransactionRecord
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.map

/**
 * Composed store functions (plain, non-@Dao) — the orchestration layer
 * ViewModels use. Room DAO surface stays dumb; all Flow mapping lives here.
 */

fun TransactionDao.observeMonth(month: String): Flow<List<TransactionRecord>> =
    observeMonthRows(month).map { rows -> rows.map { it.toRecord() } }

fun TransactionDao.observeSummary(month: String): Flow<MonthSummary> =
    observeSummaryRaw(month).map { MonthSummary(it.keluar, it.masuk) }

suspend fun TransactionDao.getWithItems(id: String): Pair<TransactionEntity, List<ItemRecord>>? {
    val tx = getById(id) ?: return null
    return tx to itemsFor(id).map { it.toRecord() }
}

suspend fun TransactionDao.putWithItems(record: TransactionEntity, items: List<ItemRecord>) {
    upsertAll(listOf(record))
    deleteItems(record.id)
    if (items.isNotEmpty()) upsertItems(items.mapIndexed { i, it -> it.toEntity(record.id, i) })
}

fun CategoryDao.observeAll(): Flow<List<CategoryRecord>> =
    observeAllRows().map { rows -> rows.map { it.toRecord() } }

suspend fun CategoryDao.replace(list: List<CategoryRecord>) = replaceAll(list.map { it.toEntity() })
