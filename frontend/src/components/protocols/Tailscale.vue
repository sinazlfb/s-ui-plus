<template>
  <FormSection icon="tune" title="Tailscale" ltr>

    <template #actions>
      <button
        type="button"
        :aria-label="$t('types.ts.options')"
        class="inline-flex items-center gap-1.5 h-8 px-3 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface hover:border-light-primary dark:hover:border-dark-primary hover:text-light-primary dark:hover:text-dark-primary transition-colors cursor-pointer sui-btn sui-btn-sm"
        @click="menu = true"
      >
        <span class="material-symbols-outlined text-[16px]" aria-hidden="true">tune</span>
        <span class="font-label text-label-sm">{{ $t('types.ts.options') }}</span>
      </button>
    </template>
    <div class="grid grid-cols-12 gap-2">
      <div class="col-span-12 sm:col-span-6">
        <div
          role="switch"
          tabindex="0"
          :aria-checked="!!data.ephemeral"
          :aria-label="$t('types.ts.ephemeral')"
          class="self-end min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="data.ephemeral = !data.ephemeral"
          @keydown.enter.prevent="data.ephemeral = !data.ephemeral"
          @keydown.space.prevent="data.ephemeral = !data.ephemeral"
        >
          <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.ts.ephemeral') }}</span>
          <ToggleSwitch variant="toggle" :model-value="!!data.ephemeral" :label="$t('types.ts.ephemeral')" @update:model-value="data.ephemeral = $event" />
        </div>
      </div>
      <div class="col-span-12 sm:col-span-6">
        <div
          role="switch"
          tabindex="0"
          :aria-checked="!!data.accept_routes"
          :aria-label="$t('types.ts.acceptRoutes')"
          class="self-end min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="data.accept_routes = !data.accept_routes"
          @keydown.enter.prevent="data.accept_routes = !data.accept_routes"
          @keydown.space.prevent="data.accept_routes = !data.accept_routes"
        >
          <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.ts.acceptRoutes') }}</span>
          <ToggleSwitch variant="toggle" :model-value="!!data.accept_routes" :label="$t('types.ts.acceptRoutes')" @update:model-value="data.accept_routes = $event" />
        </div>
      </div>
    </div>
    <div
      v-if="exitNodeConflict"
      role="alert"
      class="rounded-lg bg-light-warning-container dark:bg-dark-warning-container text-light-on-warning-container dark:text-dark-on-warning-container border border-light-warning dark:border-dark-warning px-2.5 py-1.5 font-body text-label-sm"
    >
      {{ $t('types.ts.exitNodeConflict') }}
    </div>
    <div v-if="optionStateDir" class="grid grid-cols-12 gap-2">
      <div class="col-span-12 sm:col-span-8">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.ts.stateDir') }}</span>
          <input
            v-model="data.state_directory"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
    </div>
    <div v-if="optionAuth" class="grid grid-cols-12 gap-2">
      <div class="col-span-12 sm:col-span-8">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.ts.authKey') }}</span>
          <input
            v-model="data.auth_key"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
    </div>
    <div v-if="optionCtrlUrl" class="grid grid-cols-12 gap-2">
      <div class="col-span-12 sm:col-span-8">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.ts.controlUrl') }}</span>
          <input
            v-model="data.control_url"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
    </div>
    <div class="grid grid-cols-12 gap-2">
      <div v-if="optionHostname" class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.ts.hostname') }}</span>
          <input
            v-model="data.hostname"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
      <div v-if="optionUdpTimeout" class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.ts.udpTimeout') }}</span>
          <div class="flex items-center min-h-[34px] rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface overflow-hidden focus-within:border-light-primary dark:focus-within:border-dark-primary focus-within:ring-2 focus-within:ring-light-primary dark:focus-within:ring-dark-primary">
            <input
              v-model.number="udpTimeout"
              type="number"
              min="1"
              class="flex-1 min-w-0 bg-transparent border-0 text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm tabular-nums px-2.5 py-1.5 focus:outline-none"
            >
            <span class="flex items-center px-2.5 py-1.5 border-s border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('date.s') }}</span>
          </div>
        </label>
      </div>
    </div>
    <div v-if="optionExitNode" class="grid grid-cols-12 gap-2">
      <div class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.ts.exitNode') }}</span>
          <input
            v-model="data.exit_node"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
      <div class="col-span-12 sm:col-span-6">
        <div
          role="switch"
          tabindex="0"
          :aria-checked="!!data.exit_node_allow_lan_access"
          :aria-label="$t('types.ts.allowLanAccess')"
          class="self-end min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="data.exit_node_allow_lan_access = !data.exit_node_allow_lan_access"
          @keydown.enter.prevent="data.exit_node_allow_lan_access = !data.exit_node_allow_lan_access"
          @keydown.space.prevent="data.exit_node_allow_lan_access = !data.exit_node_allow_lan_access"
        >
          <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.ts.allowLanAccess') }}</span>
          <ToggleSwitch variant="toggle" :model-value="!!data.exit_node_allow_lan_access" :label="$t('types.ts.allowLanAccess')" @update:model-value="data.exit_node_allow_lan_access = $event" />
        </div>
      </div>
    </div>
    <div v-if="optionRelay" class="grid grid-cols-12 gap-2">
      <div class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.ts.relayServerPort') }}</span>
          <input
            v-model.number="data.relay_server_port"
            type="number"
            min="0"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
      <div class="col-span-12 sm:col-span-8">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.ts.relayEndpoints') + ' ' + $t('commaSeparated') }}</span>
          <input
            v-model="relay_endpoints"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
    </div>
    <div v-if="optionSysIf" class="grid grid-cols-12 gap-2">
      <div class="col-span-12 sm:col-span-6">
        <div
          role="switch"
          tabindex="0"
          :aria-checked="!!data.system_interface"
          :aria-label="$t('types.ts.systemInterface')"
          class="self-end min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="data.system_interface = !data.system_interface"
          @keydown.enter.prevent="data.system_interface = !data.system_interface"
          @keydown.space.prevent="data.system_interface = !data.system_interface"
        >
          <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.ts.systemInterface') }}</span>
          <ToggleSwitch variant="toggle" :model-value="!!data.system_interface" :label="$t('types.ts.systemInterface')" @update:model-value="data.system_interface = $event" />
        </div>
      </div>
      <div v-if="data.system_interface" class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.ts.sysIfName') }}</span>
          <input
            v-model="data.system_interface_name"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
      <div v-if="data.system_interface" class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.ts.sysIfMtu') }}</span>
          <input
            v-model.number="data.system_interface_mtu"
            type="number"
            min="0"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
    </div>
    <div v-if="optionAdvRoutes" class="grid grid-cols-12 gap-2">
      <div class="col-span-12 sm:col-span-8">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.ts.advRoutes') + ' ' + $t('commaSeparated') }}</span>
          <input
            v-model="advertise_routes"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
    </div>
    <div v-if="optionAdvExitNode" class="grid grid-cols-12 gap-2">
      <div class="col-span-12 sm:col-span-6">
        <div
          role="switch"
          tabindex="0"
          :aria-checked="!!data.advertise_exit_node"
          :aria-label="$t('types.ts.advExitNode')"
          class="self-end min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="data.advertise_exit_node = !data.advertise_exit_node"
          @keydown.enter.prevent="data.advertise_exit_node = !data.advertise_exit_node"
          @keydown.space.prevent="data.advertise_exit_node = !data.advertise_exit_node"
        >
          <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.ts.advExitNode') }}</span>
          <ToggleSwitch variant="toggle" :model-value="!!data.advertise_exit_node" :label="$t('types.ts.advExitNode')" @update:model-value="data.advertise_exit_node = $event" />
        </div>
      </div>
    </div>
    <div v-if="optionAdvTags" class="grid grid-cols-12 gap-2">
      <div class="col-span-12 sm:col-span-8">
        <ChipsInput
          v-model="advertiseTags"
          :label="$t('types.ts.advTags')"
          placeholder="tag:server"
        />
      </div>
    </div>
    <div v-if="optionListenPort" class="grid grid-cols-12 gap-2">
      <div class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.ts.listenPort') }}</span>
          <input
            v-model="listenPort"
            type="number"
            min="0"
            max="65535"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
    </div>
    <div v-if="optionSsh" class="grid grid-cols-12 gap-2">
      <div
        v-for="key in sshRestrictions"
        :key="key"
        class="col-span-12 sm:col-span-6 md:col-span-4"
      >
        <div
          role="switch"
          tabindex="0"
          :aria-checked="sshOptions[key] === true"
          :aria-label="'SSH: ' + $t('types.ts.ssh.' + key)"
          class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="setSshRestriction(key, !(sshOptions[key] === true))"
          @keydown.enter.prevent="setSshRestriction(key, !(sshOptions[key] === true))"
          @keydown.space.prevent="setSshRestriction(key, !(sshOptions[key] === true))"
        >
          <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ 'SSH: ' + $t('types.ts.ssh.' + key) }}</span>
          <ToggleSwitch variant="toggle" :model-value="sshOptions[key] === true" :label="'SSH: ' + $t('types.ts.ssh.' + key)" @update:model-value="setSshRestriction(key, $event)" />
        </div>
      </div>
    </div>
    <div v-if="optionTaildrop" class="grid grid-cols-12 gap-2">
      <div class="col-span-12 sm:col-span-8">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.ts.taildropDir') }}</span>
          <input
            v-model="data.taildrop_directory"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
    </div>
  </FormSection>
  <ModalShell
    :visible="menu"
    icon="tune"
    :title="$t('types.ts.options')"
    width="xl"
    @close="menu = false"
  >
    <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!optionStateDir"
        :aria-label="$t('types.ts.stateDir')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionStateDir = !optionStateDir"
        @keydown.enter.prevent="optionStateDir = !optionStateDir"
        @keydown.space.prevent="optionStateDir = !optionStateDir"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.ts.stateDir') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionStateDir" :label="$t('types.ts.stateDir')" @update:model-value="optionStateDir = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!optionAuth"
        :aria-label="$t('types.ts.authKey')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionAuth = !optionAuth"
        @keydown.enter.prevent="optionAuth = !optionAuth"
        @keydown.space.prevent="optionAuth = !optionAuth"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.ts.authKey') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionAuth" :label="$t('types.ts.authKey')" @update:model-value="optionAuth = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!optionCtrlUrl"
        :aria-label="$t('types.ts.controlUrl')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionCtrlUrl = !optionCtrlUrl"
        @keydown.enter.prevent="optionCtrlUrl = !optionCtrlUrl"
        @keydown.space.prevent="optionCtrlUrl = !optionCtrlUrl"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.ts.controlUrl') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionCtrlUrl" :label="$t('types.ts.controlUrl')" @update:model-value="optionCtrlUrl = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!optionHostname"
        :aria-label="$t('types.ts.hostname')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionHostname = !optionHostname"
        @keydown.enter.prevent="optionHostname = !optionHostname"
        @keydown.space.prevent="optionHostname = !optionHostname"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.ts.hostname') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionHostname" :label="$t('types.ts.hostname')" @update:model-value="optionHostname = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!optionExitNode"
        :aria-label="$t('types.ts.exitNode')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionExitNode = !optionExitNode"
        @keydown.enter.prevent="optionExitNode = !optionExitNode"
        @keydown.space.prevent="optionExitNode = !optionExitNode"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.ts.exitNode') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionExitNode" :label="$t('types.ts.exitNode')" @update:model-value="optionExitNode = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!optionRelay"
        :aria-label="$t('types.ts.relayServer')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionRelay = !optionRelay"
        @keydown.enter.prevent="optionRelay = !optionRelay"
        @keydown.space.prevent="optionRelay = !optionRelay"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.ts.relayServer') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionRelay" :label="$t('types.ts.relayServer')" @update:model-value="optionRelay = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!optionSysIf"
        :aria-label="$t('types.ts.systemInterface')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionSysIf = !optionSysIf"
        @keydown.enter.prevent="optionSysIf = !optionSysIf"
        @keydown.space.prevent="optionSysIf = !optionSysIf"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.ts.systemInterface') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionSysIf" :label="$t('types.ts.systemInterface')" @update:model-value="optionSysIf = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!optionAdvRoutes"
        :aria-label="$t('types.ts.advRoutes')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionAdvRoutes = !optionAdvRoutes"
        @keydown.enter.prevent="optionAdvRoutes = !optionAdvRoutes"
        @keydown.space.prevent="optionAdvRoutes = !optionAdvRoutes"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.ts.advRoutes') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionAdvRoutes" :label="$t('types.ts.advRoutes')" @update:model-value="optionAdvRoutes = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!optionAdvExitNode"
        :aria-label="$t('types.ts.advExitNode')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionAdvExitNode = !optionAdvExitNode"
        @keydown.enter.prevent="optionAdvExitNode = !optionAdvExitNode"
        @keydown.space.prevent="optionAdvExitNode = !optionAdvExitNode"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.ts.advExitNode') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionAdvExitNode" :label="$t('types.ts.advExitNode')" @update:model-value="optionAdvExitNode = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!optionAdvTags"
        :aria-label="$t('types.ts.advTags')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionAdvTags = !optionAdvTags"
        @keydown.enter.prevent="optionAdvTags = !optionAdvTags"
        @keydown.space.prevent="optionAdvTags = !optionAdvTags"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.ts.advTags') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionAdvTags" :label="$t('types.ts.advTags')" @update:model-value="optionAdvTags = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!optionListenPort"
        :aria-label="$t('types.ts.listenPort')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionListenPort = !optionListenPort"
        @keydown.enter.prevent="optionListenPort = !optionListenPort"
        @keydown.space.prevent="optionListenPort = !optionListenPort"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.ts.listenPort') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionListenPort" :label="$t('types.ts.listenPort')" @update:model-value="optionListenPort = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!optionSsh"
        :aria-label="$t('types.ts.sshServer')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionSsh = !optionSsh"
        @keydown.enter.prevent="optionSsh = !optionSsh"
        @keydown.space.prevent="optionSsh = !optionSsh"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.ts.sshServer') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionSsh" :label="$t('types.ts.sshServer')" @update:model-value="optionSsh = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!optionTaildrop"
        :aria-label="$t('types.ts.taildropDir')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionTaildrop = !optionTaildrop"
        @keydown.enter.prevent="optionTaildrop = !optionTaildrop"
        @keydown.space.prevent="optionTaildrop = !optionTaildrop"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.ts.taildropDir') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionTaildrop" :label="$t('types.ts.taildropDir')" @update:model-value="optionTaildrop = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!optionUdpTimeout"
        :aria-label="$t('types.ts.udpTimeout')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionUdpTimeout = !optionUdpTimeout"
        @keydown.enter.prevent="optionUdpTimeout = !optionUdpTimeout"
        @keydown.space.prevent="optionUdpTimeout = !optionUdpTimeout"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.ts.udpTimeout') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionUdpTimeout" :label="$t('types.ts.udpTimeout')" @update:model-value="optionUdpTimeout = $event" />
      </div>
    </div>
    <template #footer>
      <button
        type="button"
        class="inline-flex items-center justify-center px-gutter-lg py-2 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 transition-opacity cursor-pointer sui-btn"
        @click="menu = false"
      >
        <span class="font-label text-label-lg">{{ $t('actions.close') }}</span>
      </button>
    </template>
  </ModalShell>

