<template>
  <DnsVue
    v-model="dnsModal.visible"
    :visible="dnsModal.visible"
    :saving="saving"
    :index="dnsModal.index"
    :data="dnsModal.data"
    :ts-tags="tsTags"
    :oc-tags="ocTags"
    :ovpn-tags="ovpnTags"
    :rslvd-tags="rslvdTags"
    @close="closeDnsModal"
    @save="saveDnsModal"
  />
  <DnsRuleVue
    v-model="dnsRuleModal.visible"
    :visible="dnsRuleModal.visible"
    :saving="saving"
    :index="dnsRuleModal.index"
    :data="dnsRuleModal.data"
    :name="dnsRuleModal.name"
    :clients="clients"
    :in-tags="inboundTags"
    :server-tags="dnsServerTags"
    :rule-sets="ruleSets"
    @close="closeDnsRuleModal"
    @save="saveDnsRuleModal"
  />

  <div class="-mx-gutter-md lg:-mx-gutter-xl -mt-gutter-md lg:-mt-gutter-xl -mb-28 lg:-mb-gutter-xl px-3 lg:px-4 pt-3 lg:pt-4 pb-20 lg:pb-4 flex flex-col">
    <div class="flex flex-col gap-2">
      <!-- Row 1: compact action and search bar -->
      <section :aria-label="$t('dns.filterBar')" class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2 flex flex-col lg:flex-row lg:items-center lg:justify-between gap-2">
        <div class="flex flex-wrap items-center gap-1.5 flex-1 min-w-0 w-full lg:w-auto">
          <button
            type="button"
            class="inline-flex items-center justify-center gap-1.5 px-3 py-1.5 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary transition-opacity cursor-pointer shrink-0 sui-btn"
            @click="showDnsModal(-1)"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">add_circle</span>
            <span class="font-label text-label-lg">{{ $t('dns.addShort') }}</span>
          </button>

          <button
            type="button"
            class="inline-flex items-center justify-center gap-1.5 px-2.5 py-1.5 rounded-lg bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container hover:opacity-90 transition-opacity cursor-pointer shrink-0 sui-btn"
            @click="showDnsRuleModal(-1)"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">rule</span>
            <span class="font-label text-label-lg">{{ $t('dns.addRuleShort') }}</span>
          </button>

          <button
            type="button"
            :disabled="isSaved || loading"
            class="inline-flex items-center justify-center gap-1.5 px-2.5 py-1.5 rounded-lg transition-all shrink-0 sui-btn"
            :class="(isSaved || loading)
              ? 'border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant opacity-60 cursor-not-allowed'
              : 'bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 cursor-pointer'"
            @click="saveConfig"
          >
            <svg v-if="loading" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
            <span v-else class="material-symbols-outlined text-[16px]" aria-hidden="true">save</span>
            <span class="font-label text-label-lg">{{ $t('actions.save') }}</span>
          </button>
        </div>

        <div class="relative w-full lg:w-56 shrink-0">
          <span class="pointer-events-none absolute start-2.5 top-1/2 -translate-y-1/2 inline-flex items-center" aria-hidden="true">
            <span class="material-symbols-outlined text-[16px] text-light-on-surface-variant dark:text-dark-on-surface-variant">search</span>
          </span>
          <input
            id="dns-search"
            v-model="searchQuery"
            type="search"
            :placeholder="$t('dns.search')"
            :aria-label="$t('dns.searchLabel')"
            class="sui-search"
          >
        </div>
      </section>

      <!-- Row 2: micro summary strip -->
      <section :aria-label="$t('dns.summary')" class="grid grid-cols-2 lg:grid-cols-4 gap-2">
        <div class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant px-3 py-2 flex items-center justify-between gap-2">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('dns.final') }}</span>
          <span class="font-mono text-label-lg text-light-primary dark:text-dark-primary shrink-0" dir="ltr" data-digits="latin">{{ dns.final || '-' }}</span>
        </div>
        <div class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant px-3 py-2 flex items-center justify-between gap-2">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('dns.domainStrategy') }}</span>
          <span class="font-mono text-label-lg text-light-on-surface dark:text-dark-on-surface shrink-0" dir="ltr" data-digits="latin">{{ dns.strategy || '-' }}</span>
        </div>
        <div class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant px-3 py-2 flex items-center justify-between gap-2">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('dns.summaryCache') }}</span>
          <span class="font-mono text-label-lg text-light-on-surface dark:text-dark-on-surface tabular-nums shrink-0" dir="ltr" data-digits="latin">{{ dns.cache_capacity ?? '-' }}</span>
        </div>
        <div class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant px-3 py-2 flex items-center justify-between gap-2">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('dns.activeServers') }}</span>
          <span class="font-label text-label-lg text-light-on-success-container dark:text-dark-success tabular-nums shrink-0">{{ $t('dns.serverCount', { count: servers.length }) }}</span>
        </div>
      </section>

      <!-- Row 3: compact general DNS settings card -->
      <section :aria-label="$t('dns.generalHint')">
        <article class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col gap-2">
          <header class="flex flex-wrap items-center justify-between gap-2">
            <div class="flex items-center gap-2 min-w-0">
              <div class="w-7 h-7 shrink-0 rounded-lg bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-primary dark:text-dark-primary">
                <span class="material-symbols-outlined text-[16px]" aria-hidden="true">tune</span>
              </div>
              <h2 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface truncate">{{ $t('dns.generalHint') }}</h2>
            </div>

            <div class="flex flex-wrap items-center gap-3">
              <label v-if="dns.optimistic != undefined" class="inline-flex items-center gap-1.5 cursor-pointer">
                <input
                  type="checkbox"
                  class="sui-checkbox"
                  :checked="optimistic"
                  @change="optimistic = !optimistic"
                >
                <span class="font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('dns.optimistic') }}</span>
              </label>
              <label class="inline-flex items-center gap-1.5 cursor-pointer">
                <input
                  type="checkbox"
                  class="sui-checkbox"
                  :checked="!!dns.disable_cache"
                  @change="toggleDns('disable_cache')"
                >
                <span class="font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('dns.disableCache') }}</span>
              </label>
              <label class="inline-flex items-center gap-1.5 cursor-pointer">
                <input
                  type="checkbox"
                  class="sui-checkbox"
                  :checked="!!dns.disable_expire"
                  @change="toggleDns('disable_expire')"
                >
                <span class="font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('dns.disableExpire') }}</span>
              </label>
              <label class="inline-flex items-center gap-1.5 cursor-pointer">
                <input
                  type="checkbox"
                  class="sui-checkbox"
                  :checked="!!dns.reverse_mapping"
                  @change="toggleDns('reverse_mapping')"
                >
                <span class="font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('dns.reverseMapping') }}</span>
              </label>
              <OptionsMenu
                :label="$t('dns.options')"
                :options="dnsOptions"
              />
            </div>
          </header>

          <div
            v-if="optimisticConflict"
            role="alert"
            class="rounded-lg bg-light-warning-container dark:bg-dark-warning-container text-light-on-warning-container dark:text-dark-on-warning-container border border-light-warning dark:border-dark-warning px-2.5 py-1.5 font-body text-label-sm"
          >
            {{ $t('dns.optimisticConflict') }}
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-1.5">
            <div class="flex items-center justify-between gap-2 px-2.5 py-1 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
              <label for="dns-final-server" class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('dns.final') }}</label>
              <select
                id="dns-final-server"
                :value="finalDns"
                class="w-full max-w-[120px] rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm py-0.5 px-2 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                dir="ltr"
                data-digits="latin"
                @change="finalDns = ($event.target as HTMLSelectElement).value"
              >
                <option value="">{{ $t('dns.firstServer') }}</option>
                <option v-for="tag in dnsServerTags" :key="tag" :value="tag">{{ tag }}</option>
              </select>
            </div>

            <div class="flex items-center justify-between gap-2 px-2.5 py-1 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
              <label for="dns-strategy" class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('dns.fieldStrategy') }}</label>
              <select
                id="dns-strategy"
                :value="dns.strategy ?? ''"
                class="w-full max-w-[124px] rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm py-0.5 px-2 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                dir="ltr"
                data-digits="latin"
                @change="setStrategy(($event.target as HTMLSelectElement).value)"
              >
                <option value="">-</option>
                <option v-for="opt in strategyOptions" :key="opt.value" :value="opt.value">{{ opt.value }}</option>
              </select>
            </div>

            <div class="flex items-center justify-between gap-2 px-2.5 py-1 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
              <label for="dns-subnet" class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('dns.fieldSubnet') }}</label>
              <input
                id="dns-subnet"
                :value="dns.client_subnet ?? ''"
                type="text"
                dir="ltr"
                placeholder="1.0.0.1/24"
                class="w-full max-w-[124px] rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline font-mono text-mono-sm px-2 py-0.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                @input="setClientSubnet(($event.target as HTMLInputElement).value)"
              >
            </div>

            <div class="flex items-center justify-between gap-2 px-2.5 py-1 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
              <label for="dns-cache-cap" class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('dns.cacheCapacity') }}</label>
              <input
                id="dns-cache-cap"
                :value="dns.cache_capacity ?? ''"
                type="number"
                min="1024"
                dir="ltr"
                placeholder="4096"
                class="w-full max-w-[96px] rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline font-mono text-mono-sm tabular-nums px-2 py-0.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                @input="setCacheCapacity(($event.target as HTMLInputElement).value)"
              >
            </div>

            <div v-if="optimistic" class="flex items-center justify-between gap-2 px-2.5 py-1 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
              <label for="dns-optimistic-timeout" class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('dns.optimisticTimeout') }}</label>
              <input
                id="dns-optimistic-timeout"
                :value="optimisticTimeout"
                type="text"
                dir="ltr"
                placeholder="3d"
                class="w-full max-w-[96px] rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline font-mono text-mono-sm px-2 py-0.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                @input="optimisticTimeout = ($event.target as HTMLInputElement).value"
              >
            </div>

            <div v-if="dns.timeout != undefined" class="flex items-center justify-between gap-2 px-2.5 py-1 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
              <label for="dns-query-timeout" class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('dns.queryTimeout') }}</label>
              <input
                id="dns-query-timeout"
                :value="dns.timeout ?? ''"
                type="text"
                dir="ltr"
                placeholder="10s"
                class="w-full max-w-[96px] rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline font-mono text-mono-sm px-2 py-0.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                @input="setDnsTimeout(($event.target as HTMLInputElement).value)"
              >
            </div>
          </div>
        </article>
      </section>

      <!-- Row 4: dense two-column DNS servers and rules bento -->
      <section :aria-label="$t('dns.bento')" class="grid grid-cols-1 lg:grid-cols-2 gap-2 items-start">
        <!-- DNS servers column -->
        <div id="dns-servers-col" class="flex flex-col gap-2">
          <div class="flex items-center justify-between px-1">
            <div class="flex items-center gap-1.5">
              <span class="material-symbols-outlined text-[16px] text-light-primary dark:text-dark-primary" aria-hidden="true">dns</span>
              <h2 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface">{{ $t('dns.title') }}</h2>
            </div>
            <span id="servers-badge" class="px-2 py-0.5 rounded-full bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant font-label text-label-sm tabular-nums">{{ $t('dns.serverCount', { count: servers.length }) }}</span>
          </div>

          <article v-if="servers.length === 0" class="rounded-xl bg-light-surface dark:bg-dark-surface border border-dashed border-light-outline-variant dark:border-dark-outline-variant p-4 flex flex-col items-center justify-center text-center gap-2">
            <div class="w-9 h-9 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant flex items-center justify-center text-light-on-surface-variant dark:text-dark-on-surface-variant">
              <span class="material-symbols-outlined text-[18px]" aria-hidden="true">dns</span>
            </div>
            <p class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface">{{ $t('dns.none') }}</p>
          </article>

          <template v-else>
            <article
              v-for="entry in filteredServers"
              :key="entry.item.tag"
              :data-dns-server="entry.item.tag"
              :data-search="searchTextServer(entry.item)"
              class="dns-server-card rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col justify-between gap-2"
            >
              <header class="flex items-center justify-between gap-2">
                <div class="flex items-center gap-2 min-w-0">
                  <div class="w-8 h-8 shrink-0 rounded-lg bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-primary dark:text-dark-primary">
                    <span class="material-symbols-outlined text-[18px]" aria-hidden="true">public</span>
                  </div>
                  <div class="flex items-center gap-1.5 min-w-0">
                    <h3 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface truncate" dir="ltr" data-digits="latin">{{ entry.item.tag }}</h3>
                    <span class="shrink-0 px-1.5 py-0.5 rounded-md bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container font-mono text-label-sm" dir="ltr" data-digits="latin">{{ entry.item.type }}</span>
                  </div>
                </div>

                <span class="shrink-0 inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-light-success-container dark:bg-dark-success-container text-light-on-success-container dark:text-dark-on-success-container font-label text-label-sm">
                  <span class="w-1.5 h-1.5 rounded-full bg-light-success dark:bg-dark-success" aria-hidden="true"></span>
                  <span>{{ $t('main.info.active') }}</span>
                </span>
              </header>

              <dl class="grid grid-cols-2 sm:grid-cols-4 gap-1.5">
                <div class="flex items-center justify-between gap-1.5 px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                  <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('dns.server') }}</dt>
                  <dd class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums truncate" dir="ltr" data-digits="latin">{{ entry.item.server ?? '-' }}</dd>
                </div>
                <div class="flex items-center justify-between gap-1.5 px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                  <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('in.port') }}</dt>
                  <dd class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums truncate" dir="ltr" data-digits="latin">{{ entry.item.server_port ?? '-' }}</dd>
                </div>
                <div class="flex items-center justify-between gap-1.5 px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                  <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('dns.fieldType') }}</dt>
                  <dd class="font-mono text-mono-sm text-light-primary dark:text-dark-primary truncate" dir="ltr" data-digits="latin">{{ dnsTypeLabel(entry.item.type) }}</dd>
                </div>
                <div class="flex items-center justify-between gap-1.5 px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                  <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('dns.encryption') }}</dt>
                  <dd v-if="Object.hasOwn(entry.item, 'tls')" class="font-label text-label-sm truncate" :class="entry.item.tls?.enabled ? 'text-light-on-success-container dark:text-dark-success' : 'text-light-on-surface-variant dark:text-dark-on-surface-variant'">{{ $t(entry.item.tls?.enabled ? 'enable' : 'disable') }}</dd>
                  <dd v-else class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">-</dd>
                </div>
              </dl>

              <footer class="flex items-center justify-between gap-2 pt-1.5 border-t border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                <span class="font-mono text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant truncate" dir="ltr" data-digits="latin" :title="serverDetail(entry.item)">{{ serverDetail(entry.item) }}</span>
                <div class="flex items-center gap-1 shrink-0">
                  <button
                    type="button"
                    :aria-label="$t('actions.edit') + ' ' + entry.item.tag"
                    :title="$t('actions.edit')"
                    class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
                    @click="showDnsModal(entry.index)"
                  >
                    <span class="material-symbols-outlined" aria-hidden="true">edit</span>
                  </button>
                  <button
                    type="button"
                    :aria-label="$t('actions.del') + ' ' + entry.item.tag"
                    :title="$t('actions.del')"
                    class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-error"
                    @click="delDnsOverlay[entry.item.id] = true"
                  >
                    <span class="material-symbols-outlined" aria-hidden="true">delete</span>
                  </button>
                </div>
              </footer>
            </article>
          </template>
        </div>

        <!-- DNS rules column -->
        <div id="dns-rules-col" class="flex flex-col gap-2">
          <div class="flex items-center justify-between px-1">
            <div class="flex items-center gap-1.5">
              <span class="material-symbols-outlined text-[16px] text-light-primary dark:text-dark-primary" aria-hidden="true">alt_route</span>
              <h2 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface">{{ $t('dns.rule.title') }}</h2>
            </div>
            <span id="dns-rules-badge" class="px-2 py-0.5 rounded-full bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant font-label text-label-sm tabular-nums">{{ $t('dns.ruleCount', { count: dnsRules.length }) }}</span>
          </div>

          <article v-if="dnsRules.length === 0" id="dns-rules-empty-tile" class="rounded-xl bg-light-surface dark:bg-dark-surface border border-dashed border-light-outline-variant dark:border-dark-outline-variant p-4 flex flex-col items-center justify-center text-center gap-2">
            <div class="w-9 h-9 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant flex items-center justify-center text-light-on-surface-variant dark:text-dark-on-surface-variant">
              <span class="material-symbols-outlined text-[18px]" aria-hidden="true">rule_folder</span>
            </div>
            <div class="flex flex-col gap-0.5">
              <p class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface">{{ $t('dns.rule.none') }}</p>
              <p class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('dns.rule.noneHint') }}</p>
            </div>
            <button
              type="button"
              class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg border border-light-primary dark:border-dark-primary text-light-primary dark:text-dark-primary font-label text-label-sm hover:bg-light-primary-container dark:hover:bg-dark-primary-container transition-colors cursor-pointer"
              @click="showDnsRuleModal(-1)"
            >
              <span class="material-symbols-outlined text-[15px]" aria-hidden="true">add</span>
              <span>{{ $t('dns.rule.addEmpty') }}</span>
            </button>
          </article>

          <template v-else>
            <article
              v-for="entry in filteredRules"
              :key="entry.item.id"
              draggable="true"
              class="dns-rule-card rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col justify-between gap-2 cursor-grab active:cursor-grabbing"
              :class="entry.item.enable === false ? 'opacity-60' : ''"
              :data-search="searchTextRule(entry.item, entry.index)"
              @dragstart="draggedRule = entry.item.id"
              @dragover.prevent
              @drop="onDrop(entry.index)"
            >
              <header class="flex items-center justify-between gap-2">
                <div class="flex items-center gap-2 min-w-0">
                  <div
                    class="w-8 h-8 shrink-0 rounded-lg bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-on-primary-container dark:text-dark-on-primary-container font-headline text-title-md tabular-nums"
                    dir="ltr"
                  >
                    {{ entry.index + 1 }}
                  </div>
                  <div class="flex items-center gap-1.5 min-w-0">
                    <h3 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface truncate">{{ $t('dns.rule.title') }} {{ entry.index + 1 }}<template v-if="entry.item.name"> · {{ entry.item.name }}</template></h3>
                    <span class="shrink-0 px-1.5 py-0.5 rounded-md bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant font-label text-label-sm">{{ ruleKind(entry.item) }}</span>
                  </div>
                </div>

                <div class="flex items-center gap-1.5 shrink-0">
                  <ToggleSwitch
                    :model-value="entry.item.enable !== false"
                    :label="$t('enable')"
                    :disabled="saving"
                    @update:model-value="toggleDnsRule(entry.item, $event)"
                  />
                  <span class="shrink-0 px-2 py-0.5 rounded-full bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container font-mono text-label-sm" dir="ltr" data-digits="latin">{{ entry.item.rule.action ?? '-' }}</span>
                </div>
              </header>

              <div
                v-if="ruleConditions(entry.item.rule, actionDnsRuleKeys).length > 0"
                class="flex flex-wrap items-center gap-1 min-w-0"
                dir="ltr"
              >
                <span
                  v-for="(condition, ci) in ruleConditions(entry.item.rule, actionDnsRuleKeys)"
                  :key="ci"
                  class="inline-flex items-center gap-1 max-w-full px-1.5 py-0.5 rounded-md bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60 font-mono text-label-sm"
                >
                  <span v-if="condition.key" class="shrink-0 text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ condition.key }}:</span>
                  <span class="truncate text-light-on-surface dark:text-dark-on-surface">{{ condition.text }}</span>
                </span>
              </div>

              <dl class="grid grid-cols-2 sm:grid-cols-4 gap-1.5">
                <div class="flex items-center justify-between gap-1.5 px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                  <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('admin.action') }}</dt>
                  <dd class="font-mono text-mono-sm text-light-primary dark:text-dark-primary truncate" dir="ltr" data-digits="latin">{{ entry.item.rule.action ?? '-' }}</dd>
                </div>
                <div class="flex items-center justify-between gap-1.5 px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                  <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('dns.server') }}</dt>
                  <dd class="font-mono text-mono-sm text-light-on-surface-variant dark:text-dark-on-surface-variant truncate" dir="ltr" data-digits="latin">{{ entry.item.rule.server ?? '-' }}</dd>
                </div>
                <div class="flex items-center justify-between gap-1.5 px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                  <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('pages.rules') }}</dt>
                  <dd class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums truncate" dir="ltr">{{ ruleCount(entry.item) }}</dd>
                </div>
                <div class="flex items-center justify-between gap-1.5 px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                  <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('rule.invert') }}</dt>
                  <dd class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant truncate">{{ $t((entry.item.rule.invert ?? false) ? 'yes' : 'no') }}</dd>
                </div>
              </dl>

              <footer class="flex items-center justify-between gap-2 pt-1.5 border-t border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                <div class="flex items-center gap-1">
                  <button
                    type="button"
                    :aria-label="$t('actions.moveUp')"
                    :title="$t('actions.moveUp')"
                    :disabled="entry.index == 0"
                    class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
                    @click="moveRule(entry.index, -1)"
                  >
                    <span class="material-symbols-outlined" aria-hidden="true">arrow_upward</span>
                  </button>
                  <button
                    type="button"
                    :aria-label="$t('actions.moveDown')"
                    :title="$t('actions.moveDown')"
                    :disabled="entry.index == dnsRules.length - 1"
                    class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
                    @click="moveRule(entry.index, 1)"
                  >
                    <span class="material-symbols-outlined" aria-hidden="true">arrow_downward</span>
                  </button>
                </div>
                <div class="flex items-center gap-1 shrink-0">
                  <button
                    type="button"
                    :aria-label="$t('actions.edit') + ' ' + (entry.index + 1)"
                    :title="$t('actions.edit')"
                    class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
                    @click="showDnsRuleModal(entry.index)"
                  >
                    <span class="material-symbols-outlined" aria-hidden="true">edit</span>
                  </button>
                  <button
                    type="button"
                    :aria-label="$t('actions.del') + ' ' + (entry.index + 1)"
                    :title="$t('actions.del')"
                    class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-error"
                    @click="delDnsRuleOverlay[entry.item.id] = true"
                  >
                    <span class="material-symbols-outlined" aria-hidden="true">delete</span>
                  </button>
                </div>
              </footer>
            </article>
          </template>
        </div>
      </section>
    </div>
  </div>

  <!-- Delete DNS server confirmation -->
  <template v-for="item in servers" :key="'del-' + item.id">
    <div v-if="delDnsOverlay[item.id]" role="dialog" aria-modal="true" :aria-label="$t('actions.del')" class="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-0 sm:p-gutter-md bg-light-on-background/40 dark:bg-dark-background/70 backdrop-blur-xs" @click.self="delDnsOverlay[item.id] = false">
      <div class="w-full sm:max-w-sm rounded-t-2xl sm:rounded-2xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-gutter-lg flex flex-col gap-gutter-md shadow-xl">
        <h3 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface" data-digits="latin">{{ $t('actions.del') }} — {{ item.tag }}</h3>
        <p class="font-body text-body-md text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('confirm') }}</p>
        <div class="flex items-center justify-end gap-2">
          <button type="button" class="inline-flex items-center justify-center px-4 py-2 rounded-lg border border-light-error-container dark:border-dark-error-container text-light-error dark:text-dark-error font-label text-label-lg cursor-pointer sui-btn" @click="delDns(item)">{{ $t('yes') }}</button>
          <button type="button" class="inline-flex items-center justify-center px-4 py-2 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface dark:text-dark-on-surface font-label text-label-lg cursor-pointer sui-btn" @click="delDnsOverlay[item.id] = false">{{ $t('no') }}</button>
        </div>
      </div>
    </div>
  </template>

  <!-- Delete DNS rule confirmation -->
  <template v-for="(item, index) in dnsRules" :key="'delr-' + item.id">
    <div v-if="delDnsRuleOverlay[item.id]" role="dialog" aria-modal="true" :aria-label="$t('actions.del')" class="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-0 sm:p-gutter-md bg-light-on-background/40 dark:bg-dark-background/70 backdrop-blur-xs" @click.self="delDnsRuleOverlay[item.id] = false">
      <div class="w-full sm:max-w-sm rounded-t-2xl sm:rounded-2xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-gutter-lg flex flex-col gap-gutter-md shadow-xl">
        <h3 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface">{{ $t('actions.del') }} — {{ item.name ? item.name : $t('dns.rule.title') + ' ' + (index + 1) }}</h3>
        <p class="font-body text-body-md text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('confirm') }}</p>
        <div class="flex items-center justify-end gap-2">
          <button type="button" class="inline-flex items-center justify-center px-4 py-2 rounded-lg border border-light-error-container dark:border-dark-error-container text-light-error dark:text-dark-error font-label text-label-lg cursor-pointer sui-btn" @click="delDnsRule(item)">{{ $t('yes') }}</button>
          <button type="button" class="inline-flex items-center justify-center px-4 py-2 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface dark:text-dark-on-surface font-label text-label-lg cursor-pointer sui-btn" @click="delDnsRuleOverlay[item.id] = false">{{ $t('no') }}</button>
        </div>
      </div>
    </div>
  </template>
