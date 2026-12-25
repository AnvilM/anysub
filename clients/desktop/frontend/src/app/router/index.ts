import { createRouter, createWebHashHistory } from "vue-router";

export const router = createRouter({
  // The assets are embedded, so there is no server to answer deep links.
  history: createWebHashHistory(),
  routes: [],
});
