<template>
  <HttpClientVue
    v-model="httpClientModal.visible"
    :visible="httpClientModal.visible"
    :index="httpClientModal.index"
    :data="httpClientModal.data"
    :tags="httpClientTags"
    @close="httpClientModal.visible = false"
    @save="saveHttpClient"
  />

  <div class="-mx-gutter-md lg:-mx-gutter-xl -mt-gutter-md lg:-mt-gutter-xl -mb-28 lg:-mb-gutter-xl px-3 lg:px-4 pt-3 lg:pt-4 pb-20 lg:pb-4 flex flex-col">
    <div class="flex flex-col gap-2">
      <!-- Row 1: compact toolbar with section filters -->
      <section :aria-label="$t('pages.basics')" class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2 flex flex-col lg:flex-row lg:items-center lg:justify-between gap-2">
        <div class="flex flex-wrap items-center gap-1.5 flex-1 min-w-0 w-full lg:w-auto">
          <button
            type="button"
            :disabled="isSaved || loading"
            class="inline-flex items-center justify-center gap-1.5 px-3 py-1.5 rounded-lg transition-all shrink-0 sui-btn"
            :class="(isSaved || loading)
              ? 'border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant opacity-60 cursor-not-allowed'
              : 'bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 cursor-pointer'"
            @click="saveConfig"
          >
            <svg v-if="loading" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
            <span v-else class="material-symbols-outlined text-[16px]" aria-hidden="true">save</span>
            <span class="font-label text-label-lg">{{ $t('actions.save') }}</span>
          </button>

          <button
            type="button"
            class="inline-flex items-center justify-center gap-1.5 px-2.5 py-1.5 rounded-lg bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container hover:opacity-90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary transition-opacity cursor-pointer shrink-0 sui-btn"
            @click="showHttpClientModal(-1)"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">add_circle</span>
            <span class="font-label text-label-lg">{{ $t('basic.httpClient.title') }}</span>
          </button>

          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant truncate">
            {{ isSaved ? $t('basic.subtitle') : $t('basic.unsaved') }}
          </span>
        </div>

        <div class="flex items-center gap-1 overflow-x-auto w-full lg:w-auto shrink-0">
          <button
            type="button"
            class="sui-pill"
            :class="{ 'sui-pill-active': activeFilter === 'all' }"
            :aria-pressed="activeFilter === 'all'"
            @click="activeFilter = 'all'"
          >{{ $t('all') }} (4)</button>
          <button
            type="button"
            class="sui-pill"
            :class="{ 'sui-pill-active': activeFilter === 'log' }"
            :aria-pressed="activeFilter === 'log'"
            @click="activeFilter = 'log'"
          >{{ $t('basic.log.title') }}</button>
          <button
            type="button"
            class="sui-pill"
            :class="{ 'sui-pill-active': activeFilter === 'ntp' }"
            :aria-pressed="activeFilter === 'ntp'"
            dir="ltr"
            @click="activeFilter = 'ntp'"
          >NTP</button>
          <button
            type="button"
            class="sui-pill"
            :class="{ 'sui-pill-active': activeFilter === 'http' }"
            :aria-pressed="activeFilter === 'http'"
            @click="activeFilter = 'http'"
          >{{ $t('basic.httpClient.title') }}</button>
          <button
            type="button"
            class="sui-pill"
            :class="{ 'sui-pill-active': activeFilter === 'exp' }"
            :aria-pressed="activeFilter === 'exp'"
            dir="ltr"
            @click="activeFilter = 'exp'"
          >Experimental</button>
        </div>
      </section>

      <!-- Row 2: summary strip -->
      <section :aria-label="$t('pages.basics')" class="grid grid-cols-2 lg:grid-cols-4 gap-2">
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('basic.logLevel') }}</span>
          <span class="font-mono text-label-lg text-light-primary dark:text-dark-primary tabular-nums shrink-0" dir="ltr" data-digits="latin">{{ appConfig.log?.level || '-' }}</span>
        </div>
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('basic.ntpSync') }}</span>
          <span
            class="font-label text-label-lg tabular-nums shrink-0"
            :class="enableNtp
              ? 'text-light-on-success-container dark:text-dark-success'
              : 'text-light-on-surface-variant dark:text-dark-on-surface-variant'"
          >{{ enableNtp ? $t('enable') : $t('disable') }}</span>
        </div>
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('basic.httpClient.title') }}</span>
          <span class="font-label text-label-lg text-light-on-surface dark:text-dark-on-surface tabular-nums shrink-0">{{ httpClients.length }} {{ $t('basic.httpCountUnit') }}</span>
        </div>
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('basic.expModules') }}</span>
          <span
            class="font-label text-label-lg tabular-nums shrink-0"
            :class="activeExpCount > 0
              ? 'text-light-on-success-container dark:text-dark-success'
              : 'text-light-on-surface-variant dark:text-dark-on-surface-variant'"
          >{{ $t('basic.expCount', { active: activeExpCount, total: 3 }) }}</span>
        </div>
      </section>

      <!-- Row 3: 2x2 dense basics bento tiles -->
      <section :aria-label="$t('pages.basics')" class="grid grid-cols-1 lg:grid-cols-2 gap-2 items-stretch">

        <!-- Tile 1: Logs -->
        <article
          v-show="activeFilter === 'all' || activeFilter === 'log'"
          data-section-card="log"
          class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col justify-between gap-2"
        >
          <header class="flex items-center justify-between gap-2">
            <div class="flex items-center gap-2 min-w-0">
              <div class="w-8 h-8 shrink-0 rounded-lg bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-primary dark:text-dark-primary">
                <span class="material-symbols-outlined text-[18px]" aria-hidden="true">article</span>
              </div>
              <div class="flex items-center gap-1.5 min-w-0">
                <h2 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface truncate">{{ $t('basic.log.title') }}</h2>
                <span class="shrink-0 px-1.5 py-0.5 rounded-md bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant font-mono text-label-sm" dir="ltr">Log</span>
              </div>
            </div>

            <span
              class="shrink-0 inline-flex items-center gap-1 px-2 py-0.5 rounded-full font-label text-label-sm"
              :class="!appConfig.log?.disabled
                ? 'bg-light-success-container dark:bg-dark-success-container text-light-on-success-container dark:text-dark-on-success-container'
                : 'bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant'"
            >
              <span
                class="w-1.5 h-1.5 rounded-full"
                :class="!appConfig.log?.disabled ? 'bg-light-success dark:bg-dark-success' : 'bg-light-outline dark:bg-dark-outline'"
                aria-hidden="true"
              ></span>
              <span>{{ appConfig.log?.disabled ? $t('disable') : $t('enable') }}</span>
            </span>
          </header>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-1.5">
            <div class="flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
              <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('disable') }}</span>
              <ToggleSwitch :model-value="!!appConfig.log?.disabled" :label="$t('disable')" @update:model-value="appConfig.log.disabled = $event" />
            </div>

            <div class="flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
              <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('basic.timestampShort') }}</span>
              <ToggleSwitch :model-value="!!appConfig.log?.timestamp" :label="$t('basic.timestampShort')" @update:model-value="appConfig.log.timestamp = $event" />
            </div>

            <div class="flex items-center justify-between gap-2 px-2.5 py-1 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
              <label for="log-level-select" class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('basic.log.level') }}</label>
              <div class="relative flex items-center flex-1 min-w-0 justify-end gap-1">
                <select
                  id="log-level-select"
                  :value="appConfig.log?.level ?? ''"
                  class="w-full max-w-[120px] rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm py-0.5 pl-6 pr-2 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                  dir="ltr"
                  @change="setLogLevel(($event.target as HTMLSelectElement).value)"
                >
                  <option value="">-</option>
                  <option v-for="l in levels" :key="l" :value="l">{{ l }}</option>
                </select>
                <button
                  type="button"
                  :aria-label="$t('basic.clearLogLevel')"
                  :title="$t('basic.clear')"
                  class="inline-flex items-center justify-center w-6 h-6 rounded-md text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-error dark:hover:text-dark-error cursor-pointer shrink-0"
                  @click="setLogLevel('')"
                >
                  <span class="material-symbols-outlined text-[15px]" aria-hidden="true">close</span>
                </button>
              </div>
            </div>

            <div class="flex items-center justify-between gap-2 px-2.5 py-1 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
              <label for="log-output-input" class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('basic.log.output') }}</label>
              <input
                id="log-output-input"
                v-model="appConfig.log.output"
                type="text"
                dir="ltr"
                placeholder="box.log"
                class="w-full max-w-[140px] rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline font-mono text-mono-sm px-2 py-0.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
              >
            </div>
          </div>
        </article>

        <!-- Tile 2: NTP -->
        <article
          v-show="activeFilter === 'all' || activeFilter === 'ntp'"
          data-section-card="ntp"
          class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col justify-between gap-2"
        >
          <header class="flex items-center justify-between gap-2">
            <div class="flex items-center gap-2 min-w-0">
              <div class="w-8 h-8 shrink-0 rounded-lg bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-primary dark:text-dark-primary">
                <span class="material-symbols-outlined text-[18px]" aria-hidden="true">schedule</span>
              </div>
              <div class="flex items-center gap-1.5 min-w-0">
                <h2 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface truncate" dir="ltr">NTP</h2>
                <span class="shrink-0 px-1.5 py-0.5 rounded-md bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant font-label text-label-sm">{{ $t('basic.ntpBadge') }}</span>
              </div>
            </div>

            <span
              class="shrink-0 inline-flex items-center gap-1 px-2 py-0.5 rounded-full font-label text-label-sm"
              :class="enableNtp
                ? 'bg-light-success-container dark:bg-dark-success-container text-light-on-success-container dark:text-dark-on-success-container'
                : 'bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant'"
            >
              <span
                class="w-1.5 h-1.5 rounded-full"
                :class="enableNtp ? 'bg-light-success dark:bg-dark-success' : 'bg-light-outline dark:bg-dark-outline'"
                aria-hidden="true"
              ></span>
              <span>{{ enableNtp ? $t('enable') : $t('disable') }}</span>
            </span>
          </header>

          <div class="flex flex-col gap-1.5">
            <div class="flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
              <div class="flex items-center gap-2 min-w-0">
                <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface shrink-0">{{ $t('enable') }}</span>
                <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant truncate">{{ $t('basic.ntpEnableDesc') }}</span>
              </div>
              <ToggleSwitch :model-value="enableNtp" :label="$t('enable')" @update:model-value="enableNtp = $event" />
            </div>

            <div class="grid grid-cols-1 sm:grid-cols-2 gap-1.5">
              <div class="flex items-center justify-between gap-2 px-2.5 py-1 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                <label for="ntp-server-input" class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('basic.ntpServer') }}</label>
                <input
                  id="ntp-server-input"
                  v-model="ntpServer"
                  type="text"
                  dir="ltr"
                  placeholder="time.apple.com"
                  class="w-full max-w-[140px] rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline font-mono text-mono-sm px-2 py-0.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                >
              </div>
              <div class="flex items-center justify-between gap-2 px-2.5 py-1 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                <label for="ntp-interval-input" class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('basic.ntpInterval') }}</label>
                <input
                  id="ntp-interval-input"
                  v-model="ntpInterval"
                  type="text"
                  dir="ltr"
                  placeholder="30m"
                  class="w-full max-w-[100px] rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline font-mono text-mono-sm px-2 py-0.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                >
              </div>
            </div>

            <Dial v-if="enableNtp && appConfig.ntp" :dial="appConfig.ntp" />
          </div>
        </article>

        <!-- Tile 3: Experimental -->
        <article
          v-show="activeFilter === 'all' || activeFilter === 'exp'"
          data-section-card="exp"
          class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col justify-between gap-2"
        >
          <header class="flex items-center justify-between gap-2">
            <div class="flex items-center gap-2 min-w-0">
              <div class="w-8 h-8 shrink-0 rounded-lg bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-primary dark:text-dark-primary">
                <span class="material-symbols-outlined text-[18px]" aria-hidden="true">science</span>
              </div>
              <div class="flex items-center gap-1.5 min-w-0">
                <h2 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface truncate" dir="ltr">Experimental</h2>
                <span class="shrink-0 px-1.5 py-0.5 rounded-md bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant font-label text-label-sm">{{ $t('basic.exp.title') }}</span>
              </div>
            </div>

            <span
              class="shrink-0 inline-flex items-center gap-1 px-2 py-0.5 rounded-full font-label text-label-sm tabular-nums"
              :class="activeExpCount > 0
                ? 'bg-light-success-container dark:bg-dark-success-container text-light-on-success-container dark:text-dark-on-success-container'
                : 'bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant'"
            >
              <span
                class="w-1.5 h-1.5 rounded-full"
                :class="activeExpCount > 0 ? 'bg-light-success dark:bg-dark-success' : 'bg-light-outline dark:bg-dark-outline'"
                aria-hidden="true"
              ></span>
              <span>{{ $t('basic.expCount', { active: activeExpCount, total: 3 }) }}</span>
            </span>
          </header>

          <div class="flex flex-col gap-1.5">
            <!-- Cache File -->
            <details class="group rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60 bg-light-surface-container-low dark:bg-dark-surface-container-low">
              <summary class="flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg cursor-pointer list-none">
                <div class="flex items-center gap-2 min-w-0">
                  <span class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface shrink-0" dir="ltr">Cache File</span>
                  <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant truncate">{{ $t('basic.expCacheDesc') }}</span>
                </div>
                <span class="shrink-0" @click.stop>
                  <ToggleSwitch :model-value="enableCacheFile" label="Cache File" @update:model-value="enableCacheFile = $event" />
                </span>
              </summary>
              <div v-if="appConfig.experimental.cache_file" class="px-2.5 pb-2.5 pt-1 grid grid-cols-1 sm:grid-cols-2 gap-gutter-md">
                <label class="flex flex-col gap-1.5">
                  <span class="sui-field-label">{{ $t('transport.path') }}</span>
                  <input v-model="appConfig.experimental.cache_file.path" type="text" dir="ltr" class="h-10 sui-field sui-field-soft">
                </label>
                <label class="flex flex-col gap-1.5">
                  <span class="sui-field-label">Cache ID</span>
                  <input v-model="appConfig.experimental.cache_file.cache_id" type="text" dir="ltr" class="h-10 sui-field sui-field-soft">
                </label>
                <div class="flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                  <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('basic.exp.storeFakeIp') }}</span>
                  <ToggleSwitch :model-value="!!appConfig.experimental.cache_file.store_fakeip" :label="$t('basic.exp.storeFakeIp')" @update:model-value="appConfig.experimental.cache_file.store_fakeip = $event" />
                </div>
                <div class="flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                  <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('basic.exp.storeDns') }}</span>
                  <ToggleSwitch :model-value="!!appConfig.experimental.cache_file.store_dns" :label="$t('basic.exp.storeDns')" @update:model-value="appConfig.experimental.cache_file.store_dns = $event" />
                </div>
              </div>
            </details>

            <!-- Clash API -->
            <details class="group rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60 bg-light-surface-container-low dark:bg-dark-surface-container-low">
              <summary class="flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg cursor-pointer list-none">
                <div class="flex items-center gap-2 min-w-0">
                  <span class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface shrink-0" dir="ltr">Clash API</span>
                  <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant truncate">{{ $t('basic.expClashDesc') }}</span>
                </div>
                <span class="shrink-0" @click.stop>
                  <ToggleSwitch :model-value="enableClashApi" label="Clash API" @update:model-value="enableClashApi = $event" />
                </span>
              </summary>
              <div v-if="appConfig.experimental.clash_api" class="px-2.5 pb-2.5 pt-1 grid grid-cols-1 sm:grid-cols-2 gap-gutter-md">
                <label class="flex flex-col gap-1.5">
                  <span class="sui-field-label">{{ $t('basic.exp.extController') }}</span>
                  <input v-model="appConfig.experimental.clash_api.external_controller" type="text" dir="ltr" placeholder="127.0.0.1:9090" class="h-10 sui-field sui-field-soft">
                </label>
                <label class="flex flex-col gap-1.5">
                  <span class="sui-field-label">{{ $t('basic.exp.secret') }}</span>
                  <input v-model="appConfig.experimental.clash_api.secret" type="text" dir="ltr" class="h-10 sui-field sui-field-soft">
                </label>
                <label class="flex flex-col gap-1.5">
                  <span class="sui-field-label">{{ $t('basic.exp.extUi') }}</span>
                  <input v-model="appConfig.experimental.clash_api.external_ui" type="text" dir="ltr" class="h-10 sui-field sui-field-soft">
                </label>
                <label class="flex flex-col gap-1.5">
                  <span class="sui-field-label">{{ $t('basic.exp.extUiDownloadUrl') }}</span>
                  <input v-model="appConfig.experimental.clash_api.external_ui_download_url" type="text" dir="ltr" class="h-10 sui-field sui-field-soft">
                </label>
                <label class="flex flex-col gap-1.5">
                  <span class="sui-field-label">{{ $t('basic.exp.extUiDownloadDetour') }}</span>
                  <select
                    :value="appConfig.experimental.clash_api.external_ui_download_detour ?? ''"
                    class="h-10 sui-field sui-field-soft"
                    @change="setClashDetour(($event.target as HTMLSelectElement).value)"
                  >
                    <option value="">-</option>
                    <option v-for="t in outboundTags" :key="t" :value="t">{{ t }}</option>
                  </select>
                </label>
                <label class="flex flex-col gap-1.5">
                  <span class="sui-field-label">{{ $t('basic.exp.defaultMode') }}</span>
                  <input v-model="appConfig.experimental.clash_api.default_mode" type="text" dir="ltr" class="h-10 sui-field sui-field-soft">
                </label>
                <label class="flex flex-col gap-1.5 sm:col-span-2">
                  <span class="sui-field-label">{{ $t('basic.exp.allowOrigin') }} {{ $t('commaSeparated') }}</span>
                  <input v-model="origin" type="text" dir="ltr" class="h-10 sui-field sui-field-soft">
                </label>
                <div class="sm:col-span-2 flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                  <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('basic.exp.allowPrivate') }}</span>
                  <ToggleSwitch :model-value="!!appConfig.experimental.clash_api.access_control_allow_private_network" :label="$t('basic.exp.allowPrivate')" @update:model-value="appConfig.experimental.clash_api.access_control_allow_private_network = $event" />
                </div>
              </div>
            </details>

            <!-- V2Ray API -->
            <details class="group rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60 bg-light-surface-container-low dark:bg-dark-surface-container-low">
              <summary class="flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg cursor-pointer list-none">
                <div class="flex items-center gap-2 min-w-0">
                  <span class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface shrink-0" dir="ltr">V2Ray API</span>
                  <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant truncate">{{ $t('basic.expV2rayDesc') }}</span>
                </div>
                <span class="shrink-0" @click.stop>
                  <ToggleSwitch :model-value="enableV2rayApi" label="V2Ray API" @update:model-value="enableV2rayApi = $event" />
                </span>
              </summary>
              <div v-if="appConfig.experimental.v2ray_api" class="px-2.5 pb-2.5 pt-1 flex flex-col gap-gutter-md">
                <div class="grid grid-cols-1 sm:grid-cols-2 gap-gutter-md">
                  <label class="flex flex-col gap-1.5">
                    <span class="sui-field-label">{{ $t('objects.listen') }}</span>
                    <input v-model="appConfig.experimental.v2ray_api.listen" type="text" dir="ltr" placeholder="127.0.0.1:8080" class="h-10 sui-field sui-field-soft">
                  </label>
                  <div class="flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                    <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('stats.enable') }}</span>
                    <ToggleSwitch :model-value="!!appConfig.experimental.v2ray_api.stats.enabled" :label="$t('stats.enable')" @update:model-value="appConfig.experimental.v2ray_api.stats.enabled = $event" />
                  </div>
                </div>
                <div v-if="appConfig.experimental.v2ray_api.stats.enabled" class="grid grid-cols-1 gap-gutter-md">
                  <MultiSelect
                    :model-value="appConfig.experimental.v2ray_api.stats.inbounds ?? []"
                    :items="inboundItems"
                    :label="$t('pages.inbounds')"
                    @update:model-value="appConfig.experimental.v2ray_api.stats.inbounds = $event as string[]"
                  />
                  <MultiSelect
                    :model-value="appConfig.experimental.v2ray_api.stats.outbounds ?? []"
                    :items="outboundItems"
                    :label="$t('pages.outbounds')"
                    @update:model-value="appConfig.experimental.v2ray_api.stats.outbounds = $event as string[]"
                  />
                  <MultiSelect
                    :model-value="appConfig.experimental.v2ray_api.stats.users ?? []"
                    :items="clientItems"
                    :label="$t('pages.clients')"
                    @update:model-value="appConfig.experimental.v2ray_api.stats.users = $event as string[]"
                  />
                </div>
              </div>
            </details>

            <!-- Debug -->
            <details class="group rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60 bg-light-surface-container-low dark:bg-dark-surface-container-low">
              <summary class="flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg cursor-pointer list-none">
                <div class="flex items-center gap-2 min-w-0">
                  <span class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface shrink-0" dir="ltr">Debug</span>
                  <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant truncate">{{ $t('basic.expDebugDesc') }}</span>
                </div>
                <span class="shrink-0" @click.stop>
                  <ToggleSwitch :model-value="enableDebug" label="Debug" @update:model-value="enableDebug = $event" />
                </span>
              </summary>
              <div v-if="appConfig.experimental.debug" class="px-2.5 pb-2.5 pt-1 grid grid-cols-1 sm:grid-cols-2 gap-gutter-md">
                <label class="flex flex-col gap-1.5">
                  <span class="sui-field-label">{{ $t('objects.listen') }}</span>
                  <input v-model="appConfig.experimental.debug.listen" type="text" dir="ltr" placeholder="127.0.0.1:6060" class="h-10 sui-field sui-field-soft">
                </label>
                <label class="flex flex-col gap-1.5">
                  <span class="sui-field-label">{{ $t('types.oomKiller.memoryLimit') }}</span>
                  <input v-model="debugMemoryLimit" type="text" dir="ltr" placeholder="200mb" class="h-10 sui-field sui-field-soft">
                </label>
                <label class="flex flex-col gap-1.5">
                  <span class="sui-field-label">{{ $t('basic.exp.gcPercent') }}</span>
                  <input
                    :value="debugGcPercent ?? ''"
                    type="number"
                    dir="ltr"
                    placeholder="100"
                    class="h-10 sui-field sui-field-soft tabular-nums"
                    @input="setGcPercent(($event.target as HTMLInputElement).value)"
                  >
                </label>
              </div>
            </details>
          </div>
        </article>

        <!-- Tile 4: HTTP Clients -->
        <article
          v-show="activeFilter === 'all' || activeFilter === 'http'"
          data-section-card="http"
          class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col justify-between gap-2"
        >
          <header class="flex items-center justify-between gap-2">
            <div class="flex items-center gap-2 min-w-0">
              <div class="w-8 h-8 shrink-0 rounded-lg bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-primary dark:text-dark-primary">
                <span class="material-symbols-outlined text-[18px]" aria-hidden="true">http</span>
              </div>
              <div class="flex items-center gap-1.5 min-w-0">
                <h2 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface truncate">{{ $t('basic.httpClient.title') }}</h2>
                <span class="shrink-0 px-1.5 py-0.5 rounded-md bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant font-label text-label-sm tabular-nums">{{ httpClients.length }} {{ $t('basic.httpCountUnit') }}</span>
                <a
                  :href="HTTP_CLIENT_DOC"
                  target="_blank"
                  rel="noopener noreferrer"
                  :aria-label="$t('docs')"
                  :title="$t('docs')"
                  class="w-6 h-6 shrink-0 rounded-full text-light-primary dark:text-dark-primary hover:bg-light-primary-container dark:hover:bg-dark-primary-container flex items-center justify-center transition-colors"
                >
                  <span class="material-symbols-outlined text-[15px]" aria-hidden="true">info</span>
                </a>
              </div>
            </div>

            <button
              type="button"
              class="shrink-0 inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container font-label text-label-sm hover:opacity-90 transition-opacity cursor-pointer"
              @click="showHttpClientModal(-1)"
            >
              <span class="material-symbols-outlined text-[15px]" aria-hidden="true">add</span>
              <span>{{ $t('actions.add') }}</span>
            </button>
          </header>

          <div class="overflow-x-auto rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
            <table class="w-full text-right border-collapse">
              <thead class="bg-light-surface-container-low dark:bg-dark-surface-container-low border-b border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                <tr>
                  <th class="px-2.5 py-1.5 font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('objects.tag') }}</th>
                  <th class="px-2.5 py-1.5 font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('basic.httpClient.version') }}</th>
                  <th class="px-2.5 py-1.5 font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('basic.httpClient.engine') }}</th>
                  <th class="px-2.5 py-1.5 font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('listen.detour') }}</th>
                  <th class="px-2.5 py-1.5 font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant text-left">{{ $t('basic.httpActions') }}</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-light-outline-variant/60 dark:divide-dark-outline-variant/60">
                <tr v-if="httpClients.length === 0">
                  <td colspan="5" class="px-3 py-4 text-center">
                    <div class="flex items-center justify-center gap-2">
                      <span class="material-symbols-outlined text-[18px] text-light-outline dark:text-dark-outline" aria-hidden="true">inbox</span>
                      <span class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('basic.httpClient.none') }}</span>
                    </div>
                  </td>
                </tr>
                <tr
                  v-for="(client, index) in httpClients"
                  :key="client.tag + ':' + index"
                  class="hover:bg-light-surface-container-low/70 dark:hover:bg-dark-surface-container-low/70"
                >
                  <td class="px-2.5 py-1.5 font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface" dir="ltr" data-digits="latin">{{ client.tag }}</td>
                  <td class="px-2.5 py-1.5 font-mono text-mono-sm text-light-primary dark:text-dark-primary" dir="ltr" data-digits="latin">{{ versionName(client.version) }}</td>
                  <td class="px-2.5 py-1.5 font-mono text-mono-sm text-light-on-surface-variant dark:text-dark-on-surface-variant" dir="ltr" data-digits="latin">{{ client.engine ?? '-' }}</td>
                  <td class="px-2.5 py-1.5 font-mono text-mono-sm text-light-on-surface-variant dark:text-dark-on-surface-variant" dir="ltr" data-digits="latin">{{ client.detour ?? '-' }}</td>
                  <td class="px-2.5 py-1.5 text-left">
                    <div class="inline-flex items-center gap-1">
                      <button
                        type="button"
                        :aria-label="$t('actions.edit') + ' ' + client.tag"
                        :title="$t('actions.edit')"
                        class="w-6 h-6 rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-primary dark:hover:text-dark-primary inline-flex items-center justify-center transition-colors cursor-pointer"
                        @click="showHttpClientModal(index)"
                      >
                        <span class="material-symbols-outlined text-[14px]" aria-hidden="true">edit</span>
                      </button>
                      <button
                        type="button"
                        :aria-label="$t('actions.del') + ' ' + client.tag"
                        :title="$t('actions.del')"
                        class="w-6 h-6 rounded-md bg-light-error-container dark:bg-dark-error-container text-light-on-error-container dark:text-dark-on-error-container inline-flex items-center justify-center hover:opacity-90 transition-opacity cursor-pointer"
                        @click="delHttpClient(index)"
                      >
                        <span class="material-symbols-outlined text-[14px]" aria-hidden="true">delete</span>
                      </button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </article>

      </section>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { HTTP_CLIENT_DOC } from '@/plugins/docs'