</template>

<script setup lang="ts">
import FormSection from '@/components/FormSection.vue'
import ChipsInput from '@/components/ChipsInput.vue'
import ModalShell from '@/components/ModalShell.vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import { computed, ref } from 'vue'
import { Endpoint, TailscaleSshServer } from '@/types/endpoints'

// Only the Tailscale endpoint fields this form reads or writes.
interface TailscaleData {
  state_directory?: string
  auth_key?: string
  control_url?: string
  ephemeral?: boolean
  hostname?: string
  accept_routes?: boolean
  exit_node?: string
  exit_node_allow_lan_access?: boolean
  advertise_routes?: string[]
  advertise_exit_node?: boolean
  advertise_tags?: string[]
  listen_port?: number
  ssh_server?: boolean | TailscaleSshServer
  taildrop_directory?: string
  relay_server_port?: number
  relay_server_static_endpoints?: string[]
  system_interface?: boolean
  system_interface_name?: string
  system_interface_mtu?: number
  udp_timeout?: string
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Endpoint>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as TailscaleData)

const menu = ref(false)

const optionStateDir = computed({
  get: (): boolean => data.value.state_directory !== undefined,
  set: (v: boolean) => { data.value.state_directory = v ? "$HOME/.tailscale" : undefined },
})

const optionAuth = computed({
  get: (): boolean => data.value.auth_key !== undefined,
  set: (v: boolean) => { data.value.auth_key = v ? "" : undefined },
})

