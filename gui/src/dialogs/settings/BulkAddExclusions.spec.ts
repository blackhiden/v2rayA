// @vitest-environment happy-dom
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import {
  enableAutoUnmount,
  flushPromises,
  type VueWrapper,
} from "@vue/test-utils";
import { closeAllNotices, noticeState } from "@/composables/useNotify";
import en from "@/locales/en";
import { mountWithApp } from "@/test/mount";

const api = vi.hoisted(() => ({ putBulkAddExclusions: vi.fn() }));
vi.mock("@/api", () => api);

import BulkAddExclusions from "./BulkAddExclusions.vue";

enableAutoUnmount(afterEach);

const props = {
  protocols: ["vmess", "vless"],
  transports: ["tcp", "xhttp", "httpupgrade"],
  excludedProtocols: ["vmess"],
  excludedTransports: ["xhttp"],
  alwaysExcluded: {
    protocols: [],
    transports: ["xhttp"],
    policies: [
      {
        value: "insecure-vmess-vless",
        reason: "TLS enabled with encryption none or false is not allowed",
      },
    ],
  },
};

function boxes(w: VueWrapper) {
  return w.findAll<HTMLInputElement>('input[type="checkbox"]');
}
function box(w: VueWrapper, label: string) {
  const found = boxes(w).find(
    (input) => input.attributes("aria-label") === label,
  );
  expect(found, label).toBeDefined();
  return found!;
}
function button(w: VueWrapper, text: string) {
  return w.findAll("button").find((b) => b.text() === text)!;
}

describe("the bulk add exclusions dialog", () => {
  beforeEach(() => {
    closeAllNotices();
    api.putBulkAddExclusions.mockReset().mockResolvedValue({});
  });
  afterEach(() => closeAllNotices());

  test("reflects stored choices and locks the always-excluded entries", async () => {
    const w = mountWithApp(BulkAddExclusions, { props });
    await flushPromises();
    const labels = en.bulkAddExclusions;
    expect(box(w, labels.protocol.vmess).element.checked).toBe(true);
    expect(box(w, labels.protocol.vless).element.checked).toBe(false);
    expect(box(w, labels.transport.httpupgrade).element.checked).toBe(false);
    // xhttp is locked, so it has no selectable checkbox
    expect(
      boxes(w).some(
        (input) => input.attributes("aria-label") === labels.transport.xhttp,
      ),
    ).toBe(false);
    const locked = box(w, `${labels.always.xhttp} (${labels.alwaysExcluded})`);
    expect(locked.element.checked).toBe(true);
    expect(locked.attributes("disabled")).toBeDefined();
    const policy = box(
      w,
      `${labels.always["insecure-vmess-vless"]} (${labels.alwaysExcluded})`,
    );
    expect(policy.element.checked).toBe(true);
    expect(policy.attributes("disabled")).toBeDefined();
    expect(w.text()).toContain(labels.alwaysNote);
    for (const input of boxes(w)) {
      expect(input.attributes("aria-label")).toBeTruthy();
    }
  });

  test("saves only the two editable arrays and omits locked values", async () => {
    const w = mountWithApp(BulkAddExclusions, { props });
    await flushPromises();
    const labels = en.bulkAddExclusions;
    await box(w, labels.protocol.vmess).setValue(false);
    await box(w, labels.transport.httpupgrade).setValue(true);
    await w.get("form").trigger("submit");
    await flushPromises();
    expect(api.putBulkAddExclusions).toHaveBeenCalledExactlyOnceWith({
      bulkAddExcludedProtocols: [],
      bulkAddExcludedTransports: ["httpupgrade"],
    });
    expect(w.emitted("close")).toEqual([[true]]);
  });

  test("cancel sends nothing and discards the edits", async () => {
    const w = mountWithApp(BulkAddExclusions, { props });
    await flushPromises();
    await box(w, en.bulkAddExclusions.transport.httpupgrade).setValue(true);
    await button(w, en.operations.cancel).trigger("click");
    await flushPromises();
    expect(api.putBulkAddExclusions).not.toHaveBeenCalled();
    expect(w.emitted("close")).toEqual([[]]);
  });

  test("reports a failed save and keeps the dialog open", async () => {
    api.putBulkAddExclusions.mockRejectedValueOnce(
      new Error("exclusions refused"),
    );
    const w = mountWithApp(BulkAddExclusions, { props });
    await flushPromises();
    await w.get("form").trigger("submit");
    await flushPromises();
    expect(noticeState.current?.kind).toBe("warning");
    expect(noticeState.current?.text).toContain("exclusions refused");
    expect(w.emitted("close")).toBeUndefined();
  });
});
