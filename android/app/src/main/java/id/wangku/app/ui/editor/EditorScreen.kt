package id.wangku.app.ui.editor

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.KeyboardArrowDown
import androidx.compose.material.icons.filled.KeyboardArrowUp
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import id.wangku.app.core.Rupiah
import id.wangku.app.domain.CategoryRecord
import id.wangku.app.domain.ItemRecord
import id.wangku.app.ui.components.GalaxyButton
import id.wangku.app.ui.components.GalaxyButtonVariant
import id.wangku.app.ui.components.GalaxyChip
import id.wangku.app.ui.components.GalaxyTextField
import id.wangku.app.ui.theme.LocalGalaxy

/** The editor (design/04): shared form for manual + scan review. */
@Composable
fun EditorScreen(
    viewModel: EditorViewModel,
    title: String,
    onSaved: () -> Unit,
    onDelete: () -> Unit,
    canDelete: Boolean,
    onPickPhoto: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val galaxy = LocalGalaxy.current

    Column(
        modifier = modifier
            .fillMaxSize()
            .imePadding()
            .verticalScroll(rememberScrollState())
            .padding(start = 16.dp, end = 16.dp, top = 16.dp, bottom = 48.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Text(title, style = MaterialTheme.typography.headlineSmall, color = galaxy.ink)
        if (state.errorMessage != null) {
            Text(state.errorMessage!!, style = MaterialTheme.typography.bodyMedium, color = galaxy.expense)
        }
        DirectionToggle(
            current = viewModel.record()?.arah ?: "out",
            onPick = { arah -> viewModel.update { it.copy(arah = arah) } },
        )

        Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            GalaxyTextField(
                value = state.amountText,
                onValueChange = viewModel::onAmount,
                label = "Amount (Rp)",
                hint = "0",
                keyboardType = KeyboardType.Number,
                modifier = Modifier.weight(1.4f),
            )
            GalaxyTextField(
                value = viewModel.record()?.tanggal ?: "",
                onValueChange = { v -> viewModel.update { it.copy(tanggal = v.take(10)) } },
                label = "Date",
                hint = "YYYY-MM-DD",
                keyboardType = KeyboardType.Ascii,
                modifier = Modifier.weight(1f),
            )
        }

        CategoryRow(
            viewModel = viewModel,
            categories = if ((viewModel.record()?.arah ?: "out") == "out") state.categoriesOut else state.categoriesIn,
        )
        GalaxyTextField(
            value = viewModel.record()?.pihak ?: "",
            onValueChange = { v -> viewModel.update { it.copy(pihak = v.ifBlank { null }) } },
            label = if ((viewModel.record()?.arah ?: "out") == "out") "Store" else "From whom",
            hint = "Optional",
            modifier = Modifier.fillMaxWidth(),
        )
        Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            GalaxyTextField(
                value = viewModel.record()?.dompet ?: "",
                onValueChange = { v -> viewModel.update { it.copy(dompet = v.ifBlank { null }) } },
                label = "Wallet / payment method",
                hint = "Cash, GoPay, BCA…",
                modifier = Modifier.weight(1f),
            )
            GalaxyTextField(
                value = viewModel.record()?.title ?: "",
                onValueChange = { v -> viewModel.update { it.copy(title = v.ifBlank { null }) } },
                label = "Title",
                hint = "Optional",
                modifier = Modifier.weight(1f),
            )
        }
        GalaxyTextField(
            value = viewModel.record()?.catatan ?: "",
            onValueChange = { v -> viewModel.update { it.copy(catatan = v.ifBlank { null }) } },
            label = "Note",
            hint = "Optional",
            singleLine = false,
            modifier = Modifier.fillMaxWidth(),
        )

        ItemsSection(
            items = viewModel.record()?.items ?: emptyList(),
            onItemsChange = { items ->
                viewModel.update { it.copy(items = items) }
                viewModel.autoAmountFromItems(items)
            },
        )

        val hasPhoto = state.record?.photo != null || state.record?.localPhotoPath != null
        Text(
            if (hasPhoto) "Receipt photo attached" else "Receipt photo",
            style = MaterialTheme.typography.bodyMedium,
            color = galaxy.soft,
        )
        GalaxyButton(
            text = if (hasPhoto) "Replace photo" else "Attach photo",
            onClick = onPickPhoto,
            variant = GalaxyButtonVariant.Secondary,
        )

        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.End,
        ) {
            if (canDelete) {
                GalaxyButton(text = "Delete", onClick = onDelete, variant = GalaxyButtonVariant.DestructiveGhost)
                Spacer(Modifier.padding(4.dp))
            }
            GalaxyButton(
                text = if (state.saving) "Saving…" else "Save",
                onClick = { viewModel.save(onDone = onSaved) },
                enabled = !state.saving,
            )
        }
    }
}

@Composable
private fun DirectionToggle(current: String, onPick: (String) -> Unit) {
    val galaxy = LocalGalaxy.current
    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        TogglePill("Expense", selected = current == "out", activeBg = galaxy.brand, onClick = { onPick("out") }, modifier = Modifier.weight(1f))
        TogglePill("Income", selected = current == "in", activeBg = galaxy.brand, onClick = { onPick("in") }, modifier = Modifier.weight(1f))
    }
}