</template>

<script lang="ts" setup>
import Data from '@/store/modules/data'
import type { DnsRuleRow, DnsServerRow } from '@/store/modules/data'
import { computed, ref, onBeforeMount } from 'vue'
import DnsVue from '@/layouts/modals/Dns.vue'
import DnsRuleVue from '@/layouts/modals/DnsRule.vue'
import OptionsMenu from '@/components/OptionsMenu.vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import { FormOption, fieldOption } from '@/plugins/formOptions'
import { ruleConditions } from '@/plugins/ruleSummary'
import { Config } from '@/types/config'
import { actionDnsRuleKeys, Dns, dnsRule, DnsServer, logicalDnsRule } from '@/types/dns'
import { FindDiff } from '@/plugins/utils'
import { useSaving } from '@/plugins/saving'
import { i18n } from '@/locales'

interface ConfigWithDns {
  dns?: Dns
}

// A DNS rule as this page moves it around: an imported or logical rule carries
// its own shape, so the extra fields stay optional here.
type DnsRuleEntry = dnsRule & Partial<logicalDnsRule>

const oldConfig = ref(<Partial<Config>>{})
const loading = ref(false)
const searchQuery = ref('')
const { saving, once } = useSaving()

const appConfig = computed((): Config => {
  return <Config> Data().config
})

