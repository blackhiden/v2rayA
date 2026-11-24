<script setup lang="ts">
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import { putBulkAddExclusions } from "@/api";
import { errorText } from "@/api/errors";
import { useNotify } from "@/composables";
import type { BulkAddExclusionOptions } from "@/api/types";

defineOptions({ name: "BulkAddExclusionsDialog" });
const emit = defineEmits<{ close: [saved?: boolean] }>();
const props = withDefaults(
  defineProps<{
    protocols?: string[];
    transports?: string[];
    excludedProtocols?: string[];
    excludedTransports?: string[];
    alwaysExcluded?: BulkAddExclusionOptions["alwaysExcluded"];
  }>(),
  {
    protocols: () => [],
    transports: () => [],
    excludedProtocols: () => [],
    excludedTransports: () => [],
    alwaysExcluded: () => ({ protocols: [], transports: [], policies: [] }),
  },
);
const { t } = useI18n();
const notify = useNotify();
const saving = ref(false);

const lockedProtocols = computed(() => props.alwaysExcluded.protocols ?? []);
const lockedTransports = computed(() => props.alwaysExcluded.transports ?? []);
const policies = computed(() => props.alwaysExcluded.policies ?? []);
const protocolItems = computed(() =>
  props.protocols.filter((value) => !lockedProtocols.value.includes(value)),
);
const transportItems = computed(() =>
  props.transports.filter((value) => !lockedTransports.value.includes(value)),
);
// A locked value may arrive from an older service; it is never written back.
const protocols = ref(
  [...new Set(props.excludedProtocols)].filter((value) =>
    protocolItems.value.includes(value),
  ),
);
const transports = ref(
  [...new Set(props.excludedTransports)].filter((value) =>
    transportItems.value.includes(value),
  ),
);

function optionLabel(kind: "protocol" | "transport", value: string) {
  return t(`bulkAddExclusions.${kind}.${value}`);
}
function alwaysLabel(value: string) {
  return t(`bulkAddExclusions.always.${value}`);
}
function alwaysAriaLabel(value: string) {
  return `${alwaysLabel(value)} (${t("bulkAddExclusions.alwaysExcluded")})`;
}

async function save() {
  if (saving.value) return;
  saving.value = true;
  try {
    await putBulkAddExclusions({
      bulkAddExcludedProtocols: [...protocols.value],
      bulkAddExcludedTransports: [...transports.value],
    });
    emit("close", true);
  } catch (err) {
    notify.warning(errorText(err));
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <v-card tag="form" rounded="xl" @submit.prevent="save">
    <v-card-item class="px-6 pt-6 pb-2">
      <v-card-title class="md3-headline-small pa-0">
        {{ t("bulkAddExclusions.title") }}
      </v-card-title>
    </v-card-item>
    <v-card-text class="px-6">
      <p class="md3-body-medium mb-4">{{ t("bulkAddExclusions.hint") }}</p>
      <v-sheet color="surface-container-low" rounded="lg" class="pa-4 mb-3">
        <h2 class="md3-title-small mb-2">
          {{ t("bulkAddExclusions.protocols") }}
        </h2>
        <v-row density="compact">
          <v-col v-for="value in protocolItems" :key="value" cols="12" sm="6">
            <v-checkbox-btn
              v-model="protocols"
              :value="value"
              :label="optionLabel('protocol', value)"
              :aria-label="optionLabel('protocol', value)"
              :disabled="saving"
              hide-details
            />
          </v-col>
        </v-row>
      </v-sheet>
      <v-sheet color="surface-container-low" rounded="lg" class="pa-4 mb-3">
        <h2 class="md3-title-small mb-2">
          {{ t("bulkAddExclusions.transports") }}
        </h2>
        <v-row density="compact">
          <v-col v-for="value in transportItems" :key="value" cols="12" sm="6">
            <v-checkbox-btn
              v-model="transports"
              :value="value"
              :label="optionLabel('transport', value)"
              :aria-label="optionLabel('transport', value)"
              :disabled="saving"
              hide-details
            />
          </v-col>
        </v-row>
      </v-sheet>
      <v-sheet color="surface-container-low" rounded="lg" class="pa-4">
        <h2 class="md3-title-small mb-1">
          {{ t("bulkAddExclusions.alwaysExcluded") }}
        </h2>
        <p class="md3-body-small text-on-surface-variant mt-0 mb-3">
          {{ t("bulkAddExclusions.alwaysNote") }}
        </p>
        <v-row density="compact">
          <v-col
            v-for="value in lockedProtocols"
            :key="`protocol-${value}`"
            cols="12"
            sm="6"
          >
            <v-checkbox-btn
              :model-value="true"
              :label="alwaysLabel(value)"
              :aria-label="alwaysAriaLabel(value)"
              disabled
              hide-details
            />
          </v-col>
          <v-col
            v-for="value in lockedTransports"
            :key="`transport-${value}`"
            cols="12"
            sm="6"
          >
            <v-checkbox-btn
              :model-value="true"
              :label="alwaysLabel(value)"
              :aria-label="alwaysAriaLabel(value)"
              disabled
              hide-details
            />
          </v-col>
          <v-col
            v-for="policy in policies"
            :key="`policy-${policy.value}`"
            cols="12"
            sm="6"
          >
            <v-checkbox-btn
              :model-value="true"
              :label="alwaysLabel(policy.value)"
              :aria-label="alwaysAriaLabel(policy.value)"
              :title="policy.reason"
              disabled
              hide-details
            />
          </v-col>
        </v-row>
      </v-sheet>
    </v-card-text>
    <v-card-actions class="px-6 pb-4">
      <v-spacer />
      <v-btn
        variant="text"
        type="button"
        :disabled="saving"
        @click="emit('close')"
      >
        {{ t("operations.cancel") }}
      </v-btn>
      <v-btn variant="flat" color="primary" type="submit" :loading="saving">
        {{ t("operations.save") }}
      </v-btn>
    </v-card-actions>
  </v-card>
</template>
