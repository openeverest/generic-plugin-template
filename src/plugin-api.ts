import type { PluginApi } from '@openeverest/plugin-sdk';

// Host-provided values, captured once in register(api) so any module can use them.
export let pluginFetch: PluginApi['fetch'];
export let cssNonce: PluginApi['cssNonce'];
// The OpenEverest cluster the plugin is served for, for host APIs that take one
// (such as /v1/clusters/{cluster}/events).
export let clusterName = 'main';

export function initPluginApi(api: PluginApi): void {
  pluginFetch = api.fetch.bind(api);
  cssNonce = api.cssNonce;
  // basePath is /v1/clusters/{cluster}/plugins/{pluginName}.
  const match = /^\/v1\/clusters\/([^/]+)\//.exec(api.basePath ?? '');
  if (match) {
    clusterName = decodeURIComponent(match[1]);
  }
}

// Goes through api.fetch() so the host proxy validates the session and
// forwards a delegated user token to the plugin backend in the
// OpenEverest-Delegated-Token header.
export async function apiFetch<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await pluginFetch(`/api${path}`, init);
  if (!res.ok) {
    const text = await res.text().catch(() => '');
    throw new Error(text || `HTTP ${res.status}`);
  }
  return res.json();
}
