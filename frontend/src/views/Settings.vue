<template>
  <div class="-mx-gutter-md lg:-mx-gutter-xl -mt-gutter-md lg:-mt-gutter-xl -mb-28 lg:-mb-gutter-xl px-3 lg:px-4 pt-3 lg:pt-4 pb-20 lg:pb-4 flex flex-col">
    <div class="flex flex-col gap-2">
      <!-- Row 1: compact action and tab bar -->
      <section :aria-label="$t('setting.toolbar')" class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2 flex flex-col lg:flex-row lg:items-center lg:justify-between gap-2">
        <!-- Primary actions -->
        <div class="flex flex-wrap items-center gap-1.5 shrink-0">
          <button
            id="save-settings-btn"
            type="button"
            :disabled="!stateChange || loading"
            class="inline-flex items-center justify-center gap-1.5 px-3 py-1.5 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary transition-opacity cursor-pointer shrink-0 sui-btn"
            @click="save"
          >
            <svg v-if="loading" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
            <span v-else class="material-symbols-outlined text-[16px]" aria-hidden="true">save</span>
            <span class="font-label text-label-lg">{{ $t('actions.save') }}</span>
          </button>

          <button
            type="button"
            :disabled="stateChange || loading"
            class="inline-flex items-center justify-center gap-1.5 px-2.5 py-1.5 rounded-lg border border-light-warning dark:border-dark-warning text-light-on-warning-container dark:text-dark-warning bg-transparent hover:bg-light-warning-container dark:hover:bg-dark-warning-container transition-colors cursor-pointer disabled:opacity-55 disabled:cursor-not-allowed shrink-0 sui-btn"
            @click="restartApp"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">restart_alt</span>
            <span class="font-label text-label-lg">{{ $t('actions.restartApp') }}</span>
          </button>

          <!-- The core cannot be held down any other way: a plain stop is undone by
             the watchdog within five seconds. -->
          <button
            type="button"
            :disabled="stateChange || loading"
            class="inline-flex items-center justify-center gap-1.5 px-2.5 py-1.5 rounded-lg border bg-transparent transition-colors cursor-pointer disabled:opacity-55 disabled:cursor-not-allowed shrink-0 sui-btn"
            :class="maintenance
              ? 'border-light-success dark:border-dark-success text-light-success dark:text-dark-success hover:bg-light-success-container dark:hover:bg-dark-success-container'
              : 'border-light-error dark:border-dark-error text-light-error dark:text-dark-error hover:bg-light-error-container dark:hover:bg-dark-error-container'"
            @click="toggleMaintenance"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">{{ maintenance ? 'play_arrow' : 'stop_circle' }}</span>
            <span class="font-label text-label-lg">{{ maintenance ? $t('actions.startCore') : $t('actions.stopCore') }}</span>
          </button>
        </div>

        <!-- Compact segmented tabs -->
        <div role="tablist" :aria-label="$t('setting.tabsLabel')" class="flex items-center gap-1 overflow-x-auto p-0.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
          <button
            v-for="t in tabs"
            :key="t.value"
            type="button"
            role="tab"
            :aria-selected="tab === t.value"
            class="settings-tab px-2.5 py-1 rounded-md whitespace-nowrap transition-colors cursor-pointer"
            :class="tab === t.value
              ? 'bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary'
              : 'text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-on-surface dark:hover:text-dark-on-surface'"
            @click="tab = t.value"
          >
            <span class="font-label text-label-sm" dir="ltr">{{ $t(t.label) }}</span>
          </button>
        </div>
      </section>

      <div v-if="maintenance" class="rounded-xl bg-light-warning-container dark:bg-dark-warning-container border border-light-warning/40 dark:border-dark-warning/40 p-2.5 flex items-center gap-2">
        <span class="material-symbols-outlined text-[16px] text-light-warning dark:text-dark-warning shrink-0" aria-hidden="true">warning</span>
        <p class="font-body text-label-sm text-light-on-warning-container dark:text-dark-on-warning-container">{{ $t('setting.maintenanceOnHint') }}</p>
      </div>

      <!-- Row 2: micro summary strip -->
      <section :aria-label="$t('setting.summary')" class="grid grid-cols-2 lg:grid-cols-4 gap-2">
        <div class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant px-3 py-2 flex items-center justify-between gap-2">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('setting.summaryPort') }}</span>
          <span class="font-mono text-label-lg text-light-primary dark:text-dark-primary tabular-nums shrink-0" dir="ltr" data-digits="latin">{{ settings.webPort || '-' }}</span>
        </div>
        <div class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant px-3 py-2 flex items-center justify-between gap-2">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('setting.domain') }}</span>
          <span class="font-mono text-label-lg text-light-on-surface dark:text-dark-on-surface truncate" dir="ltr" data-digits="latin">{{ settings.webDomain || '-' }}</span>
        </div>
        <div class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant px-3 py-2 flex items-center justify-between gap-2">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('setting.timeLoc') }}</span>
          <span class="font-mono text-label-lg text-light-on-surface dark:text-dark-on-surface truncate" dir="ltr" data-digits="latin">{{ settings.timeLocation || '-' }}</span>
        </div>
        <div class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant px-3 py-2 flex items-center justify-between gap-2">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('setting.summarySubPort') }}</span>
          <span class="font-mono text-label-lg text-light-on-success-container dark:text-dark-success tabular-nums shrink-0" dir="ltr" data-digits="latin">{{ settings.subPort || '-' }}</span>
        </div>
      </section>

      <!-- TAB 1: General -->
      <section id="panel-general" v-show="tab === 't1'" role="tabpanel" class="settings-panel">
        <article class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-3 flex flex-col gap-2.5">
          <header class="flex flex-wrap items-center justify-between gap-2 pb-2 border-b border-light-outline-variant/60 dark:border-dark-outline-variant/60">
            <div class="flex items-center gap-2 min-w-0">
              <div class="w-7 h-7 shrink-0 rounded-lg bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-primary dark:text-dark-primary">
                <span class="material-symbols-outlined text-[16px]" aria-hidden="true">tune</span>
              </div>
              <div class="flex items-center gap-2 min-w-0">
                <h2 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface truncate">{{ $t('setting.generalTitle') }}</h2>
                <span class="hidden sm:inline-flex px-2 py-0.5 rounded-full bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant font-mono text-label-sm" dir="ltr" data-digits="latin">{{ settings.webPath || '/app/' }}</span>
              </div>
            </div>

            <!-- Changes log toggle -->
            <div
              role="switch"
              tabindex="0"
              :aria-checked="changesLog"
              :aria-label="$t('setting.changesLog')"
              :title="$t('setting.changesLogHint')"
              class="inline-flex items-center gap-2 px-2.5 py-1 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer shrink-0"
              @click="changesLog = !changesLog"
              @keydown.enter.prevent="changesLog = !changesLog"
              @keydown.space.prevent="changesLog = !changesLog"
            >
              <span class="material-symbols-outlined text-[15px] text-light-primary dark:text-dark-primary" aria-hidden="true">history</span>
              <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('setting.changesLog') }}</span>
              <ToggleSwitch :model-value="changesLog" :label="$t('setting.changesLog')" @update:model-value="changesLog = $event" />
            </div>
          </header>

          <!-- 3-column unified form grid (hairline-separated inside one tile) -->
          <div class="grid grid-cols-1 lg:grid-cols-3 gap-3">
            <!-- Zone 1: Network and access -->
            <div class="flex flex-col gap-1.5 lg:pl-3 lg:border-l lg:border-light-outline-variant/60 lg:dark:border-dark-outline-variant/60">
              <div class="flex items-center gap-1.5 text-light-primary dark:text-dark-primary">
                <span class="material-symbols-outlined text-[15px]" aria-hidden="true">lan</span>
                <span class="font-label text-label-sm">{{ $t('setting.zoneNetwork') }}</span>
              </div>
              <div class="grid grid-cols-2 gap-1.5">
                <label class="flex flex-col gap-1">
                  <span :class="labelBase">{{ $t('setting.addr') }}</span>
                  <input v-model="settings.webListen" type="text" dir="ltr" placeholder="0.0.0.0" class="text-light-on-surface dark:text-dark-on-surface" :class="fieldBase">
                </label>
                <label class="flex flex-col gap-1">
                  <span :class="labelBase">{{ $t('setting.port') }}</span>
                  <input v-model.number="webPort" type="number" min="1" dir="ltr" class="text-light-on-surface dark:text-dark-on-surface tabular-nums" :class="fieldBase">
                </label>
                <label class="flex flex-col gap-1">
                  <span :class="labelBase">{{ $t('setting.webPath') }}</span>
                  <input v-model="settings.webPath" type="text" dir="ltr" placeholder="/app/" class="text-light-on-surface dark:text-dark-on-surface" :class="fieldBase">
                </label>
                <label class="flex flex-col gap-1">
                  <span :class="labelBase">{{ $t('setting.domain') }}</span>
                  <input v-model="settings.webDomain" type="text" dir="ltr" placeholder="panel.example.com" class="text-light-on-surface dark:text-dark-on-surface" :class="fieldBase">
                </label>
                <label class="flex flex-col gap-1 col-span-2">
                  <span :class="labelBase">{{ $t('setting.webUri') }}</span>
                  <input v-model="settings.webURI" type="text" dir="ltr" placeholder="https://panel.example.com:2053/app/" class="text-light-primary dark:text-dark-primary" :class="fieldBase">
                </label>
              </div>
            </div>

            <!-- Zone 2: SSL certificate and proxy -->
            <div class="flex flex-col gap-1.5 lg:pl-3 lg:border-l lg:border-light-outline-variant/60 lg:dark:border-dark-outline-variant/60">
              <div class="flex items-center justify-between gap-1.5">
                <div class="flex items-center gap-1.5 text-light-on-success-container dark:text-dark-success">
                  <span class="material-symbols-outlined text-[15px]" aria-hidden="true">verified_user</span>
                  <span class="font-label text-label-sm">{{ $t('setting.zoneSsl') }}</span>
                </div>
                <span class="px-1.5 py-0.5 rounded bg-light-success-container dark:bg-dark-success-container text-light-on-success-container dark:text-dark-on-success-container font-mono text-label-sm" dir="ltr">TLS</span>
              </div>
              <div class="flex flex-col gap-1.5">
                <label class="flex flex-col gap-1">
                  <span :class="labelBase">{{ $t('setting.sslKey') }}</span>
                  <input v-model="settings.webKeyFile" type="text" dir="ltr" class="text-light-on-surface dark:text-dark-on-surface" :class="fieldBase">
                </label>
                <label class="flex flex-col gap-1">
                  <span :class="labelBase">{{ $t('setting.sslCert') }}</span>
                  <input v-model="settings.webCertFile" type="text" dir="ltr" class="text-light-on-surface dark:text-dark-on-surface" :class="fieldBase">
                </label>
                <label class="flex flex-col gap-1">
                  <span :class="labelBase">{{ $t('setting.trustedProxies') }}</span>
                  <input v-model="settings.trustedProxies" type="text" dir="ltr" :title="$t('setting.trustedProxiesHint')" placeholder="127.0.0.0/8,::1/128" class="text-light-on-surface dark:text-dark-on-surface" :class="fieldBase">
                </label>
              </div>
            </div>

            <!-- Zone 3: Schedule and traffic -->
            <div class="flex flex-col gap-1.5">
              <div class="flex items-center justify-between gap-1.5">
                <div class="flex items-center gap-1.5 text-light-primary dark:text-dark-primary">
                  <span class="material-symbols-outlined text-[15px]" aria-hidden="true">schedule</span>
                  <span class="font-label text-label-sm">{{ $t('setting.zoneSchedule') }}</span>
                </div>
                <span class="font-mono text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant" dir="ltr">cron</span>
              </div>
              <div class="grid grid-cols-2 gap-1.5">
                <label class="flex flex-col gap-1">
                  <span :class="labelBase">{{ $t('setting.sessionAgeShort') }}</span>
                  <div class="field-unit">
                    <input v-model.number="sessionMaxAge" type="number" min="0" class="field-unit-input">
                    <span class="field-unit-suffix">{{ $t('date.m') }}</span>
                  </div>
                </label>
                <label class="flex flex-col gap-1">
                  <span :class="labelBase">{{ $t('setting.trafficAgeShort') }}</span>
                  <div class="field-unit">
                    <input v-model.number="trafficAge" type="number" min="0" class="field-unit-input">
                    <span class="field-unit-suffix">{{ $t('date.d') }}</span>
                  </div>
                </label>
                <label class="flex flex-col gap-1">
                  <span :class="labelBase">{{ $t('setting.statsBucketShort') }}</span>
                  <div class="field-unit">
                    <input v-model.number="statsBucketSeconds" type="number" min="1" :title="$t('setting.statsBucketSecondsHint')" class="field-unit-input">
                    <span class="field-unit-suffix">{{ $t('date.s') }}</span>
                  </div>
                </label>
                <label class="flex flex-col gap-1">
                  <span :class="labelBase">{{ $t('setting.globalResetShort') }}</span>
                  <input v-model="settings.globalReset" type="text" dir="ltr" :title="$t('setting.globalResetHint')" placeholder="0 0 * * *" class="text-light-on-surface dark:text-dark-on-surface" :class="fieldBase">
                </label>
                <label class="flex flex-col gap-1 col-span-2">
                  <span :class="labelBase">{{ $t('setting.timeLocShort') }}</span>
                  <input v-model="settings.timeLocation" type="text" dir="ltr" class="text-light-on-surface dark:text-dark-on-surface" :class="fieldBase">
                </label>
                <label class="flex flex-col gap-1 col-span-2">
                  <span :class="labelBase">{{ $t('setting.changesAge') }}</span>
                  <div class="field-unit">
                    <input v-model.number="changesAge" type="number" min="0" :title="$t('setting.changesAgeHint')" :disabled="!changesLog" class="field-unit-input">
                    <span class="field-unit-suffix">{{ $t('date.d') }}</span>
                  </div>
                </label>
              </div>
            </div>
          </div>
        </article>
      </section>

      <!-- TAB 2: Subscription -->
      <section id="panel-sub" v-show="tab === 't2'" role="tabpanel" class="settings-panel">
        <article class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-3 flex flex-col gap-2.5">
          <header class="flex flex-wrap items-center justify-between gap-2 pb-2 border-b border-light-outline-variant/60 dark:border-dark-outline-variant/60">
            <div class="flex items-center gap-2 min-w-0">
              <div class="w-7 h-7 shrink-0 rounded-lg bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-primary dark:text-dark-primary">
                <span class="material-symbols-outlined text-[16px]" aria-hidden="true">link</span>
              </div>
              <div class="flex items-center gap-2 min-w-0">
                <h2 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface truncate">{{ $t('setting.subTitle') }}</h2>
                <span class="hidden sm:inline-flex px-2 py-0.5 rounded-full bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant font-mono text-label-sm" dir="ltr" data-digits="latin">{{ settings.subPath || '/sub/' }}</span>
              </div>
            </div>

            <div class="flex flex-wrap items-center gap-1.5">
              <div
                role="switch"
                tabindex="0"
                :aria-checked="subEncode"
                :aria-label="$t('setting.subEncode')"
                class="inline-flex items-center gap-2 px-2.5 py-1 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
                @click="subEncode = !subEncode"
                @keydown.enter.prevent="subEncode = !subEncode"
                @keydown.space.prevent="subEncode = !subEncode"
              >
                <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('setting.subEncode') }}</span>
                <ToggleSwitch :model-value="subEncode" :label="$t('setting.subEncode')" @update:model-value="subEncode = $event" />
              </div>
              <div
                role="switch"
                tabindex="0"
                :aria-checked="subShowInfo"
                :aria-label="$t('setting.subInfo')"
                class="inline-flex items-center gap-2 px-2.5 py-1 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
                @click="subShowInfo = !subShowInfo"
                @keydown.enter.prevent="subShowInfo = !subShowInfo"
                @keydown.space.prevent="subShowInfo = !subShowInfo"
              >
                <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('setting.subInfo') }}</span>
                <ToggleSwitch :model-value="subShowInfo" :label="$t('setting.subInfo')" @update:model-value="subShowInfo = $event" />
              </div>
              <div
                role="switch"
                tabindex="0"
                :aria-checked="subRemarkPrefix"
                :aria-label="$t('setting.subRemarkPrefix')"
                class="inline-flex items-center gap-2 px-2.5 py-1 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
                @click="subRemarkPrefix = !subRemarkPrefix"
                @keydown.enter.prevent="subRemarkPrefix = !subRemarkPrefix"
                @keydown.space.prevent="subRemarkPrefix = !subRemarkPrefix"
              >
                <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('setting.subRemarkPrefix') }}</span>
                <ToggleSwitch :model-value="subRemarkPrefix" :label="$t('setting.subRemarkPrefix')" @update:model-value="subRemarkPrefix = $event" />
              </div>
              <div
                role="switch"
                tabindex="0"
                :aria-checked="subPage"
                :aria-label="$t('setting.subPage')"
                :title="$t('setting.subPageHint')"
                class="inline-flex items-center gap-2 px-2.5 py-1 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
                @click="subPage = !subPage"
                @keydown.enter.prevent="subPage = !subPage"
                @keydown.space.prevent="subPage = !subPage"
              >
                <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('setting.subPage') }}</span>
                <ToggleSwitch :model-value="subPage" :label="$t('setting.subPage')" @update:model-value="subPage = $event" />
              </div>
            </div>
          </header>

          <!-- 2-column unified form grid -->
          <div class="grid grid-cols-1 lg:grid-cols-2 gap-3">
            <!-- Zone 1: Subscription network and path -->
            <div class="flex flex-col gap-1.5 lg:pl-3 lg:border-l lg:border-light-outline-variant/60 lg:dark:border-dark-outline-variant/60">
              <div class="flex items-center gap-1.5 text-light-primary dark:text-dark-primary">
                <span class="material-symbols-outlined text-[15px]" aria-hidden="true">lan</span>
                <span class="font-label text-label-sm">{{ $t('setting.subZoneNetwork') }}</span>
              </div>
              <div class="grid grid-cols-2 gap-1.5">
                <label class="flex flex-col gap-1">
                  <span :class="labelBase">{{ $t('setting.addr') }}</span>
                  <input v-model="settings.subListen" type="text" dir="ltr" placeholder="0.0.0.0" class="text-light-on-surface dark:text-dark-on-surface" :class="fieldBase">
                </label>
                <label class="flex flex-col gap-1">
                  <span :class="labelBase">{{ $t('setting.port') }}</span>
                  <input v-model.number="subPort" type="number" min="1" dir="ltr" class="text-light-on-surface dark:text-dark-on-surface tabular-nums" :class="fieldBase">
                </label>
                <label class="flex flex-col gap-1">
                  <span :class="labelBase">{{ $t('setting.domain') }}</span>
                  <input v-model="settings.subDomain" type="text" dir="ltr" class="text-light-on-surface dark:text-dark-on-surface" :class="fieldBase">
                </label>
                <label class="flex flex-col gap-1">
                  <span :class="labelBase">{{ $t('setting.path') }}</span>
                  <input v-model="settings.subPath" type="text" dir="ltr" placeholder="/sub/" class="text-light-on-surface dark:text-dark-on-surface" :class="fieldBase">
                </label>
                <label class="flex flex-col gap-1">
                  <span :class="labelBase">{{ $t('setting.subUpdatesShort') }}</span>
                  <input v-model.number="subUpdates" type="number" min="0" dir="ltr" class="text-light-on-surface dark:text-dark-on-surface tabular-nums" :class="fieldBase">
                </label>
                <label class="flex flex-col gap-1 col-span-2">
                  <span :class="labelBase">{{ $t('setting.subUriShort') }}</span>
                  <input v-model="settings.subURI" type="text" dir="ltr" placeholder="https://panel.example.com:2096/sub/" class="text-light-primary dark:text-dark-primary" :class="fieldBase">
                </label>
              </div>
            </div>

            <!-- Zone 2: Certificate and HTTP headers -->
            <div class="flex flex-col gap-1.5">
              <div class="flex items-center gap-1.5 text-light-primary dark:text-dark-primary">
                <span class="material-symbols-outlined text-[15px]" aria-hidden="true">http</span>
                <span class="font-label text-label-sm">{{ $t('setting.subZoneHttp') }}</span>
              </div>
              <div class="flex flex-col gap-1.5">
                <label class="flex flex-col gap-1">
                  <span :class="labelBase">{{ $t('setting.sslKey') }}</span>
                  <input v-model="settings.subKeyFile" type="text" dir="ltr" class="text-light-on-surface dark:text-dark-on-surface" :class="fieldBase">
                </label>
                <label class="flex flex-col gap-1">
                  <span :class="labelBase">{{ $t('setting.sslCert') }}</span>
                  <input v-model="settings.subCertFile" type="text" dir="ltr" class="text-light-on-surface dark:text-dark-on-surface" :class="fieldBase">
                </label>
                <label class="flex flex-col gap-1">
                  <span :class="labelBase">{{ $t('setting.subCustomHeaders') }}</span>
                  <textarea
                    v-model="settings.subCustomHeaders"
                    rows="3"
                    dir="ltr"
                    :title="$t('setting.subCustomHeadersHint')"
                    placeholder="Profile-Title: S-UI&#10;Support-Url: https://example.com/"
                    class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm p-2 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                  ></textarea>
                </label>
              </div>
            </div>
          </div>
        </article>
      </section>

      <!-- TAB 3: JSON subscription -->
      <section id="panel-json" v-show="tab === 't3'" role="tabpanel" class="settings-panel">
        <SubJsonExtVue :settings="settings" />
      </section>

      <!-- TAB 4: CLASH subscription -->
      <section id="panel-clash" v-show="tab === 't4'" role="tabpanel" class="settings-panel">
        <SubClashExtVue :settings="settings" />
      </section>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { i18n } from '@/locales'
