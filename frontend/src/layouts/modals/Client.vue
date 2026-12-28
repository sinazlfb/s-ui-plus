<template>
  <div
    v-if="visible"
    role="dialog"
    aria-modal="true"
    aria-labelledby="client-modal-title"
    class="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-0 sm:p-4 bg-light-on-background/45 dark:bg-dark-background/75 backdrop-blur-xs"
    @click.self="closeModal"
  >
    <div class="w-full max-w-3xl max-h-[92vh] sm:max-h-[90vh] rounded-t-2xl sm:rounded-2xl sheet-animate bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-3 flex flex-col gap-2 shadow-xl overflow-hidden">
      <div class="w-10 h-1 rounded-full bg-light-outline-variant dark:bg-dark-outline-variant mx-auto mb-0.5 shrink-0 sm:hidden" />

      <!-- Compact header: title + inline enable switch + tabs + close -->
      <header class="flex flex-wrap items-center justify-between gap-2 pb-2 border-b border-light-outline-variant dark:border-dark-outline-variant shrink-0">
        <div class="flex items-center gap-2.5">
          <div class="w-7 h-7 shrink-0 rounded-lg bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-primary dark:text-dark-primary">
            <span class="material-symbols-outlined text-[17px]" aria-hidden="true">person_add</span>
          </div>
          <h2 id="client-modal-title" class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface">{{ $t('actions.' + title) + " " + $t('objects.client') }}</h2>

          <!-- Inline enable switch -->
          <div class="inline-flex items-center gap-1.5 px-2 py-1 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant">
            <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('enable') }}</span>
            <ToggleSwitch
              :model-value="client.enable"
              :label="$t('enable')"
              @update:model-value="client.enable = $event"
            />
          </div>
        </div>

        <div class="flex items-center gap-1.5">
          <!-- Segmented tabs: basics | config | links -->
          <div
            id="user-tabs"
            role="tablist"
            :aria-label="$t('objects.client')"
            class="inline-flex items-center p-0.5 rounded-lg bg-light-surface-container dark:bg-dark-surface-container border border-light-outline-variant dark:border-dark-outline-variant"
          >
            <button
              v-for="t in tabs"
              :key="t.value"
              type="button"
              role="tab"
              :aria-selected="tab === t.value"
              class="user-tab-btn px-2.5 py-1 rounded-md font-label text-label-sm transition-colors cursor-pointer"
              :class="tab === t.value
                ? 'bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary'
                : 'text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-on-surface dark:hover:text-dark-on-surface'"
              @click="tab = t.value"
            >
              {{ $t(t.label) }}
            </button>
          </div>

          <button
            type="button"
            :aria-label="$t('actions.close')"
            :title="$t('actions.close')"
            class="w-7 h-7 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-on-surface dark:hover:text-dark-on-surface flex items-center justify-center transition-colors cursor-pointer"
            @click="closeModal"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">close</span>
          </button>
        </div>
      </header>

      <!-- Modal body -->
      <div class="overflow-y-auto flex-1 flex flex-col gap-2">
        <div v-if="loading" class="flex flex-col gap-2">
          <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-2">
            <div class="h-9 rounded-lg bg-light-surface-container dark:bg-dark-surface-container-high animate-pulse" />
            <div class="h-9 rounded-lg bg-light-surface-container dark:bg-dark-surface-container-high animate-pulse" />
            <div class="h-9 rounded-lg bg-light-surface-container dark:bg-dark-surface-container-high animate-pulse" />
            <div class="h-9 rounded-lg bg-light-surface-container dark:bg-dark-surface-container-high animate-pulse" />
          </div>
          <div class="h-24 rounded-xl bg-light-surface-container dark:bg-dark-surface-container-high animate-pulse" />
          <div class="h-16 rounded-xl bg-light-surface-container dark:bg-dark-surface-container-high animate-pulse" />
        </div>

        <template v-else>
          <!-- TAB 1: basics -->
          <section v-show="tab === 't1'" id="panel-basic" :aria-label="$t('client.basics')" class="flex flex-col gap-2">
            <!-- Row 1: identity strip -->
            <div class="rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2.5 grid grid-cols-1 sm:grid-cols-2 gap-2 lg:grid-cols-4">
              <label for="usr-username" class="flex flex-col gap-1">
                <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('client.username') }}</span>
                <input
                  id="usr-username"
                  v-model="client.name"
                  type="text"
                  dir="ltr"
                  class="w-full h-9 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                >
              </label>
              <label for="usr-fullname" class="flex flex-col gap-1">
                <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('client.fullName') }}</span>
                <input
                  id="usr-fullname"
                  v-model="client.desc"
                  type="text"
                  :placeholder="$t('client.desc')"
                  class="w-full h-9 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-body text-body-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-on-surface-variant/60 dark:placeholder:text-dark-on-surface-variant/60 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                >
              </label>
              <label for="usr-group" class="flex flex-col gap-1">
                <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('client.group') }}</span>
                <input
                  id="usr-group"
                  v-model="client.group"
                  type="text"
                  list="client-group-options"
                  :placeholder="$t('client.group') + '...'"
                  class="w-full h-9 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-body text-body-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-on-surface-variant/60 dark:placeholder:text-dark-on-surface-variant/60 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                >
                <datalist id="client-group-options">
                  <option v-for="g in groupItems" :key="g" :value="g"></option>
                </datalist>
              </label>
              <label for="usr-display" class="flex flex-col gap-1">
                <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('client.remark') }}</span>
                <input
                  id="usr-display"
                  v-model="client.remark"
                  type="text"
                  :placeholder="$t('client.remark')"
                  class="w-full h-9 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-body text-body-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-on-surface-variant/60 dark:placeholder:text-dark-on-surface-variant/60 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                >
              </label>
            </div>

            <!-- Row 2: quota, expiry and inline behaviour switches -->
            <div class="rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col gap-2">
              <div class="grid grid-cols-1 md:grid-cols-2 gap-2">
                <div class="grid grid-cols-2 gap-2">
                  <label for="usr-volume" class="flex flex-col gap-1">
                    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('stats.volume') }}</span>
                    <div class="relative flex items-center">
                      <input
                        id="usr-volume"
                        v-model.number="Volume"
                        type="number"
                        dir="ltr"
                        min="0"
                        class="w-full h-9 pe-10 ps-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                      >
                      <span class="absolute end-2.5 font-mono text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant pointer-events-none" dir="ltr">GiB</span>
                    </div>
                  </label>
                  <DatePick
                    v-if="!(client.delayStart && !client.autoReset)"
                    input-id="usr-expiry"
                    :expiry="expDate"
                    @submit="setDate"
                  />
                </div>

                <div class="grid grid-cols-2 gap-2 items-end">
                  <div class="rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant h-9 px-2.5 flex items-center justify-between gap-2" :class="{ 'opacity-55': usageTotal > 0 }">
                    <span class="min-w-0 font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('client.delayStart') }}</span>
                    <ToggleSwitch
                      :model-value="delayStart"
                      :disabled="usageTotal > 0"
                      :label="$t('client.delayStart')"
                      @update:model-value="delayStart = $event"
                    />
                  </div>
                  <div class="rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant h-9 px-2.5 flex items-center justify-between gap-2">
                    <span class="min-w-0 font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('client.autoReset') }}</span>
                    <ToggleSwitch
                      :model-value="autoReset"
                      :label="$t('client.autoReset')"
                      @update:model-value="autoReset = $event"
                    />
                  </div>
                </div>
              </div>
              <div v-if="client.autoReset || client.delayStart" class="grid grid-cols-1 md:grid-cols-2 gap-2">
                <label for="usr-reset-days" class="flex flex-col gap-1 md:col-start-2">
                  <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('client.resetDays') }}</span>
                  <input
                    id="usr-reset-days"
                    v-model.number="resetDays"
                    type="number"
                    dir="ltr"
                    min="1"
                    class="w-full h-9 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                  >
                </label>
              </div>
            </div>

            <!-- Usage of an existing client -->
            <template v-if="id > 0">
              <div class="rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col gap-1.5">
                <div class="flex items-center justify-between gap-2">
                  <span class="min-w-0 font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">
                    {{ $t('stats.usage') }}: {{ total }}<sup v-if="percent > 0" dir="ltr">({{ percent }}%)</sup>
                  </span>
                  <button
                    type="button"
                    :aria-label="$t('reset')"
                    :title="$t('reset')"
                    class="w-7 h-7 shrink-0 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-primary dark:hover:text-dark-primary flex items-center justify-center transition-colors cursor-pointer"
                    @click="resetUsage"
                  >
                    <span class="material-symbols-outlined text-[16px]" aria-hidden="true">restart_alt</span>
                  </button>
                </div>
                <div v-if="client.volume > 0" class="w-full h-1.5 rounded-full bg-light-surface-container-high dark:bg-dark-surface-container-high overflow-hidden">
                  <div class="h-full rounded-full transition-all" :style="{ width: percentBar + '%', background: percentBg }" />
                </div>
                <div class="flex items-center gap-4 font-mono text-mono-sm">
                  <span class="inline-flex items-center gap-1 text-light-warning dark:text-dark-warning">
                    <span class="material-symbols-outlined text-[16px]" aria-hidden="true">arrow_upward</span>{{ up }}
                  </span>
                  <span class="inline-flex items-center gap-1 text-light-success dark:text-dark-success">
                    <span class="material-symbols-outlined text-[16px]" aria-hidden="true">arrow_downward</span>{{ down }}
                  </span>
                </div>
              </div>
              <div v-if="client.autoReset" class="grid grid-cols-1 sm:grid-cols-2 gap-2">
                <div class="rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col gap-1">
                  <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('client.nextReset') }}</span>
                  <span class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface" dir="ltr">{{ nextResetFormatted }}</span>
                </div>
                <div class="rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col gap-1">
                  <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('main.stats.totalUsage') }}</span>
                  <div class="flex items-center gap-4 font-mono text-mono-sm">
                    <span class="inline-flex items-center gap-1 text-light-warning dark:text-dark-warning">
                      <span class="material-symbols-outlined text-[16px]" aria-hidden="true">arrow_upward</span>{{ totalUp }}
                    </span>
                    <span class="inline-flex items-center gap-1 text-light-success dark:text-dark-success">
                      <span class="material-symbols-outlined text-[16px]" aria-hidden="true">arrow_downward</span>{{ totalDown }}
                    </span>
                  </div>
                </div>
              </div>
            </template>

            <!-- Row 3: inbound tags of every server, all in the one field -->
            <div class="rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col gap-1.5">
              <div class="flex items-center justify-between gap-2">
                <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('client.inboundTags') }}</span>
                <button
                  v-if="hasAvailableTags"
                  type="button"
                  class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-primary dark:hover:text-dark-primary font-label text-label-sm transition-colors cursor-pointer"
                  @click="setAllInbounds"
                >
                  <span class="material-symbols-outlined text-[14px]" aria-hidden="true">select_all</span>
                  <span>{{ $t('all') }}</span>
                </button>
              </div>
              <div class="rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-1.5 flex flex-wrap items-center gap-1.5">
                <button
                  v-for="tag in tagItems"
                  :key="tag.key"
                  type="button"
                  :aria-pressed="isSelected(tag.node, tag.value)"
                  class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full font-mono text-label-sm cursor-pointer transition-colors"
                  :class="isSelected(tag.node, tag.value)
                    ? 'bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container'
                    : 'bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface-variant dark:text-dark-on-surface-variant'"
                  dir="ltr"
                  @click="toggleTag(tag.node, tag.value)"
                >
                  <span data-digits="latin">{{ tag.title }}</span>
                  <span v-if="tag.node > 0 && tag.nodeName" class="font-label text-label-sm opacity-70 truncate max-w-[6rem]" dir="auto" data-digits="latin">{{ tag.nodeName }}</span>
                  <span v-if="isSelected(tag.node, tag.value)" class="material-symbols-outlined text-[13px]" aria-hidden="true">check</span>
                </button>
              </div>
            </div>
          </section>

          <!-- TAB 2: config (auth values per protocol) -->
          <section v-show="tab === 't2'" id="panel-config" :aria-label="$t('client.credentialsHint')" class="flex flex-col gap-2">
            <div class="flex items-center justify-between gap-2">
              <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('client.credentialsHint') }}</span>
              <button
                type="button"
                class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg border border-light-primary dark:border-dark-primary text-light-primary dark:text-dark-primary hover:bg-light-primary-container dark:hover:bg-dark-primary-container font-label text-label-sm transition-colors cursor-pointer"
                @click="shuffle()"
              >
                <span class="material-symbols-outlined text-[14px]" aria-hidden="true">refresh</span>
                <span>{{ $t('reset') + ' - ' + $t('all') }}</span>
              </button>
            </div>

            <div class="rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2 grid grid-cols-1 md:grid-cols-2 gap-1.5">
              <div
                v-for="key in Object.keys(clientConfig)"
                :key="key"
                class="rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-1.5 flex items-center gap-1.5"
              >
                <span
                  class="shrink-0 font-mono text-label-sm text-light-on-surface dark:text-dark-on-surface px-1 truncate"
                  :class="key == 'vless' ? 'w-14' : 'w-24'"
                  dir="ltr"
                  data-digits="latin"
                >{{ key }}</span>
                <input
                  v-if="clientConfig[key].password != undefined"
                  :value="String(clientConfig[key].password ?? '')"
                  type="text"
                  dir="ltr"
                  placeholder="Password"
                  :aria-label="key + ' Password'"
                  class="flex-1 min-w-0 px-2 py-1 rounded-md bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                  @input="setCred(key, 'password', ($event.target as HTMLInputElement).value)"
                >
                <input
                  v-if="clientConfig[key].uuid != undefined"
                  :value="String(clientConfig[key].uuid ?? '')"
                  type="text"
                  dir="ltr"
                  placeholder="UUID"
                  :aria-label="key + ' UUID'"
                  class="flex-1 min-w-0 px-2 py-1 rounded-md bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                  @input="setCred(key, 'uuid', ($event.target as HTMLInputElement).value)"
                >
                <select
                  v-if="key == 'vless'"
                  :value="String(clientConfig[key].flow ?? '')"
                  dir="ltr"
                  data-digits="latin"
                  :aria-label="key + ' Flow'"
                  class="w-28 shrink-0 px-1.5 py-1 rounded-md bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-label-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                  @change="setCred(key, 'flow', ($event.target as HTMLSelectElement).value)"
                >
                  <option value="xtls-rprx-vision">xtls-rprx-vision</option>
                  <option value="">none</option>
                  <option
                    v-if="String(clientConfig[key].flow ?? '') != 'xtls-rprx-vision' && String(clientConfig[key].flow ?? '') != ''"
                    :value="String(clientConfig[key].flow ?? '')"
                  >{{ clientConfig[key].flow }}</option>
                </select>
                <input
                  v-if="key == 'hysteria'"
                  :value="String(clientConfig[key].auth_str ?? '')"
                  type="text"
                  dir="ltr"
                  placeholder="Auth"
                  :aria-label="key + ' Auth'"
                  class="flex-1 min-w-0 px-2 py-1 rounded-md bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                  @input="setCred(key, 'auth_str', ($event.target as HTMLInputElement).value)"
                >
                <input
                  v-if="key == 'snell'"
                  :value="String(clientConfig[key].userkey ?? '')"
                  type="text"
                  dir="ltr"
                  placeholder="User Key"
                  :aria-label="key + ' User Key'"
                  class="flex-1 min-w-0 px-2 py-1 rounded-md bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                  @input="setCred(key, 'userkey', ($event.target as HTMLInputElement).value)"
                >
                <button
                  type="button"
                  :aria-label="$t('reset') + ' ' + key"
                  :title="$t('reset')"
                  class="p-1 rounded-md text-light-primary dark:text-dark-primary hover:bg-light-primary-container dark:hover:bg-dark-primary-container shrink-0 cursor-pointer"
                  @click="shuffle(key)"
                >
                  <span class="material-symbols-outlined text-[15px]" aria-hidden="true">refresh</span>
                </button>
              </div>
            </div>
          </section>

          <!-- TAB 3: links -->
          <section v-show="tab === 't3'" id="panel-links" :aria-label="$t('client.links')" class="flex flex-col gap-2">
            <div class="rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-dashed border-light-outline-variant dark:border-dark-outline-variant p-4 flex flex-col items-center justify-center gap-3 text-center">
              <p class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('client.linksHint') }}</p>
              <div class="flex flex-wrap items-center justify-center gap-2">
                <button
                  type="button"
                  class="inline-flex items-center justify-center gap-1.5 px-3 py-1.5 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 transition-opacity cursor-pointer"
                  @click="extLinks.push({ type: 'external', uri: '' })"
                >
                  <span class="material-symbols-outlined text-[16px]" aria-hidden="true">link</span>
                  <span class="font-label text-label-lg">{{ $t('actions.add') }} {{ $t('client.external') }}</span>
                </button>
                <button
                  type="button"
                  class="inline-flex items-center justify-center gap-1.5 px-3 py-1.5 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 transition-opacity cursor-pointer"
                  @click="subLinks.push({ type: 'sub', uri: '' })"
                >
                  <span class="material-symbols-outlined text-[16px]" aria-hidden="true">rss_feed</span>
                  <span class="font-label text-label-lg">{{ $t('actions.add') }} {{ $t('client.sub') }}</span>
                </button>
              </div>
            </div>

            <!-- Local links (read-only) -->
            <div v-if="links.length > 0" class="flex flex-col gap-1.5">
              <div
                v-for="(lnk, index) in links"
                :key="index"
                class="flex items-center gap-2 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant px-2.5 py-1.5"
              >
                <span class="font-mono text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant tabular-nums" dir="ltr">{{ index + 1 }}</span>
                <span class="flex-1 min-w-0 font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface break-all" dir="ltr" data-digits="latin">{{ lnk.uri }}</span>
              </div>
            </div>

            <!-- External links -->
            <div v-if="extLinks.length > 0" class="flex flex-col gap-1.5">
              <div
                v-for="(lnk, index) in extLinks"
                :key="'e' + index"
                class="rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-1.5 flex items-center gap-1.5"
              >
                <label class="flex flex-col gap-1 flex-1 min-w-0">
                  <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('client.external') }} {{ index + 1 }}</span>
                  <input
                    v-model="lnk.uri"
                    type="text"
                    dir="ltr"
                    placeholder="<protocol>://<data>"
                    class="w-full px-2 py-1 rounded-md bg-light-surface dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                  >
                </label>
                <button
                  type="button"
                  :aria-label="$t('actions.del')"
                  :title="$t('actions.del')"
                  class="p-1 rounded-md text-light-error dark:text-dark-error hover:bg-light-error-container dark:hover:bg-dark-error-container shrink-0 cursor-pointer"
                  @click="extLinks.splice(index, 1)"
                >
                  <span class="material-symbols-outlined text-[15px]" aria-hidden="true">delete</span>
                </button>
              </div>
            </div>

            <!-- Subscriptions -->
            <div v-if="subLinks.length > 0" class="flex flex-col gap-1.5">
              <div
                v-for="(lnk, index) in subLinks"
                :key="'s' + index"
                class="rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-1.5 flex items-center gap-1.5"
              >
                <label class="flex flex-col gap-1 flex-1 min-w-0">
                  <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('client.sub') }} {{ index + 1 }}</span>
                  <input
                    v-model="lnk.uri"
                    type="text"
                    dir="ltr"
                    placeholder="http[s]://<domain>[:]<port>/<path>"
                    class="w-full px-2 py-1 rounded-md bg-light-surface dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                  >
                </label>
                <button
                  type="button"
                  :aria-label="$t('actions.del')"
                  :title="$t('actions.del')"
                  class="p-1 rounded-md text-light-error dark:text-dark-error hover:bg-light-error-container dark:hover:bg-dark-error-container shrink-0 cursor-pointer"
                  @click="subLinks.splice(index, 1)"
                >
                  <span class="material-symbols-outlined text-[15px]" aria-hidden="true">delete</span>
                </button>
              </div>
            </div>
          </section>
        </template>
      </div>

      <!-- Compact footer -->
      <footer class="pt-2 border-t border-light-outline-variant dark:border-dark-outline-variant flex items-center justify-between gap-2 shrink-0">
        <div class="flex items-center gap-2">
          <button
            type="button"
            :disabled="loading"
            class="inline-flex items-center justify-center gap-2 px-4 py-1.5 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary font-label text-label-lg hover:opacity-90 transition-opacity cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
            @click="saveChanges"
          >
            <svg v-if="loading" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
            <span class="font-label text-label-lg">{{ $t('actions.save') }}</span>
          </button>
          <button
            type="button"
            class="px-3 py-1.5 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface-variant dark:text-dark-on-surface-variant hover:bg-light-surface-container dark:hover:bg-dark-surface-container-high font-label text-label-lg transition-colors cursor-pointer"
            @click="closeModal"
          >
            <span class="font-label text-label-lg">{{ $t('actions.close') }}</span>
          </button>
        </div>
        <span id="modal-summary-pill" class="px-2.5 py-1 rounded-full bg-light-surface-container dark:bg-dark-surface-container border border-light-outline-variant dark:border-dark-outline-variant font-mono text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant tabular-nums truncate" dir="ltr" data-digits="latin">{{ client.name }}</span>
      </footer>
    </div>
  </div>
