<template>
  <template v-if="direction == 'in'">
    <label v-if="!data.ignore_client_bandwidth" class="order-1 flex flex-col gap-1">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('stats.upload') }} ({{ $t('stats.Mbps') }})</span>
      <input
        v-model.number="up_mbps"
        type="number"
        dir="ltr"
        min="0"
        class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
    <label v-if="!data.ignore_client_bandwidth" class="order-2 flex flex-col gap-1">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('stats.download') }} ({{ $t('stats.Mbps') }})</span>
      <input
        v-model.number="down_mbps"
        type="number"
        dir="ltr"
        min="0"
        class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>

    <!-- Option strip: ignore switch and the option pills on a rule under the row -->
    <div class="col-span-full order-4 flex flex-wrap items-center justify-between gap-1.5 pt-1 border-t border-light-outline-variant dark:border-dark-outline-variant">
      <div class="flex items-center gap-2 px-2 py-1 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant">
        <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.hy.ignoreBw') }}</span>
        <ToggleSwitch :model-value="!!data.ignore_client_bandwidth" :label="$t('types.hy.ignoreBw')" @update:model-value="data.ignore_client_bandwidth = $event" />
      </div>
      <div class="flex flex-wrap items-center gap-1" role="group" :aria-label="$t('types.hy.hy2Options')">
        <button
          type="button"
          :aria-pressed="optionObfs"
          class="hy-opt-btn inline-flex items-center gap-1 px-2 py-1 rounded-lg border font-label text-label-sm transition-colors cursor-pointer"
          :class="pillClass(optionObfs)"
          @click="optionObfs = !optionObfs"
        >
          <span>{{ $t('types.hy.obfs') }}</span>
        </button>
        <button
          type="button"
          :aria-pressed="optionMasq"
          class="hy-opt-btn inline-flex items-center gap-1 px-2 py-1 rounded-lg border font-mono text-label-sm transition-colors cursor-pointer"
          :class="pillClass(optionMasq)"
          dir="ltr"
          @click="optionMasq = !optionMasq"
        >
          <span>Masquerade</span>
        </button>
        <button
          type="button"
          :aria-pressed="optionBbr"
          class="hy-opt-btn inline-flex items-center gap-1 px-2 py-1 rounded-lg border font-label text-label-sm transition-colors cursor-pointer"
          :class="pillClass(optionBbr)"
          @click="optionBbr = !optionBbr"
        >
          <span>{{ $t('types.hy.bbrProfile') }}</span>
        </button>
        <button
          type="button"
          :aria-pressed="optionRealm"
          class="hy-opt-btn inline-flex items-center gap-1 px-2 py-1 rounded-lg border font-label text-label-sm transition-colors cursor-pointer"
          :class="pillClass(optionRealm)"
          @click="optionRealm = !optionRealm"
        >
          <span>{{ $t('types.hy.realm') }}</span>
        </button>
      </div>
    </div>

    <div
      v-if="optionBbr || optionParrot"
      class="col-span-full order-5 grid grid-cols-1 sm:grid-cols-2 gap-1.5 items-end"
    >
      <label v-if="optionBbr" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.hy.bbrProfile') }}</span>
        <select
          v-model="data.bbr_profile"
          dir="ltr"
          data-digits="latin"
          class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
          <option value="conservative">conservative</option>
          <option value="standard">standard</option>
          <option value="aggressive">aggressive</option>
        </select>
      </label>
      <div
        v-if="optionParrot"
        role="switch"
        tabindex="0"
        :aria-checked="!!data.disable_chrome_parrot"
        :aria-label="$t('types.hy.noChromeParrot')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="data.disable_chrome_parrot = !data.disable_chrome_parrot"
        @keydown.enter.prevent="data.disable_chrome_parrot = !data.disable_chrome_parrot"
        @keydown.space.prevent="data.disable_chrome_parrot = !data.disable_chrome_parrot"
      >
        <span class="font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.hy.noChromeParrot') }}</span>
        <ToggleSwitch :model-value="!!data.disable_chrome_parrot" :label="$t('types.hy.noChromeParrot')" @update:model-value="data.disable_chrome_parrot = $event" />
      </div>
    </div>

    <!-- Conditional inline inputs for the active options -->
    <template v-if="data.obfs != undefined">
      <div class="col-span-full order-5 flex flex-wrap items-center gap-2">
        <label for="hy-obfs" class="shrink-0 font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.hy.obfs') }}</label>
        <select
          v-model="obfsType"
          dir="ltr"
          data-digits="latin"
          class="w-28 shrink-0 px-2 py-1 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-label-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
          <option v-for="t in obfsTypes" :key="t" :value="t">{{ t }}</option>
        </select>
        <input
          id="hy-obfs"
          v-model="data.obfs.password"
          type="text"
          dir="ltr"
          placeholder="salamander-secret"
          class="w-full px-2.5 py-1 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </div>
      <div v-if="data.obfs.type == 'gecko'" class="col-span-full order-5 grid grid-cols-2 gap-1.5 items-end">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.hy.minPacketSize') }}</span>
          <input
            v-model.number="minPacketSize"
            type="number"
            dir="ltr"
            min="0"
            placeholder="512"
            class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.hy.maxPacketSize') }}</span>
          <input
            v-model.number="maxPacketSize"
            type="number"
            dir="ltr"
            min="0"
            placeholder="1200"
            class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
    </template>

    <template v-if="data.masquerade != undefined">
      <div class="col-span-full order-5 flex flex-wrap items-center gap-2">
        <label for="hy-masq-type" class="shrink-0 font-mono text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant" dir="ltr">Masquerade</label>
        <select
          id="hy-masq-type"
          :value="masqueradeType"
          dir="ltr"
          data-digits="latin"
          class="w-36 shrink-0 px-2 py-1 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-label-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          @change="masqueradeType = ($event.target as HTMLSelectElement).value"
        >
          <option v-for="m in masqTypes" :key="m.value" :value="m.value">{{ m.title }}</option>
        </select>
        <input
          v-if="masqueradeType == ''"
          id="hy-masq"
          v-model="simpleMasquerade"
          type="text"
          dir="ltr"
          placeholder="https://example.com"
          class="w-full px-2.5 py-1 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
        <input
          v-if="masqueradeType == 'file'"
          id="hy-masq-dir"
          v-model="masquerade.directory"
          type="text"
          dir="ltr"
          placeholder="/var/www"
          class="w-full px-2.5 py-1 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
        <input
          v-if="masqueradeType == 'proxy'"
          id="hy-masq-url"
          v-model="masquerade.url"
          type="text"
          dir="ltr"
          placeholder="http://example.com:8080"
          class="w-full px-2.5 py-1 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </div>
      <div
        v-if="masqueradeType == 'proxy'"
        role="switch"
        tabindex="0"
        :aria-checked="!!masquerade.rewrite_host"
        aria-label="Rewrite Host"
        class="col-span-full order-5 inline-flex self-start min-h-[36px] items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="masquerade.rewrite_host = !masquerade.rewrite_host"
        @keydown.enter.prevent="masquerade.rewrite_host = !masquerade.rewrite_host"
        @keydown.space.prevent="masquerade.rewrite_host = !masquerade.rewrite_host"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">Rewrite Host</span>
        <ToggleSwitch :model-value="!!masquerade.rewrite_host" label="Rewrite Host" @update:model-value="masquerade.rewrite_host = $event" />
      </div>
      <template v-if="masqueradeType == 'string'">
        <div class="col-span-full order-5 grid grid-cols-3 gap-1.5 items-end">
          <label class="flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">HTTP Code</span>
            <input
              v-model.number="masquerade.status_code"
              type="number"
              dir="ltr"
              min="100"
              max="599"
              class="w-full px-2 py-1 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
            >
          </label>
          <label class="col-span-2 flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">Content</span>
            <input
              v-model="masquerade.content"
              type="text"
              dir="ltr"
              class="w-full px-2.5 py-1 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
            >
          </label>
        </div>
        <Headers :data="masquerade" class="order-5" />
      </template>
    </template>

    <template v-if="data.realm != undefined">
      <div class="col-span-full order-5 flex items-center gap-2">
        <label for="hy-realm" class="shrink-0 font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.hy.realm') }}</label>
        <input
          id="hy-realm"
          v-model="realmId"
          type="text"
          dir="ltr"
          placeholder="realm-name"
          class="w-full px-2.5 py-1 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </div>
      <Hysteria2Realm :data="data.realm" embedded />
    </template>
  </template>
  <!-- Outbound -->
  <template v-else>
    <label class="flex flex-col gap-1">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('stats.upload') }} ({{ $t('stats.Mbps') }})</span>
      <input
        v-model.number="up_mbps"
        type="number"
        dir="ltr"
        min="0"
        class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
    <label class="flex flex-col gap-1">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('stats.download') }} ({{ $t('stats.Mbps') }})</span>
      <input
        v-model.number="down_mbps"
        type="number"
        dir="ltr"
        min="0"
        class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
    <div
      role="switch"
      tabindex="0"
      :aria-checked="optionObfs"
      :aria-label="$t('types.hy.obfs')"
      class="col-span-2 min-h-[36px] flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
      @click="optionObfs = !optionObfs"
      @keydown.enter.prevent="optionObfs = !optionObfs"
      @keydown.space.prevent="optionObfs = !optionObfs"
    >
      <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.hy.obfs') }}</span>
      <ToggleSwitch :model-value="optionObfs" :label="$t('types.hy.obfs')" @update:model-value="optionObfs = $event" />
    </div>
    <template v-if="data.obfs != undefined">
      <label class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('type') }}</span>
        <select
          v-model="obfsType"
          dir="ltr"
          data-digits="latin"
          class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
          <option v-for="t in obfsTypes" :key="t" :value="t">{{ t }}</option>
        </select>
      </label>
      <label class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.hy.obfs') }}</span>
        <input
          v-model="data.obfs.password"
          type="text"
          dir="ltr"
          class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
      <template v-if="data.obfs.type == 'gecko'">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.hy.minPacketSize') }}</span>
          <input
            v-model.number="minPacketSize"
            type="number"
            dir="ltr"
            min="0"
            placeholder="512"
            class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.hy.maxPacketSize') }}</span>
          <input
            v-model.number="maxPacketSize"
            type="number"
            dir="ltr"
            min="0"
            placeholder="1200"
            class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </template>
    </template>
    <label class="flex flex-col gap-1">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.pw') }}</span>
      <input
        v-model="data.password"
        type="text"
        dir="ltr"
        class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
    <Network :data="model" />
    <div
      role="switch"
      tabindex="0"
      :aria-checked="optionBbr"
      :aria-label="$t('types.hy.bbrProfile')"
      class="col-span-2 min-h-[36px] flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
      @click="optionBbr = !optionBbr"
      @keydown.enter.prevent="optionBbr = !optionBbr"
      @keydown.space.prevent="optionBbr = !optionBbr"
    >
      <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.hy.bbrProfile') }}</span>
      <ToggleSwitch :model-value="optionBbr" :label="$t('types.hy.bbrProfile')" @update:model-value="optionBbr = $event" />
    </div>
    <div
      role="switch"
      tabindex="0"
      :aria-checked="optionParrot"
      :aria-label="$t('types.hy.noChromeParrot')"
      class="col-span-2 min-h-[36px] flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
      @click="optionParrot = !optionParrot"
      @keydown.enter.prevent="optionParrot = !optionParrot"
      @keydown.space.prevent="optionParrot = !optionParrot"
    >
      <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.hy.noChromeParrot') }}</span>
      <ToggleSwitch :model-value="optionParrot" :label="$t('types.hy.noChromeParrot')" @update:model-value="optionParrot = $event" />
    </div>
    <template v-if="optionBbr || optionParrot">
      <label v-if="optionBbr" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.hy.bbrProfile') }}</span>
        <select
          v-model="data.bbr_profile"
          dir="ltr"
          data-digits="latin"
          class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
          <option value="conservative">conservative</option>
          <option value="standard">standard</option>
          <option value="aggressive">aggressive</option>
        </select>
      </label>
      <div
        v-if="optionParrot"
        role="switch"
        tabindex="0"
        :aria-checked="!!data.disable_chrome_parrot"
        :aria-label="$t('types.hy.noChromeParrot')"
        class="self-end min-h-[36px] flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="data.disable_chrome_parrot = !data.disable_chrome_parrot"
        @keydown.enter.prevent="data.disable_chrome_parrot = !data.disable_chrome_parrot"
        @keydown.space.prevent="data.disable_chrome_parrot = !data.disable_chrome_parrot"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.hy.noChromeParrot') }}</span>
        <ToggleSwitch :model-value="!!data.disable_chrome_parrot" :label="$t('types.hy.noChromeParrot')" @update:model-value="data.disable_chrome_parrot = $event" />
      </div>
    </template>
    <template v-if="!optionRealm">
      <div
        role="switch"
        tabindex="0"
        :aria-checked="optionMPort"
        :aria-label="$t('rule.portRange')"
        class="col-span-2 min-h-[36px] flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionMPort = !optionMPort"
        @keydown.enter.prevent="optionMPort = !optionMPort"
        @keydown.space.prevent="optionMPort = !optionMPort"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('rule.portRange') }}</span>
        <ToggleSwitch :model-value="optionMPort" :label="$t('rule.portRange')" @update:model-value="optionMPort = $event" />
      </div>
    </template>
    <template v-if="optionMPort">
      <label class="flex flex-col gap-1 sm:col-span-2">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('rule.portRange') }} {{ $t('commaSeparated') }}</span>
        <input
          v-model="server_ports"
          type="text"
          dir="ltr"
          class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
      <label class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.hy.hopInterval') }} ({{ $t('date.s') }})</span>
        <input
          v-model.number="hop_interval"
          type="number"
          dir="ltr"
          min="0"
          class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
      <label class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.hy.hopIntervalMax') }} ({{ $t('date.s') }})</span>
        <input
          v-model.number="hop_interval_max"
          type="number"
          dir="ltr"
          min="0"
          class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
    </template>
    <div
      v-if="optionMPort && hopConflict"
      role="alert"
      class="col-span-2 rounded-lg bg-light-warning-container dark:bg-dark-warning-container text-light-on-warning-container dark:text-dark-on-warning-container border border-light-warning dark:border-dark-warning px-2.5 py-1.5 font-body text-label-sm"
    >
      {{ $t('types.hy.hopConflict') }}
    </div>
    <div
      role="switch"
      tabindex="0"
      :aria-checked="optionRealm"
      :aria-label="$t('types.hy.realm')"
      class="col-span-2 min-h-[36px] flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
      @click="optionRealm = !optionRealm"
      @keydown.enter.prevent="optionRealm = !optionRealm"
      @keydown.space.prevent="optionRealm = !optionRealm"
    >
      <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.hy.realm') }}</span>
      <ToggleSwitch :model-value="optionRealm" :label="$t('types.hy.realm')" @update:model-value="optionRealm = $event" />
    </div>
    <Hysteria2Realm
      v-if="data.realm != undefined"
      :data="data.realm"
    />
    <QuicFields
      :data="model"
      quic
    />
  </template>