import { Ref, computed, inject, onMounted, ref } from 'vue'
import HttpUtils from '@/plugins/httputil'
import { FindDiff } from '@/plugins/utils'
import SubJsonExtVue from '@/components/SubJsonExt.vue'
import SubClashExtVue from '@/components/SubClashExt.vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import { push } from 'notivue'
import Data from '@/store/modules/data'
const tab = ref("t1")
const tabs = [
  { value: 't1', label: 'setting.interface' },
  { value: 't2', label: 'setting.sub' },
  { value: 't3', label: 'setting.jsonTab' },
  { value: 't4', label: 'setting.clashTab' },
]
const loading:Ref = inject('loading')?? ref(false)
const oldSettings = ref<Record<string, string>>({})

const fieldBase = 'w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary'
const labelBase = 'font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant'

const settings = ref({
	webListen: "",
	webDomain: "",
	webPort: "2095",
	webCertFile: "",
	webKeyFile: "",
  webPath: "/app/",
  webURI: "",
  trustedProxies: "127.0.0.0/8,::1/128",
	sessionMaxAge: "0",
  trafficAge: "30",
  statsBucketSeconds: "60",
	timeLocation: "Asia/Tehran",
  subListen: "",
	subPort: "2096",
	subPath: "/sub/",
	subDomain: "",
	subCertFile: "",
	subKeyFile: "",
	subUpdates: "12",
	subEncode: "true",
	subShowInfo: "false",
	subPage: "false",
	subRemarkPrefix: "true",
	subURI: "",
	subCustomHeaders: "",
  subJsonExt: "",
  subClashExt: "",
  subClashNoDefGrp: "false",
  subClashSprtAll: "false",
  subClashUdp: "false",
  globalReset: "",
  changesLog: "true",
  changesAge: "0",
})

