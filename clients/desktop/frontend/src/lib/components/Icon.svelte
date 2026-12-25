<script lang="ts" module>
  const paths = {
    home: "M2 8l6-5 6 5M4 7v6h8V7",
    sources: "M8 2v8M5 7l3 3 3-3M3 13h10",
    builds: "M8 2l6 3-6 3-6-3zM2 8l6 3 6-3M2 11l6 3 6-3",
    scenarios: "M4 2h6l3 3v9H4zM6 8h5M6 11h5",
    logs: "M3 4h10M3 8h10M3 12h7",
    settings: "M2 5h12M2 11h12M6 3v4M10 9v4",
    up: "M4 10l4-4 4 4",
    down: "M4 6l4 4 4-4",
    right: "M6 4l4 4-4 4",
    close: "M4 4l8 8M12 4l-8 8",
    eye: "M1 8s3-5 7-5 7 5 7 5-3 5-7 5-7-5-7-5zM8 6v4M6 8h4",
    eyeOff: "M1 8s3-5 7-5 7 5 7 5-3 5-7 5-7-5-7-5zM3 14L13 2",
    check: "M3 8l3 3 7-7",
    warning: "M8 2l7 12H1zM8 6v4M8 12v.5",
  };
  export type IconName = keyof typeof paths;
</script>

<script lang="ts">
  let { name }: { name: IconName } = $props();
</script>

<svg viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor"
  stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
  <path d={paths[name]} />
</svg>
