// @vitest-environment happy-dom
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { flushPromises } from "@vue/test-utils";
import type {
  SettingResponse,
  TouchServer,
  TouchSubscription,
} from "@/api/types";
import { closeAllNotices } from "@/composables/useNotify";
import { useAppStore } from "@/stores/app";
import { mountWithApp } from "@/test/mount";
import { isNodeExcluded, transportOf } from "@/views/nodes/model";

const api = vi.hoisted(() => ({
  getSetting: vi.fn(),
  getOutbounds: vi.fn(),
  getTouch: vi.fn(),
  putOutboundConnections: vi.fn(),
}));
vi.mock("@/api", () => api);

import BulkAddByLatency from "./BulkAddByLatency.vue";

const subscriptions: TouchSubscription[] = ["a", "b"].map((name, id) => ({
  id: id + 1,
  _type: "subscription",
  host: `${name}.example`,
  address: `https://${name}.example`,
  status: "",
  info: "",
  autoSelect: false,
  servers: [],
}));

const row = (values: Partial<TouchServer>): TouchServer => ({
  id: 1,
  _type: "server",
  name: "Node",
  address: "node.example:443",
  net: "vmess",
  pingLatency: "20ms",
  protocol: "vmess",
  ...values,
});

function setting(
  protocols: string[] = [],
  transports: string[] = [],
  options?: SettingResponse["bulkAddExclusionOptions"],
): SettingResponse {
  return {
    setting: {
      transparent: "close",
      transparentType: "tproxy",
      pacMode: "whitelist",
      logLevel: "info",
      bulkAddExcludedProtocols: protocols,
      bulkAddExcludedTransports: transports,
    },
    localGFWListVersion: "",
    localGeositeVersion: "",
    bulkAddExclusionOptions: options ?? {
      protocols: [],
      transports: [],
      alwaysExcluded: { protocols: [], transports: [], policies: [] },
    },
  };
}

const emptyTouch = {
  touch: { servers: [], subscriptions: [], connectedServer: [] },
  running: true,
  networkPaused: false,
};

let wrapper: ReturnType<typeof mountWithApp>;
beforeEach(() => {
  closeAllNotices();
  vi.clearAllMocks();
  api.getSetting.mockResolvedValue(setting());
  api.getOutbounds.mockResolvedValue({ outbounds: ["proxy"] });
  api.getTouch.mockResolvedValue(emptyTouch);
  api.putOutboundConnections.mockResolvedValue(emptyTouch);
});
afterEach(() => {
  wrapper?.unmount();
  closeAllNotices();
});

async function mountDialog(
  props: Record<string, unknown>,
  connected: unknown[] = [],
) {
  wrapper = mountWithApp(BulkAddByLatency, { props });
  const store = useAppStore();
  store.outboundName = "proxy";
  store.outbounds = ["proxy"];
  store.connectedServer = connected as never;
  await flushPromises();
  return wrapper;
}

function confirmButton() {
  return wrapper
    .findAll("button")
    .find((button) => button.text().startsWith("Add"))!;
}