const ensureDns = (): Dns => {
  const config = appConfig.value as unknown as ConfigWithDns
  if (!config.dns) config.dns = {}
  return config.dns
}

onBeforeMount( async () => {
  loading.value = true
  while (Data().lastLoad == 0) {
    await new Promise(resolve => setTimeout(resolve, 100))
  }
  // Repair old configs once the saved one is loaded, before it is snapshotted,
  // so filling in a missing section does not make the page look dirty.
  ensureDns()
  oldConfig.value = JSON.parse(JSON.stringify(Data().config))
  loading.value = false
})

const tsTags = computed((): string[] => {
  return Data().endpoints?.filter(e => e.type == "tailscale").map(e => e.tag)
})

const ocTags = computed((): string[] => {
  return Data().endpoints?.filter(e => e.type == "openconnect").map(e => e.tag)
})

// Only a client is pushed DNS servers.
const ovpnTags = computed((): string[] => {
  return Data().endpoints?.filter(e => e.type == "openvpn-client").map(e => e.tag)
})

const rslvdTags = computed((): string[] => {
  return Data().services?.filter(e => e.type == "resolved").map(e => e.tag)
})

const clients = computed((): string[] => {
  return Data().clients.map(c => c.name)
})

// deepCompare returns true when both objects are equal, so the saved config
// means there is nothing to send.
const isSaved = computed(() => {
  return FindDiff.deepCompare(appConfig.value.dns, oldConfig.value.dns)
})

