<template>
  <v-card>
    <v-card-subtitle>{{ $t('fui.gfk.title') }}</v-card-subtitle>
    <v-row>
      <v-col
        cols="12"
        md="8"
      >
        <v-text-field
          v-model="data.key"
          :label="$t('fui.gfk.key')"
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
          v-model="transport"
          hide-details
          :label="$t('fui.gfk.transport')"
          :items="['kcp', 'quic']"
        />
      </v-col>
      <v-col
        cols="6"
        sm="4"
        md="3"
      >
        <v-text-field
          v-model.number="portSpan"
          type="number"
          min="1"
          max="64"
          :label="$t('fui.gfk.portSpan')"
          hide-details
        />
      </v-col>
      <v-col
        cols="6"
        sm="4"
        md="3"
      >
        <v-select
          v-model="seqMode"
          hide-details
          :label="$t('fui.gfk.seqMode')"
          :items="['random', 'fixed', 'realistic']"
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
          :label="$t('fui.gfk.mtu')"
          hide-details
        />
      </v-col>
      <v-col
        cols="6"
        sm="4"
        md="3"
      >
        <v-text-field
          v-model="backendIp"
          :label="$t('fui.gfk.backendIp')"
          placeholder="127.0.0.1"
          hide-details
        />
      </v-col>
      <v-col
        cols="12"
        sm="6"
        md="4"
      >
        <v-text-field
          v-model="iface"
          :label="$t('fui.gfk.iface')"
          :placeholder="$t('fui.gfk.autoDetect')"
          hide-details
        />
      </v-col>
      <v-col
        cols="12"
        sm="6"
        md="4"
      >
        <v-text-field
          v-model="allowedPortsText"
          :label="$t('fui.gfk.allowedPorts')"
          placeholder="443, 8443"
          hide-details
        />
      </v-col>
      <v-col
        cols="12"
        sm="6"
        md="4"
      >
        <v-switch
          v-model="allowSocks5"
          color="primary"
          :label="$t('fui.gfk.allowSocks5')"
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
          :label="$t('fui.gfk.manageFirewall')"
          hide-details
        />
      </v-col>
    </v-row>
    <v-row>
      <v-col cols="12">
        <v-expansion-panels variant="accordion">
          <v-expansion-panel>
            <v-expansion-panel-title>
              {{ $t('fui.gfk.clientYamlTitle') }}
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
                  {{ copied ? $t('fui.gfk.copied') : $t('fui.gfk.copy') }}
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
          {{ $t('fui.gfk.help') }}
        </div>
      </v-col>
    </v-row>
  </v-card>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import RandomUtil from '@/plugins/randomUtil'
import type { Inbound, GFK } from '@/types/inbounds'

const props = defineProps<{ data: Inbound }>()
const data = computed(() => props.data as unknown as GFK)
const copied = ref(false)

onMounted(() => {
  if (!data.value.key) data.value.key = RandomUtil.randomSeq(32)
})

const transport = computed({
  get: () => data.value.transport || 'kcp',
  set: (v: string) => {
    if (v && v !== 'kcp') data.value.transport = v as 'kcp' | 'quic'
    else delete data.value.transport
  },
})

const portSpan = computed({
  get: () => data.value.server_port_span ?? 8,
  set: (v: number) => {
    const n = Math.max(1, Math.min(64, Math.floor(Number(v) || 8)))
    data.value.server_port_span = n
  },
})

const seqMode = computed({
  get: () => data.value.seq_mode || 'random',
  set: (v: string) => {
    data.value.seq_mode = v as 'random' | 'fixed' | 'realistic'
  },
})

const mtu = computed({
  get: () => data.value.mtu ?? 1400,
  set: (v: number) => {
    const n = Math.floor(Number(v) || 1400)
    if (n > 0) data.value.mtu = n
    else delete data.value.mtu
  },
})

const backendIp = computed({
  get: () => data.value.backend_ip || '',
  set: (v: string) => {
    const t = v.trim()
    if (t && t !== '127.0.0.1') data.value.backend_ip = t
    else delete data.value.backend_ip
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

const allowedPortsText = computed({
  get: () => (data.value.allowed_ports || []).join(', '),
  set: (v: string) => {
    const ports = v
      .split(/[,\s]+/)
      .map(s => Number(s.trim()))
      .filter(n => Number.isInteger(n) && n >= 1 && n <= 65535)
    if (ports.length > 0) data.value.allowed_ports = ports
    else delete data.value.allowed_ports
  },
})

const allowSocks5 = computed({
  get: () => data.value.allow_socks5 !== false,
  set: (v: boolean) => {
    data.value.allow_socks5 = v
  },
})

const manageFirewall = computed({
  get: () => data.value.manage_firewall !== false,
  set: (v: boolean) => {
    data.value.manage_firewall = v
  },
})

const clientYaml = computed(() => {
  const host = typeof window !== 'undefined' ? window.location.hostname : 'YOUR_SERVER_IP'
  const port = data.value.listen_port || 45000
  const span = data.value.server_port_span ?? 8
  const tr = data.value.transport || 'kcp'
  const sm = data.value.seq_mode || 'random'
  const m = data.value.mtu ?? 1400
  const key = data.value.key || 'CHANGE_ME'
  return [
    '# gfk client / Iran relay config (https://github.com/GFW-knocker/gfw_resist_tcp_proxy)',
    'mode: client',
    `transport: ${tr}`,
    'carrier:',
    `  vps_ip: "${host}"`,
    `  server_port: ${port}`,
    `  server_port_span: ${span}`,
    '  client_port: 40000',
    '  client_port_span: 8',
    '  interface: ""',
    `  mtu: ${m}`,
    '  tcp_flags: [ack, psh]',
    `  seq_mode: ${sm}`,
    'firewall:',
    '  manage: yes',
    'auth:',
    `  key: "${key}"`,
    'client:',
    '  socks5_listen: "127.0.0.1:1080"',
    '  forwards:',
    '    - proto: tcp',
    '      listen: "0.0.0.0:443"',
    '      target_port: 443',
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