</template>

<script setup lang="ts">
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import { computed } from 'vue'
import QuicFields from '@/components/QuicFields.vue'
import Network from '@/components/Network.vue'
import Headers from '@/components/Headers.vue'
import Hysteria2Realm from '@/components/Hysteria2Realm.vue'
import { durationSeconds, hopIntervalConflict } from '@/plugins/hopInterval'
import { i18n } from '@/locales'
import { Inbound, Hysteria2Obfs } from '@/types/inbounds'
import { Outbound, Hysteria2Realm as Realm } from '@/types/outbounds'

// The masquerade is either a bare URL string or one of the object forms; the
// type field picks which of the object fields apply.
interface Hysteria2Masquerade {
  type: string
  directory?: string
  url?: string
  rewrite_host?: boolean
  status_code?: number
  content?: string
  headers?: Record<string, string | string[]>
}

// One form serves both directions, so it takes the widest shape either side
// can hold: only the inbound side carries the masquerade and the bandwidth
// override, only the outbound side the password and the port hopping.
interface Hysteria2Data {
  ignore_client_bandwidth?: boolean
  up_mbps?: number
  down_mbps?: number
  obfs?: Hysteria2Obfs
  masquerade?: string | Hysteria2Masquerade
  password?: string
  server?: string
  server_port?: number
  server_ports?: string[]
  hop_interval?: string
  hop_interval_max?: string
  bbr_profile?: string
  disable_chrome_parrot?: boolean
  realm?: Realm
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Inbound | Outbound>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as Hysteria2Data)