const saveConfig = async () => {
  loading.value = true
  // An empty string is no duration to sing-box.
  if (!dns.value.timeout) delete dns.value.timeout
  const success = await Data().save("config", "set", appConfig.value)
  if (success) {
    oldConfig.value = JSON.parse(JSON.stringify(Data().config))
  }
  loading.value = false
}

const inboundTags = computed((): string[] => {
  return [...(Data().inbounds?.map(o => o.tag) ?? []), ...(Data().endpoints?.filter(e => e.listen_port > 0).map(e => e.tag) ?? [])]
})

const dns = computed((): Dns => {
  return appConfig.value.dns ?? {}
})

const dnsServers = computed((): DnsServerRow[] => Data().dnsServers)
const servers = computed((): DnsServerRow[] => dnsServers.value)

const dnsServerTags = computed((): string[] => {
  return dnsServers.value.filter(s => s.tag && s.tag != "").map(s => s.tag)
})

const finalDns = computed({
  get() { return dns.value?.final?? '' },
  set(v:string) {
    const data = ensureDns()
    if (v.length > 0) data.final = v
    else delete data.final
  }
})

// sing-box takes a bare boolean, or an object when a timeout goes with it.
const optimistic = computed({
  get(): boolean {
    const v = dns.value.optimistic
    return typeof v == 'object' ? v?.enabled === true : v === true
  },
  set(v: boolean) { ensureDns().optimistic = v }
})