import Data from '@/store/modules/data'
import Dial from '@/components/Dial.vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import MultiSelect from '@/components/MultiSelect.vue'
import HttpClientVue from '@/layouts/modals/HttpClient.vue'
import { computed, ref, onBeforeMount } from 'vue'
import { Config, Ntp } from '@/types/config'
import { HttpClient } from '@/types/httpClient'
import { FindDiff } from '@/plugins/utils'

const oldConfig = ref({})
const loading = ref(false)
const activeFilter = ref('all')

const appConfig = computed((): Config => {
  return <Config> Data().config
})

onBeforeMount(async () => {
  loading.value = true
  while (Data().lastLoad == 0) {
    await new Promise(resolve => setTimeout(resolve, 100))
  }
  oldConfig.value = JSON.parse(JSON.stringify(Data().config))
  loading.value = false
})

// deepCompare returns true when both objects are equal, so the saved config
// means there is nothing to send.
const isSaved = computed(() => {
  return FindDiff.deepCompare(appConfig.value, oldConfig.value)
})

const saveConfig = async () => {
  loading.value = true
  const success = await Data().save("config", "set", appConfig.value)
  if (success) {
    oldConfig.value = JSON.parse(JSON.stringify(Data().config))
  }
  loading.value = false
}

const inboundTags = computed((): string[] => {
  return [...(Data().inbounds?.map(i => i.tag) ?? []), ...(Data().endpoints?.filter(e => e.listen_port > 0).map(e => e.tag) ?? [])]
})

