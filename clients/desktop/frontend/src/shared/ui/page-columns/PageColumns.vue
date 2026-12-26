<template>
  <div class="cols">
    <slot />
  </div>
</template>

<style scoped>
/* The container is the page: two columns once it is wide enough. */
.cols { display:grid; gap:var(--space-5); grid-template-columns:minmax(0,1fr); }
.cols :slotted(*) { min-inline-size:0; }
.cols :slotted(h2), .cols :deep(h2) { font-size:var(--text-h3); }
@container (min-width:720px) { .cols { grid-template-columns:repeat(2,minmax(0,1fr)); align-items:start; } }
</style>