const optimisticTimeout = computed({
  get(): string {
    const v = dns.value.optimistic
    return typeof v == 'object' ? v?.timeout ?? '' : ''
  },
  set(v: string) { ensureDns().optimistic = v ? { enabled: true, timeout: v } : true }
})

// sing-box does not start with the two together.
const optimisticConflict = computed(() => optimistic.value && !!(dns.value.disable_cache || dns.value.disable_expire))

const dnsOptions = computed((): FormOption[] => [
  fieldOption(dns.value, i18n.global.t('dns.optimistic'), 'optimistic', true),
  fieldOption(dns.value, i18n.global.t('dns.queryTimeout'), 'timeout', '10s'),
])

const setDnsTimeout = (v: string) => {
  ensureDns().timeout = v
}

const strategyOptions = [
  { title: 'prefer_ipv4', value: 'prefer_ipv4' },
  { title: 'prefer_ipv6', value: 'prefer_ipv6' },
  { title: 'ipv4_only', value: 'ipv4_only' },
  { title: 'ipv6_only', value: 'ipv6_only' },
]

const setStrategy = (v: string) => {
  const data = ensureDns()
  if (v) data.strategy = v
  else delete data.strategy
}

const setClientSubnet = (v: string) => {
  const value = v.trim()
  const data = ensureDns()
  if (value) data.client_subnet = value
  else delete data.client_subnet
}