const clientNames = computed((): string[] => {
  const clients = Data().clients
  return clients?.map(c => c.name)
})

const outboundTags = computed((): string[] => {
  return [...(Data().outbounds?.map(o => o.tag) ?? []), ...(Data().endpoints?.map(e => e.tag) ?? [])]
})

const inboundItems = computed(() => inboundTags.value.map(t => ({ title: t, value: t })))
const outboundItems = computed(() => outboundTags.value.map(t => ({ title: t, value: t })))
const clientItems = computed(() => clientNames.value.map(t => ({ title: t, value: t })))

const levels = ["trace", "debug", "info", "warn", "error", "fatal", "panic"]

// Shared HTTP clients live at the top level of the config, beside log and dns.
// Reading the list must not add the key: an unset list left behind by a read
// would make the untouched config look dirty.
const httpClients = computed((): HttpClient[] => appConfig.value.http_clients ?? [])

const httpClientTags = computed((): string[] => httpClients.value.map(c => c.tag))

const versionNames: Record<string, string> = { 0: 'Auto', 1: 'HTTP/1.1', 2: 'HTTP/2', 3: 'HTTP/3' }
const versionName = (version?: number): string => versionNames[version ?? 0] ?? 'Auto'

const httpClientModal = ref({ visible: false, index: -1, data: "" })