</template>

<script lang="ts">
import { createClient, randomConfigs, updateConfigs, Client, Link, shuffleConfigs } from '@/types/clients'
import DatePick from '@/components/DateTime.vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import { HumanReadable } from '@/plugins/utils'
import HttpUtils from '@/plugins/httputil'
import Data from '@/store/modules/data'
import { locale } from '@/locales'
import type { PropType } from 'vue'

// The per-protocol credentials of a client. The type is internal to
// @/types/clients, so it is taken from what builds one.
type ClientConfig = ReturnType<typeof randomConfigs>

// An inbound the client can be attached to, as the parent lists them.
interface InboundTag {
  title: string
  value: number
}

// The inbounds of one server: this server's when node is 0, else a node's.
interface TagGroup {
  node: number
  title: string
  tags: InboundTag[]
}

// One pill of the inbound field: an inbound with the server it lives on, so
// the local inbounds and the nodes' all sit in the one list.
interface TagItem extends InboundTag {
  node: number
  nodeName: string
  key: string
}

// Where one client of the user lives: on this server when node is 0, else on
// the node with that id. id is the client's own id on that server.
interface ClientTarget {
  node: number
  id: number
  inbounds: number[]
}

export default {
  components: { DatePick, ToggleSwitch },
  props: {
    visible: { type: Boolean, required: true },
    // The local client's id; 0 when the user has no client on this server.
    id: { type: Number, required: true },
    // The user's name: the same name is the same user on every server, so
    // the clients of the nodes they live on are found by it.
    name: { type: String, default: '' },
    inboundTags: { type: Array as PropType<InboundTag[]>, required: true },
    groups: { type: Array as PropType<string[]>, required: true },
  },
  emits: ['close'],
  data() {
    return {
      client: createClient(),
      title: "add",
      loading: false,
      tab: "t1",
      // The inbounds picked on each server, by server (0 is this one).
      selected: <Record<number, number[]>>{},
      // The local client's id being edited; 0 when the user has none here.
      localId: 0,
      // The client's id of the user on each node, for the nodes they live on.
      nodeOrigins: <Record<number, number>>{},
      clientConfig: <ClientConfig>{},
      links: <Link[]>[],
      extLinks: <Link[]>[],
      subLinks: <Link[]>[],
      // The traffic each server the user lives on reported, for the total
      // shown in the form. The client object keeps the first server's rows,
      // so saving still writes each server's own fields.
      serverUsages: <{ up: number, down: number, totalUp: number, totalDown: number }[]>[],
    }
  },
  computed: {
    // The inbounds of every server the user can be put on: this server's,
    // then each enabled node's own user-carrying inbounds.
    tagGroups(): TagGroup[] {
      const groups: TagGroup[] = []
      const localTags = this.$props.inboundTags ?? []
      if (localTags.length > 0) groups.push({ node: 0, title: '', tags: localTags })
      const byNode = new Map<number, TagGroup>()
      for (const inb of Data().nodeInbounds ?? []) {
        if (inb.tag == '' || (inb as { users?: unknown }).users == undefined) continue
        let group = byNode.get(inb.node_id)
        if (!group) {
          group = {
            node: inb.node_id,
            title: (Data().nodes ?? []).find(n => n.id == inb.node_id)?.name ?? inb.node_name ?? '',
            tags: [],
          }
          byNode.set(inb.node_id, group)
        }
        group.tags.push({ title: inb.tag, value: inb.id })
      }
      groups.push(...byNode.values())
      return groups
    },
    hasAvailableTags(): boolean {
      return this.tagGroups.some(g => g.tags.length > 0)
    },
    // Every server's inbounds in the one list the field shows, each keeping
    // the server it belongs to so the pick is saved there.
    tagItems(): TagItem[] {
      const items: TagItem[] = []
      for (const group of this.tagGroups) {
        for (const tag of group.tags) {
          items.push({
            node: group.node,
            nodeName: group.title,
            title: tag.title,
            value: tag.value,
            key: group.node + '-' + tag.value,
          })
        }
      }
      return items
    },
    groupItems(): string[] {
      return Array.from(new Set([
        ...this.$props.groups,
        ...(Data().nodeClients ?? []).map(c => c.group).filter(g => g !== ''),
      ]))
    },
    tabs(): { value: string, label: string }[] {
      return [
        { value: 't1', label: 'client.basics' },
        { value: 't2', label: 'client.config' },
        { value: 't3', label: 'client.links' },
      ]
    },
    expDate: {
      get() { return this.client.expiry},
      set(v:number) { this.client.expiry = v }
    },
    Volume: {
      get() { return this.client.volume == 0 ? 0 : (this.client.volume / (1024 ** 3)) },
      set(v:number) { this.client.volume = v > 0 ? v*(1024 ** 3) : 0 }
    },
    delayStart: {
      get() { return this.client.delayStart?? false },
      set(v:boolean) {
        this.client.delayStart = v
        this.client.resetDays = v ? 1 : 0
        if (v && !this.autoReset) this.client.expiry = 0
      }
    },
    autoReset: {
      get() { return this.client.autoReset?? false },
      set(v:boolean) {
        this.client.autoReset = v
        this.client.resetDays = v ? 1 : 0
        if (!v) this.client.nextReset = 0
      }
    },
    resetDays: {
      get() { return this.client.resetDays?? 1 },
      set(v:number|null) {
        if (!v) v = 1
        if (this.client.nextReset && this.client.nextReset > 0) {
          this.client.nextReset += (v-(this.client.resetDays?? 0))*24*60*60
        }
        this.client.resetDays = v
      }
    },
    usageUp(): number {
      return this.serverUsages.length > 0
        ? this.serverUsages.reduce((sum, u) => sum + u.up, 0)
        : (this.client.up ?? 0)
    },
    usageDown(): number {
      return this.serverUsages.length > 0
        ? this.serverUsages.reduce((sum, u) => sum + u.down, 0)
        : (this.client.down ?? 0)
    },
    usageTotal(): number { return this.usageUp + this.usageDown },
    usageTotalUp(): number {
      return this.serverUsages.length > 0
        ? this.serverUsages.reduce((sum, u) => sum + u.totalUp + u.up, 0)
        : ((this.client.totalUp ?? 0) + (this.client.up ?? 0))
    },
    usageTotalDown(): number {
      return this.serverUsages.length > 0
        ? this.serverUsages.reduce((sum, u) => sum + u.totalDown + u.down, 0)
        : ((this.client.totalDown ?? 0) + (this.client.down ?? 0))
    },
    up() :string { return HumanReadable.sizeFormat(this.usageUp) },
    down() :string { return HumanReadable.sizeFormat(this.usageDown) },
    total() :string { return HumanReadable.sizeFormat(this.usageTotal) },
    totalUp() :string { return HumanReadable.sizeFormat(this.usageTotalUp) },
    totalDown() :string { return HumanReadable.sizeFormat(this.usageTotalDown) },
    nextResetFormatted() :string {
      const ts = this.client.nextReset?? 0
      if (ts == 0) return '-'
      const date = new Date(ts*1000)
      return date.toLocaleString(locale)
    },
    percent() :number { return this.client.volume>0 ? Math.round(this.usageTotal *100 / this.client.volume) : 0 },
    percentBar() :number { return Math.max(0, Math.min(100, this.percent)) },
    percentColor() :string { return this.usageTotal >= this.client.volume ? 'error' : this.percent>90 ? 'warning' : 'success' },
    percentBg() :string {
      if (this.percentColor == 'error') return 'var(--sui-error)'
      if (this.percentColor == 'warning') return 'var(--sui-warning)'
      return 'var(--sui-success)'
    },
  },
  watch: {
    visible(newValue) {
      if (newValue) {
        this.updateData(this.$props.id)
      }
    },
  },
  methods: {
    // The inbounds of one server are picked apart from the others: the same id
    // names another inbound on another server, so the pick is kept per server.
    isSelected(node: number, id: number): boolean {
      return (this.selected[node] ?? []).includes(id)
    },
    select(node: number, ids: number[]) {
      this.selected = { ...this.selected, [node]: ids }
    },
    toggleTag(node: number, id: number) {
      const current = this.selected[node] ?? []
      const next = current.includes(id)
        ? current.filter(v => v != id)
        : [...current, id].sort((a, b) => a - b)
      this.select(node, next)
    },
    setAllInbounds() {
      const next: Record<number, number[]> = {}
      for (const group of this.tagGroups) {
        next[group.node] = group.tags.map(t => t.value).sort((a, b) => a - b)
      }
      this.selected = next
    },
    async updateData(id: number) {
      this.loading = true
      this.tab = "t1"
      this.selected = {}
      this.localId = 0
      this.nodeOrigins = {}
      this.serverUsages = []
      const propName = this.$props.name || ''

      // The user's clients on the nodes they live on, by the same name; a
      // client of this server is the one with the id the form was opened for.
      const nodeRows = propName
        ? (Data().nodeClients ?? []).filter(c => c.name == propName && (c.id ?? 0) > 0)
        : []
      const [localClient, nodeLoaded] = await Promise.all([
        id > 0 ? Data().loadClients(id) : Promise.resolve(<Client>{}),
        Promise.all(nodeRows.map(c => Data().loadClients(c.id ?? 0, c.node_id))),
      ])

      const found: { node: number, client: Client }[] = []
      const selected: Record<number, number[]> = {}
      if (id > 0 && localClient?.name) {
        this.localId = localClient.id ?? id
        found.push({ node: 0, client: localClient })
        selected[0] = [...(localClient.inbounds ?? [])].sort((a, b) => a - b)
      }
      nodeRows.forEach((row, index) => {
        const full = nodeLoaded[index]
        this.nodeOrigins = { ...this.nodeOrigins, [row.node_id]: row.id ?? 0 }
        if (full?.name) {
          found.push({ node: row.node_id, client: full })
          selected[row.node_id] = [...(full.inbounds ?? [])].sort((a, b) => a - b)
        }
      })
      this.selected = selected
      this.serverUsages = found.map(({ client }) => ({
        up: client.up ?? 0,
        down: client.down ?? 0,
        totalUp: client.totalUp ?? 0,
        totalDown: client.totalDown ?? 0,
      }))

      const editing = id > 0 || nodeRows.length > 0
      if (found.length > 0) {
        this.client = createClient(found[0].client)
        this.title = "edit"
        this.clientConfig = <ClientConfig>this.client.config
      } else if (editing) {
        // Every server could not be read: the name still names the user.
        this.client = createClient<Client>({ name: propName })
        this.title = "edit"
        this.clientConfig = <ClientConfig>this.client.config
      } else {
        this.client = createClient()
        this.title = "add"
        this.clientConfig = randomConfigs('client')
      }
      this.links = this.client.links?.filter(l => l.type == 'local')?? []
      this.extLinks = this.client.links?.filter(l => l.type == 'external')?? []
      this.subLinks = this.client.links?.filter(l => l.type == 'sub')?? []
      this.loading = false
    },
    closeModal() {
      this.updateData(0) // reset
      this.$emit('close')
    },
    // The servers this save writes to: this one when the user has a client
    // here or inbounds of this server are picked, and each node the same.
    saveTargets(): ClientTarget[] {
      const targets: ClientTarget[] = []
      const local = this.selected[0] ?? []
      if (this.localId > 0 || local.length > 0) {
        targets.push({ node: 0, id: this.localId, inbounds: local })
      }
      const nodes = new Set<number>([
        ...Object.keys(this.nodeOrigins).map(Number),
        ...this.tagGroups.map(g => g.node),
      ])
      for (const node of nodes) {
        if (node == 0) continue
        const inbounds = this.selected[node] ?? []
        const id = this.nodeOrigins[node] ?? 0
        if (id > 0 || inbounds.length > 0) {
          targets.push({ node, id, inbounds })
        }
      }
      // A new user with no inbound picked anywhere is still made on this
      // server, the way the form always made one.
      if (targets.length == 0) targets.push({ node: 0, id: 0, inbounds: [] })
      return targets
    },
    // The client as one server's save takes it: the id and the inbounds are
    // that server's own.
    targetPayload(target: ClientTarget): Client {
      const payload = <Client>JSON.parse(JSON.stringify(this.client))
      if (target.id > 0) payload.id = target.id
      else delete payload.id
      payload.inbounds = target.inbounds
      return payload
    },
    async saveChanges() {
      if (!this.$props.visible) return
      // check if delayStart is true and autoReset is false, set expiry to 0
      if (this.client.delayStart && !this.client.autoReset) this.client.expiry = 0
      this.client.config = updateConfigs(this.clientConfig, this.client.name)
      this.client.links = [
                        ...this.extLinks.filter(l => l.uri != ''),
                        ...this.subLinks.filter(l => l.uri != '')]

      const targets = this.saveTargets()
      // check duplicate name on every server the user is written to
      for (const target of targets) {
        const duplicate = target.node == 0
          ? Data().checkClientName(target.id, this.client.name)
          : Data().checkClientName(target.id, this.client.name, target.node)
        if (duplicate) return
      }

      // save data: this server's client through the store, each node's own
      // through the panel's save, the same form that node's page sends.
      this.loading = true
      const results: boolean[] = []
      for (const target of targets.filter(t => t.node == 0)) {
        const action = target.id > 0 ? 'edit' : 'new'
        results.push(await Data().save("clients", action, this.targetPayload(target)))
      }
      const nodeTargets = targets.filter(t => t.node > 0)
      if (nodeTargets.length > 0) {
        const posted = await Promise.all(nodeTargets.map(async target => {
          const msg = await HttpUtils.post('api/save', {
            object: 'clients',
            action: target.id > 0 ? 'edit' : 'new',
            data: JSON.stringify(this.targetPayload(target), null, 2),
            node: target.node,
          })
          return msg.success
        }))
        results.push(...posted)
        await Promise.all([Data().loadNodeClients(), Data().loadNodeInbounds()])
      }
      this.loading = false
      if (results.length > 0 && results.every(Boolean)) this.closeModal()
    },
    setDate(newDate:number){
      this.client.expiry = newDate
    },
    setCred(key: string, field: string, value: string){
      const cfg = this.clientConfig[key] as unknown as Record<string, unknown>
      cfg[field] = value
    },
    shuffle(k?:string) {
      shuffleConfigs(this.clientConfig, k)
    },
    resetUsage(){
      this.client.totalUp = (this.client.totalUp ?? 0) + this.client.up
      this.client.totalDown = (this.client.totalDown ?? 0) + this.client.down
      this.client.up = 0
      this.client.down = 0
      this.serverUsages = this.serverUsages.map(u => ({
        up: 0,
        down: 0,
        totalUp: u.totalUp + u.up,
        totalDown: u.totalDown + u.down,
      }))
    }
  }
}
</script>
