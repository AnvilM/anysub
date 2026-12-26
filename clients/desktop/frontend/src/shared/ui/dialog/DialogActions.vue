<template>
  <div class="actions">
    <slot />
  </div>
</template>

<style scoped>
.actions { display:flex; flex-wrap:nowrap; justify-content:flex-end; gap:var(--space-2); }
.actions :deep(.danger) { margin-inline-end:auto; color:var(--error-fg); }
@media (max-width:639px) { .actions { gap:var(--space-1); } }
</style>