const showHttpClientModal = (index: number) => {
  httpClientModal.value.index = index
  httpClientModal.value.data = index == -1 ? '' : JSON.stringify(httpClients.value[index])
  httpClientModal.value.visible = true
}

const saveHttpClient = (data: HttpClient) => {
  if (!Array.isArray(appConfig.value.http_clients)) appConfig.value.http_clients = []
  if (httpClientModal.value.index == -1) appConfig.value.http_clients.push(data)
  else appConfig.value.http_clients[httpClientModal.value.index] = data
  httpClientModal.value.visible = false
}

const delHttpClient = (index: number) => { appConfig.value.http_clients?.splice(index, 1) }

const setLogLevel = (v: string) => {
  if (v) appConfig.value.log.level = v
  else delete appConfig.value.log.level
}

const setClashDetour = (v: string) => {
  const api = appConfig.value.experimental.clash_api
  if (!api) return
  if (v) api.external_ui_download_detour = v
  else delete api.external_ui_download_detour
}

const setGcPercent = (v: string) => {
  const debug = appConfig.value.experimental.debug
  if (!debug) return
  if (v.length > 0 && !Number.isNaN(Number(v))) debug.gc_percent = Number(v)
  else delete debug.gc_percent
}

// Keep the fields of a disabled NTP block while they are edited, so switching
// it back on restores what was typed instead of resetting it.
const ensureNtp = (): Ntp => {
  if (!appConfig.value.ntp) {
    appConfig.value.ntp = <Ntp>{ enabled: false, server: 'time.apple.com', server_port: 123, interval: '30m' }
  }
  return appConfig.value.ntp
}