const optionCtrlUrl = computed({
  get: (): boolean => data.value.control_url !== undefined,
  set: (v: boolean) => { data.value.control_url = v ? "https://controlplane.tailscale.com" : undefined },
})

const optionHostname = computed({
  get: (): boolean => data.value.hostname !== undefined,
  set: (v: boolean) => { data.value.hostname = v ? "localhost" : undefined },
})

const optionExitNode = computed({
  get: (): boolean => data.value.exit_node !== undefined,
  set: (v: boolean) => {
    if (v) {
      data.value.exit_node = ""
    } else {
      delete data.value.exit_node
      delete data.value.exit_node_allow_lan_access
    }
  },
})

const optionAdvRoutes = computed({
  get: (): boolean => data.value.advertise_routes !== undefined,
  set: (v: boolean) => {
    if (v) {
      data.value.advertise_routes = []
    } else {
      delete data.value.advertise_routes
    }
  },
})

// sing-box refuses to start an endpoint that is an exit node and uses one.
const exitNodeConflict = computed((): boolean => !!data.value.advertise_exit_node && !!data.value.exit_node)

const optionAdvExitNode = computed({
  get: (): boolean => data.value.advertise_exit_node !== undefined,
  set: (v: boolean) => { data.value.advertise_exit_node = v ? true : undefined },
})