const options = defineProps<{
  direction: 'in' | 'out' | 'out_json'
}>()

const masqTypes = [
  { title: i18n.global.t('rule.simple'), value: '' },
  { title: "File server", value: "file" },
  { title: "Reverse Proxy", value: "proxy" },
  { title: "Fixed response", value: "string" },
]

// The masquerade type select decides which shape the field holds, which the
// template checker cannot follow either, so expose the object form once here.
const masquerade = computed(() => data.value.masquerade as Hysteria2Masquerade)

const simpleMasquerade = computed({
  get: (): string => typeof data.value.masquerade === 'string' ? data.value.masquerade : '',
  set: (v: string) => { if (typeof data.value.masquerade === 'string') data.value.masquerade = v },
})

// The realm id sits on the inline row above the realm settings.
const realmId = computed({
  get: (): string => data.value.realm?.realm_id ?? '',
  set: (v: string) => { if (data.value.realm) data.value.realm.realm_id = v },
})

// The option pills share one shape: active takes the container colours, off
// keeps the outlined surface look.
function pillClass(active: boolean): string {
  return active
    ? 'bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container border-light-primary dark:border-dark-primary'
    : 'bg-light-surface dark:bg-dark-surface text-light-on-surface-variant dark:text-dark-on-surface-variant border-light-outline-variant dark:border-dark-outline-variant hover:text-light-primary dark:hover:text-dark-primary'
}