const enableNtp = computed({
  get() { return appConfig.value.ntp?.enabled ?? false },
  set(v: boolean) {
    const ntp = ensureNtp()
    ntp.enabled = v
    if (v) {
      if (!ntp.server) ntp.server = 'time.apple.com'
      if (!ntp.server_port) ntp.server_port = 123
      if (!ntp.interval) ntp.interval = '30m'
    }
  }
})

const ntpServer = computed({
  get(): string { return appConfig.value.ntp?.server || 'time.apple.com' },
  set(v: string) { ensureNtp().server = v.trim() }
})

const ntpInterval = computed({
  get(): string { return appConfig.value.ntp?.interval || '30m' },
  set(v: string) {
    const ntp = ensureNtp()
    const interval = v.trim()
    if (interval) ntp.interval = interval
    else delete ntp.interval
  }
})

const enableCacheFile = computed({
  get() { return appConfig.value.experimental.cache_file?.enabled ?? false },
  set(v: boolean) {
    if (v) {
      appConfig.value.experimental.cache_file = { enabled: true }
    } else {
      delete appConfig.value.experimental.cache_file
    }
  }
})

const enableClashApi = computed({
  get() { return appConfig.value.experimental.clash_api != undefined },
  set(v: boolean) { appConfig.value.experimental.clash_api = v ? { external_controller: '127.0.0.1:9090' } : undefined }
})

