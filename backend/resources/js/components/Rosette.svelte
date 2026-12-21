<script lang="ts">
    // The banknote rosette: concentric rotated ellipses in currentColor.
    // Size, colour and opacity come from the wrapper; `stroke` is thinner where
    // the figure is drawn large.
    let { stroke = 0.8 }: { stroke?: number } = $props();
</script>

<svg viewBox="-100 -100 200 200" width="100%" height="100%" aria-hidden="true">
    <g fill="none" stroke="currentColor" stroke-width={stroke}>
        {#each { length: 12 } as _, i}<ellipse rx="90" ry="34" transform="rotate({i * 15})" />{/each}
        {#each { length: 6 } as _, i}<ellipse rx="60" ry="22" transform="rotate({7 + i * 30})" />{/each}
        <circle r="96" />
        <circle r="99" />
    </g>
</svg>