@Composable
private fun TogglePill(
    label: String,
    selected: Boolean,
    activeBg: androidx.compose.ui.graphics.Color,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val galaxy = LocalGalaxy.current
    androidx.compose.foundation.layout.Box(
        modifier = modifier
            .size(56.dp)
            .height(48.dp)
            .background(
                if (selected) activeBg else galaxy.surface,
                androidx.compose.foundation.shape.RoundedCornerShape(16.dp),
            )
            .clickable(onClick = onClick),
        contentAlignment = Alignment.Center,
    ) {
        androidx.compose.material3.Text(
            label,
            style = MaterialTheme.typography.bodyMedium,
            color = if (selected) androidx.compose.ui.graphics.Color.White else galaxy.soft,
        )
    }
}

@OptIn(ExperimentalMaterial3Api::class, androidx.compose.foundation.layout.ExperimentalLayoutApi::class)
@Composable
private fun CategoryRow(
    viewModel: EditorViewModel,
    categories: List<CategoryRecord>,
) {
    var newCat by remember { mutableStateOf("") }
    val current = viewModel.record()?.kategoriId
    val galaxy = LocalGalaxy.current
    Column {
        Text("Category", style = MaterialTheme.typography.bodySmall, color = galaxy.soft)
        androidx.compose.foundation.layout.FlowRow(modifier = Modifier.padding(top = 4.dp)) {
            categories.forEach { cat ->
                GalaxyChip(
                    text = cat.nama,
                    modifier = Modifier
                        .padding(2.dp)
                        .clickable { viewModel.update { it.copy(kategoriId = cat.id) } },
                    bg = if (cat.id == current) galaxy.brand else galaxy.halo,
                    fg = if (cat.id == current) androidx.compose.ui.graphics.Color.White else galaxy.soft,
                )
            }
            GalaxyChip(
                text = "+ new",
                modifier = Modifier
                    .padding(2.dp)
                    .clickable { newCat = "+" },
                bg = galaxy.halo,
                fg = galaxy.brand,
            )
        }
        if (newCat == "+") {
            var typed by remember { mutableStateOf("") }
            GalaxyTextField(
                value = typed,
                onValueChange = { typed = it },
                label = "New category name",
                hint = "Add",
                trailingContent = {
                    if (typed.isNotBlank()) {
                        IconButton(
                            onClick = {
                                viewModel.addCategory(viewModel.record()?.arah ?: "out", typed)
                                typed = ""
                                newCat = ""
                            },
                            modifier = Modifier.size(36.dp),
                        ) {
                            Icon(Icons.Filled.Add, contentDescription = "Add category", tint = galaxy.brand)
                        }
                    }
                },
            )
        }
    }
}

@Composable
private fun ItemsSection(
    items: List<ItemRecord>,
    onItemsChange: (List<ItemRecord>) -> Unit,
) {
    var open by remember { mutableStateOf(items.isNotEmpty()) }
    val galaxy = LocalGalaxy.current
    Column {
        androidx.compose.material3.Surface(
            shape = androidx.compose.foundation.shape.RoundedCornerShape(16.dp),
            color = galaxy.sunken,
            modifier = Modifier.fillMaxWidth(),
        ) {
            Column(Modifier.padding(16.dp)) {
                Row(
                    verticalAlignment = Alignment.CenterVertically,
                    modifier = Modifier
                        .fillMaxWidth()
                        .clickable { open = !open },
                ) {
                    Text("Details (optional)", style = MaterialTheme.typography.bodyMedium, color = galaxy.soft)
                    Spacer(Modifier.padding(2.dp))
                    Icon(
                        if (open) Icons.Filled.KeyboardArrowUp else Icons.Filled.KeyboardArrowDown,
                        contentDescription = null,
                        tint = galaxy.faint,
                    )
                }
                if (open) {
                    Spacer(Modifier.height(8.dp))
                    items.forEachIndexed { i, item ->
                        Row(
                            verticalAlignment = Alignment.CenterVertically,
                            horizontalArrangement = Arrangement.spacedBy(8.dp),
                            modifier = Modifier.fillMaxWidth(),
                        ) {
                            GalaxyTextField(
                                value = item.nama,
                                onValueChange = { v -> onItemsChange(items.toMutableList().also { it[i] = item.copy(nama = v) }) },
                                label = "Item",
                                hint = "Item name",
                                modifier = Modifier.weight(2f),
                            )
                            GalaxyTextField(
                                value = item.qty.toLong().toString(),
                                onValueChange = { v ->
                                    val qty = v.toDoubleOrNull() ?: 0.0
                                    onItemsChange(items.toMutableList().also { it[i] = item.copy(qty = qty) })
                                },
                                label = "Qty",
                                hint = "1",
                                keyboardType = KeyboardType.Number,
                                modifier = Modifier.weight(1f),
                            )
                            GalaxyTextField(
                                value = item.unitPrice.toString(),
                                onValueChange = { v ->
                                    val price = v.toLongOrNull() ?: 0
                                    onItemsChange(items.toMutableList().also { it[i] = item.copy(unitPrice = price) })
                                },
                                label = "Price",
                                hint = "0",
                                keyboardType = KeyboardType.Number,
                                modifier = Modifier.weight(1.2f),
                            )
                            IconButton(onClick = { onItemsChange(items - item) }, modifier = Modifier.size(36.dp)) {
                                Icon(Icons.Filled.KeyboardArrowDown, contentDescription = "Remove")
                            }
                        }
                    }
                    GalaxyButton(
                        text = "+ Add item",
                        variant = GalaxyButtonVariant.Ghost,
                        onClick = {
                            onItemsChange(items + ItemRecord("", 1.0, 0, null))
                        },
                    )
                }
            }
        }
    }
}