const down_mbps = computed({
  get: (): number => data.value.down_mbps ?? 0,
  set: (v: number) => { data.value.down_mbps = v > 0 ? v : undefined },
})

const up_mbps = computed({
  get: (): number => data.value.up_mbps ?? 0,
  set: (v: number) => { data.value.up_mbps = v > 0 ? v : undefined },
})

const server_ports = computed({
  get: (): string | string[] => data.value.server_ports?.join(',') ?? [],
  set: (v: string) => { data.value.server_ports = v.length > 0 ? v.split(',') : undefined },
})

const masqueradeType = computed({
  get: (): string => typeof data.value.masquerade === 'object' ? data.value.masquerade.type ?? '' : '',
  set: (v: string) => {
    if (v == '') {
      data.value.masquerade = ''
    } else {
      data.value.masquerade = { type: v }
    }
  },
})

const hop_interval = computed({
  get: (): number => {
    const v = data.value.hop_interval
    return v ? parseInt(v.replace('s', '')) : 0
  },
  set: (v: number) => { data.value.hop_interval = v > 0 ? v + 's' : undefined },
})

const hop_interval_max = computed({
  get: (): number => durationSeconds(data.value.hop_interval_max),
  set: (v: number) => { data.value.hop_interval_max = v > 0 ? v + 's' : undefined },
})