const optionAdvTags = computed({
  get: (): boolean => data.value.advertise_tags !== undefined,
  set: (v: boolean) => { data.value.advertise_tags = v ? [] : undefined },
})

const advertiseTags = computed({
  get: (): string[] => data.value.advertise_tags ?? [],
  set: (v: string[]) => { data.value.advertise_tags = v },
})

const optionListenPort = computed({
  get: (): boolean => data.value.listen_port !== undefined,
  set: (v: boolean) => { data.value.listen_port = v ? 41641 : undefined },
})

// A cleared field has to leave as 0 (pick a port automatically), not as "".
const listenPort = computed({
  get: (): number => data.value.listen_port ?? 0,
  set: (v: number | string) => { data.value.listen_port = Number(v) || 0 },
})

const sshRestrictions = ['disable_pty', 'disable_sftp', 'disable_forwarding'] as const

// sing-box accepts a bare boolean as well as the object.
const sshOptions = computed((): TailscaleSshServer => {
  const ssh = data.value.ssh_server
  return typeof ssh === 'object' && ssh !== null ? ssh : { enabled: ssh === true }
})

const optionSsh = computed({
  get: (): boolean => sshOptions.value.enabled === true,
  set: (v: boolean) => { data.value.ssh_server = v ? { ...sshOptions.value, enabled: true } : undefined },
})