const setCacheCapacity = (v: string) => {
  const n = Number(v)
  const data = ensureDns()
  if (v.trim() != '' && n >= 1024) data.cache_capacity = n
  else delete data.cache_capacity
}

const toggleDns = (key: 'disable_cache' | 'disable_expire' | 'reverse_mapping') => {
  const data = ensureDns()
  if (key === 'disable_cache') data.disable_cache = !data.disable_cache
  if (key === 'disable_expire') data.disable_expire = !data.disable_expire
  if (key === 'reverse_mapping') data.reverse_mapping = !data.reverse_mapping
}

const dnsRules = computed((): DnsRuleRow[] => Data().dnsRules)

const ruleSets = computed((): string[] => {
  return appConfig.value?.route?.rule_set?.map(r => r.tag) ?? []
})

const dnsTypeLabels: Record<string, string> = {
  tls: 'DoT', https: 'DoH', h3: 'DoH3', quic: 'DoQ', udp: 'UDP', tcp: 'TCP',
  local: 'Local', hosts: 'Hosts', dhcp: 'DHCP', fakeip: 'FakeIP', tailscale: 'Tailscale',
  openconnect: 'OpenConnect', openvpn: 'OpenVPN', resolved: 'Resolved', mdns: 'mDNS',
}

const dnsTypeLabel = (type?: string): string => {
  return dnsTypeLabels[type ?? ''] ?? (type ?? '-')
}