// The panel settings, exactly as the block above spells them out.
type PanelSettings = typeof settings.value

onMounted(async () => {
  loading.value = true
  await loadData()
  loading.value = false
})

const loadData = async () => {
  loading.value = true
  const msg = await HttpUtils.get<PanelSettings>('api/settings')
  loading.value = false
  if (msg.success) {
    setData(msg.obj)
  }
}

const setData = (data: PanelSettings) => {
  settings.value = data
  oldSettings.value = { ...data }
}

const save = async () => {
  loading.value = true
  // Only what this form changed. Posting the whole form wrote back every value
  // it was loaded with, so a page left open across a restore -- or in another
  // tab -- silently undid whatever had changed since (#1374).
  const changed = FindDiff.changed(settings.value, oldSettings.value)
  const msg = await HttpUtils.post<{ settings: PanelSettings }>('api/save', { object: 'settings', action: 'set', data: JSON.stringify(changed) })
  if (msg.success) {
    push.success({
      title: i18n.global.t('success'),
      duration: 5000,
      message: i18n.global.t('actions.set') + " " + i18n.global.t('pages.settings')
    })
    setData(msg.obj.settings)
  }
  loading.value = false
}

const maintenance = computed((): boolean => Data().maintenance)

// Stopping the core is deliberate downtime for every user, so it is confirmed
// rather than done on a single click.
const toggleMaintenance = async () => {
  const turningOn = !maintenance.value
  if (turningOn && !confirm(i18n.global.t('setting.maintenanceConfirm'))) return

  loading.value = true
  const msg = await HttpUtils.post('api/maintenance', { enable: turningOn })
  if (msg.success) {
    Data().maintenance = turningOn
    push.success({
      title: i18n.global.t('success'),
      duration: 5000,
      message: i18n.global.t(turningOn ? 'setting.maintenanceOn' : 'setting.maintenanceOff')
    })
  }
  loading.value = false
}

