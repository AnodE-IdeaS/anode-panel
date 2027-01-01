<template>
  <v-card>
    <v-card-subtitle>{{ $t('fui.ssh.title') }}</v-card-subtitle>
    <v-row>
      <v-col
        cols="12"
        sm="6"
        md="6"
      >
        <v-text-field
          v-model="serverVersion"
          :label="$t('fui.ssh.serverVersion')"
          placeholder="SSH-2.0-OpenSSH_9.6"
          hide-details
        />
      </v-col>
      <v-col
        cols="12"
        sm="6"
        md="6"
      >
        <v-switch
          v-model="clientUot"
          color="primary"
          :label="$t('fui.ssh.clientUot')"
          hide-details
        />
      </v-col>
      <v-col cols="12">
        <v-textarea
          v-model="hostKey"
          :label="$t('fui.ssh.hostKey')"
          :placeholder="$t('fui.ssh.hostKeyPlaceholder')"
          rows="3"
          auto-grow
          hide-details
        />
      </v-col>
    </v-row>
    <v-row>
      <v-col cols="12">
        <div class="fui-help">
          {{ $t('fui.ssh.help') }}
        </div>
      </v-col>
    </v-row>
  </v-card>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { Inbound, SSH } from '@/types/inbounds'

const props = defineProps<{ data: Inbound }>()
const data = computed(() => props.data as unknown as SSH)

const serverVersion = computed({
  get: () => data.value.server_version || '',
  set: (v: string) => {
    const t = v.trim()
    if (t) data.value.server_version = t
    else delete data.value.server_version
  },
})

const hostKey = computed({
  get: () => data.value.host_key || '',
  set: (v: string) => {
    const t = v.trim()
    if (t) data.value.host_key = t
    else delete data.value.host_key
  },
})

const clientUot = computed({
  get: () => Boolean(data.value.client_uot),
  set: (v: boolean) => {
    if (v) data.value.client_uot = true
    else delete data.value.client_uot
  },
})
</script>