const serverDetail = (item: DnsServerRow): string => {
  const server = item.server as string | undefined
  const port = item.server_port as number | undefined
  if (server) return port ? `${item.type}://${server}:${port}` : `${item.type}://${server}`
  if (item.type == 'hosts') return Array.isArray(item.path) ? item.path.join(', ') : (item.path ?? 'hosts')
  if (item.type == 'dhcp') return item.interface ?? 'dhcp'
  if (item.type == 'tailscale' || item.type == 'openconnect' || item.type == 'openvpn') return item.endpoint ?? item.type
  if (item.type == 'resolved') return item.service ?? 'resolved'
  if (item.type == 'fakeip') return item.inet4_range ?? 'fakeip'
  return item.type ?? '-'
}

const searchTextServer = (item: DnsServerRow): string => {
  return [
    item.tag ?? '',
    item.type ?? '',
    dnsTypeLabel(item.type),
    item.server ?? '',
    item.server_port ?? '',
    serverDetail(item),
    Object.hasOwn(item, 'tls') ? i18n.global.t(item.tls?.enabled ? 'enable' : 'disable') : '',
  ].join(' ').toLowerCase()
}

const ruleCount = (row: DnsRuleRow): number => {
  const rule = row.rule as DnsRuleEntry
  return rule.rules ? rule.rules.length : Object.keys(rule).filter(r => r != 'type' && !actionDnsRuleKeys.includes(r)).length
}

const ruleKind = (row: DnsRuleRow): string => {
  const rule = row.rule as DnsRuleEntry
  return rule.type == 'logical' ? i18n.global.t('rule.logical') + ' (' + rule.mode + ')' : i18n.global.t('rule.simple')
}