const sleep = (ms: number) => new Promise(resolve => setTimeout(resolve, ms))

const restartApp = async () => {
  loading.value = true
  const msg = await HttpUtils.post('api/restartApp',{})
  if (msg.success) {
    let url = settings.value.webURI
    if (url !== "") {
      const isTLS = settings.value.webCertFile !== "" || settings.value.webKeyFile !== ""
      url = buildURL(settings.value.webDomain,settings.value.webPort.toString(),isTLS, settings.value.webPath)
    }
    await sleep(3000)
    window.location.replace(url)
  }
  loading.value = false
}

const buildURL = (host: string, port: string, isTLS: boolean, path: string) => {
  if (!host || host.length == 0) host = window.location.hostname
  if (!port || port.length == 0) port = window.location.port

  const protocol = isTLS ? "https:" : "http:"

  if (port === "" || (isTLS && port === "443") || (!isTLS && port === "80")) {
      port = ""
  } else {
      port = `:${port}`
  }

  return `${protocol}//${host}${port}${path}settings`
}

const subEncode = computed({
  get: () => { return settings.value.subEncode == "true" },
  set: (v:boolean) => { settings.value.subEncode = v ? "true" : "false" }
})

const subShowInfo = computed({
  get: () => { return settings.value.subShowInfo == "true" },
  set: (v:boolean) => { settings.value.subShowInfo = v ? "true" : "false" }
})