const enableV2rayApi = computed({
  get() { return appConfig.value.experimental.v2ray_api != undefined },
  set(v: boolean) { appConfig.value.experimental.v2ray_api = v ? { listen: '127.0.0.1:8080', stats: { enabled: false, inbounds: [], outbounds: [], users: [] }} : undefined }
})

const enableDebug = computed({
  get() { return appConfig.value.experimental.debug != undefined },
  set(v: boolean) { appConfig.value.experimental.debug = v ? {} : undefined }
})

// The three modules the prototype's "x of 3" badge counts. Debug is kept as
// its own row so its fields stay reachable without changing that count.
const activeExpCount = computed((): number => {
  return [
    enableCacheFile.value,
    enableClashApi.value,
    enableV2rayApi.value,
  ].filter(Boolean).length
})

// sing-box rejects an empty memory_limit, so a cleared field drops the key.
const debugMemoryLimit = computed({
  get() { return appConfig.value.experimental.debug?.memory_limit ?? '' },
  set(v: string|null) {
    if (!appConfig.value.experimental.debug) return
    if (v) appConfig.value.experimental.debug.memory_limit = v
    else delete appConfig.value.experimental.debug.memory_limit
  }
})

const debugGcPercent = computed({
  get() { return appConfig.value.experimental.debug?.gc_percent },
  set(v: number|string|null) {
    if (!appConfig.value.experimental.debug) return
    if (typeof v == 'number') appConfig.value.experimental.debug.gc_percent = v
    else delete appConfig.value.experimental.debug.gc_percent
  }
})

const origin = computed({
  get() { return appConfig.value.experimental.clash_api?.access_control_allow_origin &&
    appConfig.value.experimental.clash_api.access_control_allow_origin.length > 0 ? appConfig.value.experimental.clash_api.access_control_allow_origin.join(',') : '' },
  set(v: string) {
    // Guarded on clash_api, not on the field itself. The old test required the
    // list to already exist, so the input silently discarded everything typed
    // into it until one was set some other way.
    if (!appConfig.value.experimental.clash_api) return
    appConfig.value.experimental.clash_api.access_control_allow_origin =
      v.length > 0 ? v.split(',').map(o => o.trim()).filter(o => o.length > 0) : undefined
  }
})
</script>
