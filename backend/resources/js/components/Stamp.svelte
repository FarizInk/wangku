<script lang="ts">
    // The page's one rubber stamp: a word, a figure and a date, inked at an
    // angle. Decorative over the sheet, so pointer events pass through.
    let { word, figure, date }: { word: string; figure: string; date: string } = $props();
</script>

<div class="stamp" role="img" aria-label="{word} {figure}, {date}">
    <span aria-hidden="true">{word}</span>
    <strong class="figures" aria-hidden="true">{figure}</strong>
    <span aria-hidden="true">{date}</span>
</div>

<style>
    .stamp {
        display: inline-grid;
        justify-items: center;
        gap: 4px;
        padding: 8px 16px;
        border: 2.5px solid var(--w-stamp);
        border-radius: 4px;
        outline: 1px solid var(--w-stamp);
        outline-offset: 3px;
        color: var(--w-stamp);
        opacity: var(--w-stamp-opacity);
        mix-blend-mode: var(--w-stamp-blend);
        transform: rotate(-5deg);
        pointer-events: none;
        user-select: none;
    }

    span {
        font-size: 13px;
        font-weight: 800;
        font-stretch: 80%;
        line-height: 16px;
        letter-spacing: 0.16em;
        text-transform: uppercase;
    }

    strong {
        font-size: 20px;
        line-height: 24px;
        letter-spacing: 0.04em;
    }
</style>