const subRemarkPrefix = computed({
  get: () => { return settings.value.subRemarkPrefix == "true" },
  set: (v:boolean) => { settings.value.subRemarkPrefix = v ? "true" : "false" }
})

const subPage = computed({
  get: () => { return settings.value.subPage == "true" },
  set: (v:boolean) => { settings.value.subPage = v ? "true" : "false" }
})

const webPort = computed({
  get: () => { return settings.value.webPort.length>0 ? parseInt(settings.value.webPort) : 2095 },
  set: (v:number) => { settings.value.webPort = v>0 ? v.toString() : "2095" }
})

const sessionMaxAge = computed({
  get: () => { return settings.value.sessionMaxAge.length>0 ? parseInt(settings.value.sessionMaxAge) : 0 },
  set: (v:number) => { settings.value.sessionMaxAge = v>0 ? v.toString() : "0" }
})

const trafficAge = computed({
  get: () => { return settings.value.trafficAge.length>0 ? parseInt(settings.value.trafficAge) : 0 },
  set: (v:number) => { settings.value.trafficAge = v>0 ? v.toString() : "0" }
})

const changesLog = computed({
  get: () => { return settings.value.changesLog != "false" },
  set: (v:boolean) => { settings.value.changesLog = v ? "true" : "false" }
})

