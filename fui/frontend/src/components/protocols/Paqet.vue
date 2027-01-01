<template>
  <v-card>
    <v-card-subtitle>{{ $t('fui.paqet.title') }}</v-card-subtitle>
    <v-row>
      <v-col
        cols="12"
        md="8"
      >
        <v-text-field
          v-model="data.key"
          :label="$t('fui.paqet.key')"
          hide-details
          append-inner-icon="mdi-refresh"
          @click:append-inner="data.key = RandomUtil.randomSeq(32)"
        />
      </v-col>
      <v-col
        cols="12"
        sm="6"
        md="4"
      >
        <v-select
          v-model="kcpMode"
          hide-details
          :label="$t('fui.paqet.kcpMode')"
          :items="['fast', 'fast2', 'fast3', 'normal']"
        />
      </v-col>
      <v-col
        cols="6"
        sm="4"
        md="3"
      >
        <v-text-field
          v-model.number="mtu"
          type="number"
          min="576"
          max="1500"
          :label="$t('fui.paqet.mtu')"
          hide-details
        />
      </v-col>
      <v-col
        cols="6"
        sm="4"
        md="3"
      >
        <v-text-field
          v-model.number="conn"
          type="number"
          min="1"
          max="64"
          :label="$t('fui.paqet.conn')"
          hide-details
        />
      </v-col>
      <v-col
        cols="12"
        sm="4"
        md="3"
      >
        <v-text-field
          v-model="localFlagsText"
          :label="$t('fui.paqet.localFlags')"
          placeholder="PA"
          hide-details
        />
      </v-col>
      <v-col
        cols="12"
        sm="4"
        md="3"
      >
        <v-text-field
          v-model="iface"
          :label="$t('fui.paqet.iface')"
          :placeholder="$t('fui.paqet.autoDetect')"
          hide-details
        />
      </v-col>
      <v-col
        cols="12"
        sm="4"
        md="4"
      >
        <v-text-field
          v-model="localIp"
          :label="$t('fui.paqet.localIp')"
          :placeholder="$t('fui.paqet.autoDetect')"
          hide-details
        />
      </v-col>
      <v-col
        cols="12"
        sm="4"
        md="4"
      >
        <v-text-field
          v-model="routerMac"
          :label="$t('fui.paqet.routerMac')"
          :placeholder="$t('fui.paqet.autoDetect')"
          hide-details
        />
      </v-col>
      <v-col
        cols="12"
        sm="6"
        md="4"
      >
        <v-switch
          v-model="manageFirewall"
          color="primary"
          :label="$t('fui.paqet.manageFirewall')"
          hide-details
        />
      </v-col>
      <v-col
        cols="12"
        sm="6"
        md="4"
      >
        <v-switch
          v-model="forwardOnly"
          color="primary"
          :label="$t('fui.paqet.forwardOnly')"
          hide-details
        />
      </v-col>
      <v-col
        cols="12"
        sm="6"
        md="4"
      >
        <v-text-field
          v-model="clientAddr"
          :label="$t('fui.paqet.clientAddr')"
          placeholder="127.0.0.1:1080"
          hide-details
        />
      </v-col>
      <v-col
        cols="6"
        sm="3"
        md="4"
      >
        <v-text-field
          v-model="clientUser"
          :label="$t('fui.paqet.clientUser')"
          hide-details
        />
      </v-col>
      <v-col
        cols="6"
        sm="3"
        md="4"
      >
        <v-text-field
          v-model="clientPass"
          :label="$t('fui.paqet.clientPass')"
          hide-details
        />
      </v-col>
    </v-row>
    <v-row>
      <v-col cols="12">
        <v-expansion-panels variant="accordion">
          <v-expansion-panel>
            <v-expansion-panel-title>
              {{ $t('fui.paqet.clientYamlTitle') }}
            </v-expansion-panel-title>
            <v-expansion-panel-text>
              <div class="d-flex justify-end mb-2">
                <v-btn
                  size="small"
                  variant="tonal"
                  color="primary"
                  prepend-icon="mdi-content-copy"
                  @click="copyYaml"
                >
                  {{ copied ? $t('fui.paqet.copied') : $t('fui.paqet.copy') }}
                </v-btn>
              </div>
              <pre
                dir="ltr"
                style="text-align:left; font-size:12px; overflow-x:auto; padding:10px; border-radius:6px; background:rgba(128,128,128,0.12);"
              >{{ clientYaml }}</pre>
            </v-expansion-panel-text>
          </v-expansion-panel>
        </v-expansion-panels>
      </v-col>
    </v-row>
    <v-row>
      <v-col cols="12">
        <div class="fui-help">
          {{ $t('fui.paqet.help') }}
        </div>
      </v-col>
    </v-row>
  </v-card>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import RandomUtil from '@/plugins/randomUtil'