const searchTextRule = (row: DnsRuleRow, index: number): string => {
  const rule = row.rule as DnsRuleEntry
  return [
    i18n.global.t('dns.rule.title') + ' ' + (index + 1),
    row.name ?? '',
    rule.action ?? '',
    rule.server ?? '',
    ruleKind(row),
    i18n.global.t((rule.invert ?? false) ? 'yes' : 'no'),
    String(ruleCount(row)),
    JSON.stringify(rule),
  ].join(' ').toLowerCase()
}

const filteredServers = computed((): { item: DnsServerRow, index: number }[] => {
  const entries = servers.value.map((item, index) => ({ item, index }))
  const query = searchQuery.value.trim().toLowerCase()
  if (!query) return entries
  return entries.filter(({ item }) => searchTextServer(item).includes(query))
})

const filteredRules = computed((): { item: DnsRuleRow, index: number }[] => {
  const entries = dnsRules.value.map((item, index) => ({ item, index }))
  const query = searchQuery.value.trim().toLowerCase()
  if (!query) return entries
  return entries.filter(({ item, index }) => searchTextRule(item, index).includes(query))
})

// By id, not by place: a poll may change the lists while a confirmation or a
// form is open.
const delDnsOverlay = ref<Record<number, boolean>>({})
const delDnsRuleOverlay = ref<Record<number, boolean>>({})

const dnsModal = ref({
  visible: false,
  index: -1,
  id: 0,
  stamp: "",
  data: "",
})

const showDnsModal = (index: number) => {
  const server = dnsServers.value[index]
  dnsModal.value.index = index
  dnsModal.value.id = server?.id ?? 0
  dnsModal.value.stamp = server?.stamp ?? ''
  dnsModal.value.data = server ? JSON.stringify(server) : ''
  dnsModal.value.visible = true
}

const closeDnsModal = () => {
  dnsModal.value.visible = false
}

const saveDnsModal = async (data: DnsServer) => {
  const id = dnsModal.value.id
  if (Data().checkTag('dnsserver', id, data.tag)) return
  const success = await once(() => Data().save('dnsservers', id == 0 ? 'new' : 'edit', { ...data, id: id, stamp: dnsModal.value.stamp }))
  if (success) dnsModal.value.visible = false
}

const delDns = async (server: DnsServerRow) => {
  delDnsOverlay.value[server.id] = false
  await Data().save('dnsservers', 'del', server.tag)
}

const dnsRuleModal = ref({
  visible: false,
  index: -1,
  id: 0,
  stamp: "",
  data: "",
  name: "",
})

const showDnsRuleModal = (index: number) => {
  const row = dnsRules.value[index]
  dnsRuleModal.value.index = index
  dnsRuleModal.value.id = row?.id ?? 0
  dnsRuleModal.value.stamp = row?.stamp ?? ''
  dnsRuleModal.value.data = row ? JSON.stringify(row.rule) : ''
  dnsRuleModal.value.name = row?.name ?? ''
  dnsRuleModal.value.visible = true
}

const closeDnsRuleModal = () => {
  dnsRuleModal.value.visible = false
}

const saveDnsRuleModal = async (data: DnsRuleEntry, name: string) => {
  const id = dnsRuleModal.value.id
  const success = await once(() => id == 0
    ? Data().save('dnsrules', 'new', { name: name, rule: data })
    : Data().save('dnsrules', 'edit', { id: id, stamp: dnsRuleModal.value.stamp, name: name, rule: data }))
  if (success) dnsRuleModal.value.visible = false
}

const delDnsRule = async (row: DnsRuleRow) => {
  delDnsRuleOverlay.value[row.id] = false
  await once(() => Data().save('dnsrules', 'del', { id: row.id, stamp: row.stamp }))
}

// A rule that is off keeps its place in the list, and the core is not given it.
const toggleDnsRule = async (row: DnsRuleRow, enable: boolean) => {
  if ((row.enable !== false) === enable) return
  await once(() => Data().save('dnsrules', 'edit', { ...row, enable: enable }))
}

// A new order is saved at once, with the one it was made from: the server
// refuses it when that is not the order it holds any more. The next move waits
// for the answer, since it has to start from the new order.
const placeRule = async (id: number, to: number) => {
  const from = dnsRules.value.map(r => r.id)
  const place = from.indexOf(id)
  if (place == -1 || place == to || to < 0 || to >= from.length) return
  const ids = from.filter(i => i != id)
  ids.splice(to, 0, id)
  await once(() => Data().save('dnsrules', 'sort', { ids: ids, from: from }))
}

// Dragging is mouse-only: HTML5 drag and drop never starts from a touch in
// most mobile browsers, so the buttons are the way to reorder there (#1283).
const moveRule = (index: number, delta: number) => placeRule(dnsRules.value[index].id, index + delta)

const draggedRule = ref<number | null>(null)

const onDrop = (index: number) => {
  if (draggedRule.value !== null) {
    const id = draggedRule.value
    draggedRule.value = null
    placeRule(id, index)
  }
}
</script>