const setSshRestriction = (key: typeof sshRestrictions[number], v: boolean | null) => {
  data.value.ssh_server = { ...sshOptions.value, [key]: v === true }
}

const optionTaildrop = computed({
  get: (): boolean => data.value.taildrop_directory !== undefined,
  set: (v: boolean) => { data.value.taildrop_directory = v ? "Taildrop" : undefined },
})

const optionRelay = computed({
  get: (): boolean => data.value.relay_server_port !== undefined || (data.value.relay_server_static_endpoints?.length ?? 0) > 0,
  set: (v: boolean) => {
    if (v) {
      data.value.relay_server_port = 0
      data.value.relay_server_static_endpoints = []
    } else {
      delete data.value.relay_server_port
      delete data.value.relay_server_static_endpoints
    }
  },
})

const optionSysIf = computed({
  get: (): boolean => data.value.system_interface !== undefined,
  set: (v: boolean) => {
    if (v) {
      data.value.system_interface = false
    } else {
      delete data.value.system_interface
      delete data.value.system_interface_name
      delete data.value.system_interface_mtu
    }
  },
})

const optionUdpTimeout = computed({
  get: (): boolean => data.value.udp_timeout !== undefined,
  set: (v: boolean) => { data.value.udp_timeout = v ? '30s' : undefined },
})

const udpTimeout = computed({
  get: (): string => data.value.udp_timeout ? data.value.udp_timeout.replace('s','') : '',
  set: (v: number) => { data.value.udp_timeout = v>1 ? v + 's' : '30s' },
})

const advertise_routes = computed({
  get: (): string => data.value.advertise_routes?.join(',') ?? "",
  set: (v: string) => { data.value.advertise_routes = v.length > 0 ? v.split(',') : [] },
})

const relay_endpoints = computed({
  get: (): string => data.value.relay_server_static_endpoints?.join(',') ?? "",
  set: (v: string) => { data.value.relay_server_static_endpoints = v.length > 0 ? v.split(',') : [] },
})
</script>