import type { Inbound, Paqet } from '@/types/inbounds'

const props = defineProps<{ data: Inbound }>()
const data = computed(() => props.data as unknown as Paqet)
const copied = ref(false)

onMounted(() => {
  if (!data.value.key) data.value.key = RandomUtil.randomSeq(32)
})

const kcpMode = computed({
  get: () => data.value.kcp_mode || 'fast',
  set: (v: string) => {
    if (v && v !== 'fast') data.value.kcp_mode = v as 'fast' | 'fast2' | 'fast3' | 'normal'
    else delete data.value.kcp_mode
  },
})

const mtu = computed({
  get: () => data.value.mtu ?? 1350,
  set: (v: number) => {
    const n = Math.floor(Number(v) || 1350)
    if (n > 0) data.value.mtu = n
    else delete data.value.mtu
  },
})

const conn = computed({
  get: () => data.value.conn ?? 1,
  set: (v: number) => {
    const n = Math.max(1, Math.min(64, Math.floor(Number(v) || 1)))
    data.value.conn = n
  },
})

const localFlagsText = computed({
  get: () => (data.value.local_flags || ['PA']).join(', '),
  set: (v: string) => {
    const items = v.split(/[,\s]+/).map(s => s.trim().toUpperCase()).filter(Boolean)
    if (items.length > 0 && !(items.length === 1 && items[0] === 'PA')) data.value.local_flags = items
    else delete data.value.local_flags
  },
})

const iface = computed({
  get: () => data.value.interface || '',
  set: (v: string) => {
    const t = v.trim()
    if (t) data.value.interface = t
    else delete data.value.interface
  },
})

const clientAddr = computed({
  get: () => data.value.client_addr || '',
  set: (v: string) => {
    const t = v.trim()
    if (t) data.value.client_addr = t
    else delete data.value.client_addr
  },
})

const clientUser = computed({
  get: () => data.value.client_user || '',
  set: (v: string) => {
    const t = v.trim()
    if (t) data.value.client_user = t
    else delete data.value.client_user
  },
})

const clientPass = computed({
  get: () => data.value.client_pass || '',
  set: (v: string) => {
    const t = v.trim()
    if (t) data.value.client_pass = t
    else delete data.value.client_pass
  },
})

const localIp = computed({
  get: () => data.value.local_ip || '',
  set: (v: string) => {
    const t = v.trim()
    if (t) data.value.local_ip = t
    else delete data.value.local_ip
  },
})

const routerMac = computed({
  get: () => data.value.router_mac || '',
  set: (v: string) => {
    const t = v.trim()
    if (t) data.value.router_mac = t
    else delete data.value.router_mac
  },
})

const manageFirewall = computed({
  get: () => data.value.manage_firewall !== false,
  set: (v: boolean) => {
    data.value.manage_firewall = v
  },
})

const forwardOnly = computed({
  get: () => !!data.value.forward_only,
  set: (v: boolean) => {
    if (v) data.value.forward_only = true
    else delete data.value.forward_only
  },
})

const clientYaml = computed(() => {
  const host = typeof window !== 'undefined' ? window.location.hostname : 'YOUR_SERVER_IP'
  const port = data.value.listen_port || 9999
  const mode = data.value.kcp_mode || 'fast'
  const m = data.value.mtu ?? 1350
  const c = data.value.conn ?? 1
  const key = data.value.key || 'CHANGE_ME'
  return [
    '# paqet client / Iran relay config (https://github.com/hanselime/paqet)',
    'role: "client"',
    'log:',
    '  level: "info"',
    'socks5:',
    '  - listen: "127.0.0.1:1080"',
    'forward:',
    '  - listen: "0.0.0.0:443"',
    '    target: "127.0.0.1:443"',
    '    protocol: "tcp"',
    'network:',
    '  interface: "eth0"            # Iran server / PC network interface',
    '  ipv4:',
    '    addr: "YOUR_LOCAL_IP:0"',
    '    router_mac: "YOUR_GW_MAC"',
    '  tcp:',
    '    local_flag: ["PA"]',
    '    remote_flag: ["PA"]',
    'server:',
    `  addr: "${host}:${port}"`,
    'transport:',
    '  protocol: "kcp"',
    `  conn: ${c}`,
    `  key: "${key}"`,
    '  kcp:',
    `    mode: "${mode}"`,
    `    mtu: ${m}`,
  ].join('\n')
})

async function copyYaml() {
  try {
    await navigator.clipboard.writeText(clientYaml.value)
    copied.value = true
    setTimeout(() => { copied.value = false }, 2000)
  } catch {
    // clipboard unavailable on plain HTTP; user can select from pre block
  }
}
</script>