describe("bulk add by latency exclusions", () => {
  test("scopes candidates to local or one subscription and never mutates rows", async () => {
    const rows = [
      row({ id: 1, name: "Local OK", transport: "ws" }),
      row({
        id: 2,
        name: "Local Excluded",
        transport: "httpupgrade",
        pingLatency: "10ms",
      }),
      row({
        id: 1,
        _type: "subscriptionServer",
        sub: 0,
        name: "Sub A OK",
        protocol: "vless",
        transport: "ws",
        pingLatency: "30ms",
      }),
      row({
        id: 2,
        _type: "subscriptionServer",
        sub: 0,
        name: "Sub A Excluded",
        protocol: "vless",
        transport: "httpupgrade",
        pingLatency: "5ms",
      }),
      row({
        id: 1,
        _type: "subscriptionServer",
        sub: 1,
        name: "Sub B OK",
        protocol: "trojan",
        transport: "ws",
        pingLatency: "40ms",
      }),
    ];
    const before = JSON.stringify(rows);
    api.getSetting.mockResolvedValueOnce(setting([], ["httpupgrade"]));
    await mountDialog({ source: "local", rows, subscriptions });
    expect(api.getSetting).toHaveBeenCalledOnce();
    expect(wrapper.text()).toContain("Local OK");
    expect(wrapper.text()).not.toContain("Local Excluded");
    expect(wrapper.text()).not.toContain("Sub A OK");
    expect(wrapper.text()).not.toContain("Sub B OK");

    await wrapper.setProps({ source: subscriptions[0].address });
    expect(wrapper.text()).toContain("Sub A OK");
    expect(wrapper.text()).not.toContain("Sub A Excluded");
    expect(wrapper.text()).not.toContain("Local OK");
    expect(wrapper.text()).not.toContain("Sub B OK");
    expect(JSON.stringify(rows)).toBe(before);
  });

  test("preserves every existing subscription while excluding a candidate", async () => {
    const rows = [
      row({
        id: 1,
        _type: "subscriptionServer",
        sub: 1,
        name: "Sub B Fast",
        protocol: "trojan",
        transport: "ws",
        pingLatency: "20ms",
      }),
      row({
        id: 2,
        _type: "subscriptionServer",
        sub: 1,
        name: "Sub B Excluded",
        protocol: "vmess",
        transport: "ws",
        pingLatency: "10ms",
      }),
    ];
    api.getSetting.mockResolvedValueOnce(setting(["vmess"]));
    await mountDialog(
      { source: subscriptions[1].address, rows, subscriptions },
      [
        { id: 1, _type: "server", outbound: "proxy" },
        { id: 1, _type: "subscriptionServer", sub: 0, outbound: "proxy" },
        { id: 3, _type: "subscriptionServer", sub: 1, outbound: "proxy" },
      ],
    );
    expect(wrapper.text()).toContain("Sub B Fast");
    expect(wrapper.text()).not.toContain("Sub B Excluded");
    await confirmButton().trigger("click");
    await flushPromises();
    expect(api.putOutboundConnections).toHaveBeenCalledExactlyOnceWith({
      outbound: "proxy",
      touches: [
        { id: 1, _type: "server", sub: 0, outbound: "proxy" },
        { id: 1, _type: "subscriptionServer", sub: 0, outbound: "proxy" },
        { id: 3, _type: "subscriptionServer", sub: 1, outbound: "proxy" },
        { id: 1, _type: "subscriptionServer", sub: 1, outbound: "proxy" },
      ],
    });
  });

  test("keeps the latency threshold and disableReason guard", async () => {
    const rows = [
      row({ id: 1, name: "Fast", transport: "ws", pingLatency: "20ms" }),
      row({ id: 2, name: "Slow", transport: "ws", pingLatency: "900ms" }),
      row({
        id: 3,
        name: "Disabled",
        transport: "ws",
        pingLatency: "10ms",
        disableReason: "unsafe",
      }),
    ];
    await mountDialog({ source: "local", rows, subscriptions });
    expect(wrapper.text()).toContain("Fast");
    expect(wrapper.text()).not.toContain("Slow");
    expect(wrapper.text()).not.toContain("Disabled");
    await wrapper.get('input[type="number"]').setValue("10");
    expect(wrapper.text()).toContain("No nodes found with latency");
    expect(wrapper.text()).not.toContain("Fast");
  });

  test("falls back to the transport inside net on older services", async () => {
    const legacy = row({
      id: 1,
      name: "Legacy",
      protocol: "vless",
      net: "vless(httpupgrade+tls)",
      pingLatency: "20ms",
    });
    delete legacy.transport;
    expect(transportOf(legacy)).toBe("httpupgrade");
    expect(
      isNodeExcluded(legacy, {
        bulkAddExcludedTransports: ["HTTPUPGRADE"],
      }),
    ).toBe(true);
    api.getSetting.mockResolvedValueOnce(setting([], ["httpupgrade"]));
    await mountDialog({ source: "local", rows: [legacy], subscriptions });
    expect(wrapper.text()).not.toContain("Legacy");
    expect(wrapper.text()).toContain("No nodes found with latency");
  });

  test("summarizes active exclusions and locked always-excluded entries", async () => {
    api.getSetting.mockResolvedValueOnce(
      setting(["vmess"], ["httpupgrade"], {
        protocols: [],
        transports: ["xhttp", "httpupgrade"],
        alwaysExcluded: {
          protocols: [],
          transports: ["xhttp"],
          policies: [
            {
              value: "insecure-vmess-vless",
              reason: "insecure combinations are always excluded",
            },
          ],
        },
      }),
    );
    await mountDialog({ source: "local", rows: [], subscriptions });
    expect(wrapper.text()).toContain(
      "Excluded from this add: VMess, HTTP Upgrade",
    );
    expect(wrapper.text()).toContain(
      "Always excluded: XHTTP, Insecure VMess/VLESS",
    );
  });
});