const hopConflict = computed((): boolean => hopIntervalConflict(data.value.hop_interval, data.value.hop_interval_max))

const optionObfs = computed({
  get: (): boolean => data.value.obfs != undefined,
  set: (v: boolean) => { data.value.obfs = v ? { type: "salamander", password: "" } : undefined },
})

const obfsTypes = ['salamander', 'gecko']

// The packet sizes exist only for gecko, so switching away drops them
const obfsType = computed({
  get: (): string => data.value.obfs?.type ?? 'salamander',
  set: (v: string) => {
    if (!data.value.obfs) return
    data.value.obfs.type = <Hysteria2Obfs['type']>v
    if (v != 'gecko') {
      delete data.value.obfs.min_packet_size
      delete data.value.obfs.max_packet_size
    }
  },
})

// Empty leaves the field out, so sing-box applies its own default
const minPacketSize = computed({
  get: (): number | undefined => data.value.obfs?.min_packet_size,
  set: (v: number) => { if (data.value.obfs) data.value.obfs.min_packet_size = v > 0 ? v : undefined },
})

const maxPacketSize = computed({
  get: (): number | undefined => data.value.obfs?.max_packet_size,
  set: (v: number) => { if (data.value.obfs) data.value.obfs.max_packet_size = v > 0 ? v : undefined },
})

const optionMasq = computed({
  get: (): boolean => data.value.masquerade != undefined,
  set: (v: boolean) => { data.value.masquerade = v ? "" : undefined },
})

// An outbound reaching the server through a realm must not name the server
// itself, so turning the realm on clears the address and the port hopping.
const optionRealm = computed({
  get: (): boolean => data.value.realm != undefined,
  set: (v: boolean) => {
    data.value.realm = v ? { server_url: '', realm_id: '', stun_servers: [] } : undefined
    if (v && options.direction == 'out') {
      delete data.value.server
      delete data.value.server_port
      delete data.value.server_ports
      delete data.value.hop_interval
      delete data.value.hop_interval_max
    }
  },
})

// The intervals only have a meaning next to the port ranges.
const optionMPort = computed({
  get: (): boolean => data.value.server_ports != undefined,
  set: (v: boolean) => {
    data.value.server_ports = v ? [] : undefined
    if (!v) {
      delete data.value.hop_interval
      delete data.value.hop_interval_max
    }
  },
})

const optionBbr = computed({
  get: (): boolean => data.value.bbr_profile != undefined,
  set: (v: boolean) => { data.value.bbr_profile = v ? 'standard' : undefined },
})

const optionParrot = computed({
  get: (): boolean => data.value.disable_chrome_parrot != undefined,
  set: (v: boolean) => { data.value.disable_chrome_parrot = v ? true : undefined },
})
</script>
