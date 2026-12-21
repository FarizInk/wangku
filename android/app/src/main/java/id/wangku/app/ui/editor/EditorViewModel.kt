package id.wangku.app.ui.editor

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import id.wangku.app.core.Rupiah
import id.wangku.app.data.local.CategoryDao
import id.wangku.app.data.local.OutboxDao
import id.wangku.app.data.local.TransactionDao
import id.wangku.app.data.local.getWithItems
import id.wangku.app.data.local.observeAll
import id.wangku.app.data.local.putWithItems
import id.wangku.app.data.local.toEntity
import id.wangku.app.data.local.toRecord
import id.wangku.app.data.remote.ApiClient
import id.wangku.app.data.remote.NewCategoryRequest
import id.wangku.app.data.remote.TxJson
import id.wangku.app.data.sync.OutboxWriter
import id.wangku.app.domain.CategoryRecord
import id.wangku.app.domain.ItemRecord
import id.wangku.app.domain.ScanDraft
import id.wangku.app.domain.TransactionRecord
import id.wangku.app.domain.TxFactory
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch

/** Editor modes (plan Task 10): edit an existing row, new blank, or scan-review. */
sealed interface EditorMode {
    data class Edit(val txId: String) : EditorMode
    data object New : EditorMode
    data class ReviewScan(
        val draft: ScanDraft,
        val photoLocalPath: String?,
        /** The photo /api/scan stored; "" (no upload) means none. */
        val photoId: String? = draft.photoId?.ifEmpty { null },
    ) : EditorMode
}

data class EditorUiState(
    val record: TransactionRecord? = null,
    val amountText: String = "",
    val manualAmount: Boolean = false,
    val categoriesOut: List<CategoryRecord> = emptyList(),
    val categoriesIn: List<CategoryRecord> = emptyList(),
    val errorMessage: String? = null,
    val saving: Boolean = false,
    val saved: Boolean = false,
)

/** One form for manual/scan review (spec §6 "two entrances, one form"). */
class EditorViewModel(
    private val mode: EditorMode,
    private val txs: TransactionDao,
    private val categories: CategoryDao,
    private val outbox: OutboxDao,
    private val sessionToken: () -> String?,
    private val createCategoryRemote: suspend (arah: String, nama: String) -> String?,
) : ViewModel() {

    private val _state = MutableStateFlow(initial())
    val state: StateFlow<EditorUiState> = _state

    init {
        viewModelScope.launch {
            val all = categories.observeAll().first()
            _state.value = _state.value.copy(
                categoriesOut = all.filter { it.arah == "out" },
                categoriesIn = all.filter { it.arah == "in" },
            )
        }
        if (mode is EditorMode.Edit) {
            viewModelScope.launch {
                val pair = txs.getWithItems(mode.txId) ?: return@launch
                val record = pair.first.toRecord(pair.second)
                _state.value = _state.value.copy(
                    record = record,
                    amountText = if (record.amount == 0L) "" else record.amount.toString(),
                    manualAmount = true, // editing never auto-overwrites the amount
                )
            }
        }
    }

    private fun initial(): EditorUiState = when (mode) {
        is EditorMode.New -> EditorUiState(record = TxFactory.newTx())
        is EditorMode.Edit -> EditorUiState()
        is EditorMode.ReviewScan ->
            EditorUiState(
                record = TxFactory.fromScanDraft(mode.draft, photoId = mode.photoId)
                    .copy(localPhotoPath = mode.photoLocalPath),
            )
    }

    fun record(): TransactionRecord? = _state.value.record

    fun onAmount(text: String) {
        val digits = text.filter { it.isDigit() }.take(12)
        _state.value = _state.value.copy(
            amountText = digits,
            manualAmount = true,
            record = _state.value.record?.copy(amount = Rupiah.parseExact(digits) ?: 0),
        )
    }

    fun update(transform: (TransactionRecord) -> TransactionRecord) {
        _state.value.record?.let { current ->
            _state.value = _state.value.copy(record = transform(current))
        }
    }

    /**
     * Attaches the photo [store] writes to disk; the next sync uploads it. It
     * replaces a photo the record already has.
     */
    fun attachPhoto(store: suspend () -> String) {
        viewModelScope.launch {
            try {
                val path = store()
                update { it.copy(photo = null, localPhotoPath = path) }
                _state.value = _state.value.copy(errorMessage = null)
            } catch (_: java.io.IOException) {
                _state.value = _state.value.copy(errorMessage = "That photo can't be read. Pick another one.")
            }
        }
    }

    fun autoAmountFromItems(items: List<ItemRecord>) {
        if (_state.value.manualAmount) return
        val total = AutoSum.recompute(items, manual = false) ?: return
        _state.value = _state.value.copy(
            record = _state.value.record?.copy(amount = total),
            amountText = total.toString(),
        )
    }

    fun addCategory(arah: String, nama: String) {
        viewModelScope.launch {
            // the server refuses an entry whose category it doesn't know
            val id = if (sessionToken() != null) createCategoryRemote(arah, nama) else null
            if (id == null) {
                _state.value = _state.value.copy(
                    errorMessage = "A new category needs a connection. Save without one and add it later.",
                )
                return@launch
            }
            val newCat = CategoryRecord(
                id = id,
                arah = arah,
                nama = nama,
                mine = true,
            )
            val s = _state.value.copy(errorMessage = null)
            _state.value = if (arah == "out") {
                s.copy(categoriesOut = s.categoriesOut + newCat)
            } else {
                s.copy(categoriesIn = s.categoriesIn + newCat)
            }
            update { it.copy(kategoriId = newCat.id) }
        }
    }

    /** Validate → stamp → row + queued upsert. The same path for all modes. */
    fun save(onDone: () -> Unit) {
        val current = _state.value.record ?: return
        val amount = Rupiah.parseExact(_state.value.amountText.ifBlank { current.amount.toString() })
        if (amount == null) {
            _state.value = _state.value.copy(errorMessage = "Amount must be a number ≥ 0")
            return
        }
        if (!Regex("^\\d{4}-\\d{2}-\\d{2}$").matches(current.tanggal)) {
            _state.value = _state.value.copy(errorMessage = "Date must be YYYY-MM-DD")
            return
        }
        if (current.items.any { it.nama.isBlank() || it.qty <= 0 }) {
            _state.value = _state.value.copy(errorMessage = "Each item needs a name and qty > 0")
            return
        }
        _state.value = _state.value.copy(saving = true, errorMessage = null)
        viewModelScope.launch {
            try {
                val finalized = current.copy(amount = amount)
                val wire = TxFactory.buildTxInput(finalized) // stamps updatedAt = now
                val outboxJson = ApiClient.txAdapter.toJson(wire)
                val record = finalized.copy(
                    updatedAt = wire.updatedAt,
                    needsPush = true,
                )
                txs.putWithItems(record.toEntity(), record.items)
                outbox.put(OutboxWriter.entry("upsert", outboxJson, finalized.id))
                _state.value = _state.value.copy(saving = false, saved = true)
                onDone()
            } catch (e: Exception) {
                _state.value = _state.value.copy(saving = false, errorMessage = "Saving failed: ${e.message}")
            }
        }
    }
}