const changesAge = computed({
  get: () => { return settings.value.changesAge?.length>0 ? parseInt(settings.value.changesAge) : 0 },
  set: (v:number) => { settings.value.changesAge = v>0 ? Math.floor(v).toString() : "0" }
})

const statsBucketSeconds = computed({
  get: () => { return settings.value.statsBucketSeconds.length>0 ? parseInt(settings.value.statsBucketSeconds) : 60 },
  set: (v:number) => { settings.value.statsBucketSeconds = v>0 ? v.toString() : "60" }
})

const subPort = computed({
  get: () => { return settings.value.subPort.length>0 ? parseInt(settings.value.subPort) : 2096 },
  set: (v:number) => { settings.value.subPort = v>0 ? v.toString() : "2096" }
})

const subUpdates = computed({
  get: () => { return settings.value.subUpdates.length>0 ? parseInt(settings.value.subUpdates) : 12 },
  set: (v:number) => { settings.value.subUpdates = v>0 ? v.toString() : "12" }
})

const stateChange = computed(() => {
  return !FindDiff.deepCompare(settings.value,oldSettings.value)
})
</script>

<style scoped>
.field-unit {
  display: flex;
  align-items: center;
  min-height: 36px;
  border-radius: 0.5rem;
  border: 1px solid var(--sui-outline-variant);
  background: var(--sui-surface-low);
  overflow: hidden;
  transition: border-color 150ms ease, box-shadow 150ms ease;
}
.field-unit:focus-within {
  border-color: var(--sui-primary);
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--sui-primary) 35%, transparent);
}
.field-unit-input {
  height: 100%;
  flex: 1;
  min-width: 0;
  border: 0;
  background: transparent;
  color: var(--sui-on-surface);
  font-family: 'Vazirmatn', system-ui, sans-serif;
  font-size: 13px;
  line-height: 20px;
  font-variant-numeric: tabular-nums;
  padding: 0 10px;
  outline: none;
}
.field-unit-input:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}
.field-unit-suffix {
  height: 100%;
  display: flex;
  align-items: center;
  padding: 0 10px;
  border-inline-start: 1px solid var(--sui-outline-variant);
  font-family: 'Vazirmatn', system-ui, sans-serif;
  font-size: 12px;
  line-height: 16px;
  font-weight: 500;
  color: var(--sui-on-surface-variant);
}
</style>
