<template>
  <RuleVue
    v-model="ruleModal.visible"
    :visible="ruleModal.visible"
    :saving="saving"
    :index="ruleModal.index"
    :data="ruleModal.data"
    :name="ruleModal.name"
    :clients="clients"
    :in-tags="inboundTags"
    :out-tags="outboundTags"
    :rs-tags="rulesetTags"
    @close="closeRuleModal"
    @save="saveRuleModal"
  />
  <RulesetVue
    v-model="rulesetModal.visible"
    :visible="rulesetModal.visible"
    :saving="saving"
    :index="rulesetModal.index"
    :data="rulesetModal.data"
    :out-tags="outboundTags"
    @close="closeRulesetModal"
    @save="saveRulesetModal"
  />
  <RuleImport
    v-model="importRulesModal.visible"
    :visible="importRulesModal.visible"
    :saving="saving"
    :existing-rules-count="rules.length"
    :existing-rulesets-count="rulesets.length"
    :existing-ruleset-tags="rulesetTags"
    @save="saveImportRule"
    @close="closeImportRule"
  />
  <RulesetImport
    v-model="importRulesetsModal.visible"
    :visible="importRulesetsModal.visible"
    :saving="saving"
    :out-tags="outboundTags"
    :rs-tags="rulesetTags"
    @save="saveImportRulesets"
    @close="closeImportRulesets"
  />
  <RulesetPreset
    v-model="presetRulesetsModal.visible"
    :visible="presetRulesetsModal.visible"
    :saving="saving"
    :out-tags="outboundTags"
    :rs-tags="rulesetTags"
    @save="savePresetRulesets"
    @close="presetRulesetsModal.visible = false"
  />

  <div class="-mx-gutter-md lg:-mx-gutter-xl -mt-gutter-md lg:-mt-gutter-xl -mb-28 lg:-mb-gutter-xl px-3 lg:px-4 pt-3 lg:pt-4 pb-20 lg:pb-4 flex flex-col">
    <div class="flex flex-col gap-2">
      <!-- Row 1: compact action, search and tools toolbar -->
      <section :aria-label="$t('rule.filterBar')" class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2 flex flex-col lg:flex-row lg:items-center lg:justify-between gap-2">
        <div class="flex flex-wrap items-center gap-1.5 flex-1 min-w-0 w-full lg:w-auto">
          <button
            type="button"
            class="inline-flex items-center justify-center gap-1.5 px-3 py-1.5 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary transition-opacity cursor-pointer shrink-0 sui-btn"
            @click="showRuleModal(-1)"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">add_circle</span>
            <span class="font-label text-label-lg">{{ $t('rule.add') }}</span>
          </button>

          <button
            type="button"
            class="inline-flex items-center justify-center gap-1.5 px-2.5 py-1.5 rounded-lg bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container hover:opacity-90 transition-opacity cursor-pointer shrink-0 sui-btn"
            @click="showRulesetModal(-1)"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">library_add</span>
            <span class="font-label text-label-lg">{{ $t('ruleset.add') }}</span>
          </button>

          <div class="relative shrink-0">
            <button
              type="button"
              :aria-expanded="actionMenu"
              aria-haspopup="menu"
              :aria-label="$t('rule.tools')"
              :title="$t('rule.tools')"
              class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface hover:bg-light-surface-container dark:hover:bg-dark-surface-container transition-colors cursor-pointer sui-btn"
              @click="actionMenu = !actionMenu"
            >
              <span class="material-symbols-outlined text-[16px]" aria-hidden="true">build</span>
              <span class="font-label text-label-lg">{{ $t('rule.tools') }}</span>
              <span class="material-symbols-outlined text-[15px]" aria-hidden="true">expand_more</span>
            </button>
            <div
              v-if="actionMenu"
              class="fixed inset-0 z-20"
              @click="actionMenu = false"
            ></div>
            <div
              v-if="actionMenu"
              role="menu"
              class="absolute end-0 mt-1.5 w-60 rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-1 z-30 flex flex-col gap-0.5"
            >
              <button
                type="button"
                role="menuitem"
                class="w-full flex items-center gap-2 px-2.5 py-1.5 rounded-lg text-start text-light-on-surface dark:text-dark-on-surface hover:bg-light-surface-container dark:hover:bg-dark-surface-container-high transition-colors cursor-pointer"
                @click="actionMenu = false; showImportRule()"
              >
                <span class="material-symbols-outlined text-[16px] text-light-primary dark:text-dark-primary" aria-hidden="true">rule</span>
                <span class="font-body text-body-sm">{{ $t('rule.import.rulesTitle') }}</span>
              </button>
              <button
                type="button"
                role="menuitem"
                class="w-full flex items-center gap-2 px-2.5 py-1.5 rounded-lg text-start text-light-on-surface dark:text-dark-on-surface hover:bg-light-surface-container dark:hover:bg-dark-surface-container-high transition-colors cursor-pointer"
                @click="actionMenu = false; showImportRulesets()"
              >
                <span class="material-symbols-outlined text-[16px] text-light-primary dark:text-dark-primary" aria-hidden="true">download</span>
                <span class="font-body text-body-sm">{{ $t('rule.import.title') }}</span>
              </button>
              <button
                type="button"
                role="menuitem"
                class="w-full flex items-center gap-2 px-2.5 py-1.5 rounded-lg text-start text-light-on-surface dark:text-dark-on-surface hover:bg-light-surface-container dark:hover:bg-dark-surface-container-high transition-colors cursor-pointer"
                @click="actionMenu = false; presetRulesetsModal.visible = true"
              >
                <span class="material-symbols-outlined text-[16px] text-light-primary dark:text-dark-primary" aria-hidden="true">library_books</span>
                <span class="font-body text-body-sm">{{ $t('ruleset.preset') }}</span>
              </button>
            </div>
          </div>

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
            id="rules-search"
            v-model="searchQuery"
            type="search"
            :placeholder="$t('rule.search')"
            :aria-label="$t('rule.searchLabel')"
            class="sui-search"
          >
        </div>
      </section>

      <!-- Row 2: micro summary strip -->
      <section :aria-label="$t('rule.summary')" class="grid grid-cols-2 lg:grid-cols-4 gap-2">
        <div class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant px-3 py-2 flex items-center justify-between gap-2">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('basic.routing.defaultOut') }}</span>
          <span class="font-mono text-label-lg text-light-primary dark:text-dark-primary shrink-0" dir="ltr" data-digits="latin">{{ route.final || '-' }}</span>
        </div>
        <div class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant px-3 py-2 flex items-center justify-between gap-2">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('basic.routing.defaultDns') }}</span>
          <span class="font-mono text-label-lg text-light-on-surface dark:text-dark-on-surface shrink-0" dir="ltr" data-digits="latin">{{ route.default_domain_resolver || '-' }}</span>
        </div>
        <div class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant px-3 py-2 flex items-center justify-between gap-2">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('rule.ruleset') }}</span>
          <span class="font-label text-label-lg text-light-on-surface-variant dark:text-dark-on-surface-variant tabular-nums shrink-0">{{ $t('rule.rulesetCount', { count: rulesets.length }) }}</span>
        </div>
        <div class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant px-3 py-2 flex items-center justify-between gap-2">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('rule.activeRules') }}</span>
          <span class="font-label text-label-lg text-light-on-success-container dark:text-dark-success tabular-nums shrink-0">{{ $t('rule.count', { count: rules.length }) }}</span>
        </div>
      </section>

      <!-- Row 3: compact general routing card -->
      <section :aria-label="$t('rule.generalRouting')">
        <article class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col gap-2">
          <header class="flex items-center justify-between gap-2">
            <div class="flex items-center gap-2 min-w-0">
              <div class="w-7 h-7 shrink-0 rounded-lg bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-primary dark:text-dark-primary">
                <span class="material-symbols-outlined text-[16px]" aria-hidden="true">alt_route</span>
              </div>
              <h2 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface truncate">{{ $t('rule.generalRouting') }}</h2>
            </div>

            <div class="flex items-center gap-2 shrink-0">
              <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('basic.routing.autoBind') }}</span>
              <ToggleSwitch :model-value="autoBind" :label="$t('basic.routing.autoBind')" @update:model-value="autoBind = $event" />
            </div>
          </header>

          <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-1.5">
            <div class="flex items-center justify-between gap-2 px-2.5 py-1 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
              <label for="routing-default-out" class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('rule.fieldOutbound') }}</label>
              <select
                id="routing-default-out"
                :value="route.final ?? ''"
                class="w-full max-w-[110px] rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm py-0.5 px-2 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                dir="ltr"
                data-digits="latin"
                @change="setRouteField('final', ($event.target as HTMLSelectElement).value)"
              >
                <option value="">-</option>
                <option v-for="t in outboundTags" :key="t" :value="t">{{ t }}</option>
              </select>
            </div>

            <!-- Which DNS server resolves the domains outbounds dial. sing-box
                 guesses when several servers exist and none is named. -->
            <div class="flex items-center justify-between gap-2 px-2.5 py-1 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
              <label for="routing-default-dns" class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('rule.fieldDns') }}</label>
              <select
                id="routing-default-dns"
                :value="route.default_domain_resolver ?? ''"
                class="w-full max-w-[110px] rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm py-0.5 px-2 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                dir="ltr"
                data-digits="latin"
                @change="setRouteField('default_domain_resolver', ($event.target as HTMLSelectElement).value)"
              >
                <option value="">-</option>
                <option v-for="t in dnsTags" :key="t" :value="t">{{ t }}</option>
              </select>
            </div>

            <div class="flex items-center justify-between gap-2 px-2.5 py-1 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
              <label for="routing-iface" class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('rule.fieldIf') }}</label>
              <input
                id="routing-iface"
                v-model="defaultInterface"
                type="text"
                dir="ltr"
                placeholder="eth0"
                class="w-full max-w-[100px] rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline font-mono text-mono-sm px-2 py-0.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
              >
            </div>

            <div class="flex items-center justify-between gap-2 px-2.5 py-1 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
              <label for="routing-mark" class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('rule.fieldMark') }}</label>
              <input
                id="routing-mark"
                v-model.number="routeMark"
                type="number"
                dir="ltr"
                min="0"
                placeholder="0"
                class="w-full max-w-[84px] rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm tabular-nums px-2 py-0.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
              >
            </div>

            <!-- Which shared client downloads the rule-sets that name none. -->
            <div class="flex items-center justify-between gap-2 px-2.5 py-1 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
              <label for="routing-http" class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('rule.fieldHttp') }}</label>
              <select
                id="routing-http"
                :value="route.default_http_client ?? ''"
                class="w-full max-w-[110px] rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-body text-label-sm py-0.5 px-2 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                @change="setRouteField('default_http_client', ($event.target as HTMLSelectElement).value)"
              >
                <option value="">-</option>
                <option v-for="t in httpClients" :key="t" :value="t">{{ t }}</option>
              </select>
            </div>
          </div>
        </article>
      </section>

      <!-- Row 4: compact rule sets strip -->
      <section :aria-label="$t('rule.rulesetSection')">
        <article class="rounded-xl bg-light-surface dark:bg-dark-surface border border-dashed border-light-outline-variant dark:border-dark-outline-variant px-3 py-2 flex flex-col sm:flex-row sm:items-center justify-between gap-2">
          <div class="flex items-center gap-2 min-w-0">
            <span class="material-symbols-outlined text-[18px] text-light-primary dark:text-dark-primary shrink-0" aria-hidden="true">folder_copy</span>
            <span class="font-headline text-label-lg text-light-on-surface dark:text-dark-on-surface shrink-0">{{ $t('rule.ruleset') }}:</span>
            <div class="flex flex-wrap items-center gap-1.5 min-w-0">
              <span v-if="rulesets.length === 0" class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('rule.rulesetEmpty') }}</span>
              <span
                v-for="(item, index) in rulesets"
                :key="item.tag"
                class="inline-flex items-center gap-0.5 ps-2 pe-0.5 py-0.5 rounded-full bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container font-mono text-label-sm"
                dir="ltr"
                :title="rulesetDetail(item)"
              >
                <span data-digits="latin">{{ item.tag }} ({{ item.format }})</span>
                <button
                  type="button"
                  :aria-label="$t('actions.edit') + ' ' + item.tag"
                  :title="$t('actions.edit')"
                  class="inline-flex items-center justify-center w-5 h-5 rounded-full hover:bg-light-primary/10 dark:hover:bg-dark-primary/20 transition-colors cursor-pointer"
                  @click="showRulesetModal(index)"
                >
                  <span class="material-symbols-outlined text-[13px]" aria-hidden="true">edit</span>
                </button>
                <button
                  type="button"
                  :aria-label="$t('actions.del') + ' ' + item.tag"
                  :title="$t('actions.del')"
                  class="inline-flex items-center justify-center w-5 h-5 rounded-full text-light-error dark:text-dark-error hover:bg-light-error-container dark:hover:bg-dark-error-container transition-colors cursor-pointer"
                  @click="delRulesetOverlay[item.tag] = true"
                >
                  <span class="material-symbols-outlined text-[13px]" aria-hidden="true">delete</span>
                </button>
              </span>
            </div>
          </div>
          <button
            type="button"
            class="shrink-0 inline-flex items-center gap-1 px-2.5 py-1 rounded-lg border border-light-primary dark:border-dark-primary text-light-primary dark:text-dark-primary font-label text-label-sm hover:bg-light-primary-container dark:hover:bg-dark-primary-container transition-colors cursor-pointer self-start sm:self-auto sui-btn"
            @click="showRulesetModal(-1)"
          >
            <span class="material-symbols-outlined text-[15px]" aria-hidden="true">add</span>
            <span>{{ $t('rule.rulesetAdd') }}</span>
          </button>
        </article>
      </section>

      <!-- Row 5: dense 2-column rules bento tiles -->
      <section id="rules-grid-section" :aria-label="$t('rule.list')" class="flex flex-col gap-2">
        <div
          v-if="filteredRules.length === 0"
          id="rules-empty-section"
          :aria-label="$t('rule.list')"
          class="rounded-xl bg-light-surface dark:bg-dark-surface border border-dashed border-light-outline-variant dark:border-dark-outline-variant p-6 flex flex-col items-center justify-center text-center gap-2"
        >
          <div class="w-10 h-10 rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low flex items-center justify-center text-light-primary dark:text-dark-primary">
            <span class="material-symbols-outlined text-[20px]" aria-hidden="true">rule</span>
          </div>
          <h2 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface">{{ rules.length === 0 ? $t('rule.empty') : $t('rule.noMatch') }}</h2>
          <p class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ rules.length === 0 ? $t('rule.emptyHint') : $t('rule.noMatchHint') }}</p>
        </div>

        <div v-else class="grid grid-cols-1 lg:grid-cols-2 gap-2 items-stretch">
          <article
            v-for="entry in filteredRules"
            :key="entry.item.id"
            :data-rule-card="entry.index + 1"
            :data-search="searchText(entry.item, entry.index)"
            draggable="true"
            class="rule-card rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col justify-between gap-2 cursor-grab active:cursor-grabbing"
            :class="entry.item.enable === false ? 'opacity-60' : ''"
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
                  <h3 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface truncate">{{ $t('rule.priority', { n: entry.index + 1 }) }}<template v-if="entry.item.name"> · {{ entry.item.name }}</template></h3>
                  <span class="shrink-0 px-1.5 py-0.5 rounded-md bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant font-label text-label-sm">{{ ruleKind(entry.item) }}</span>
                </div>
              </div>

              <div class="flex items-center gap-1.5 shrink-0">
                <ToggleSwitch
                  :model-value="entry.item.enable !== false"
                  :label="$t('enable')"
                  :disabled="saving"
                  @update:model-value="toggleRule(entry.item, $event)"
                />
                <span class="shrink-0 px-2 py-0.5 rounded-full bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container font-mono text-label-sm" dir="ltr" data-digits="latin">{{ entry.item.rule.action ?? '-' }}</span>
              </div>
            </header>

            <div
              v-if="ruleConditions(entry.item.rule, actionKeys).length > 0"
              class="flex flex-wrap items-center gap-1 min-w-0"
              dir="ltr"
            >
              <span
                v-for="(condition, ci) in ruleConditions(entry.item.rule, actionKeys)"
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
                <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('rule.fieldOutbound') }}</dt>
                <dd class="font-mono text-mono-sm text-light-on-surface-variant dark:text-dark-on-surface-variant truncate" dir="ltr" data-digits="latin">{{ entry.item.rule.outbound ?? '-' }}</dd>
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
                  :aria-label="$t('actions.moveUp') + ' ' + (entry.index + 1)"
                  :title="$t('actions.moveUp')"
                  :disabled="entry.index == 0"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
                  @click="moveRule(entry.index, -1)"
                >
                  <span class="material-symbols-outlined" aria-hidden="true">arrow_upward</span>
                </button>
                <button
                  type="button"
                  :aria-label="$t('actions.moveDown') + ' ' + (entry.index + 1)"
                  :title="$t('actions.moveDown')"
                  :disabled="entry.index == rules.length - 1"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
                  @click="moveRule(entry.index, 1)"
                >
                  <span class="material-symbols-outlined" aria-hidden="true">arrow_downward</span>
                </button>
              </div>

              <div class="flex items-center gap-1 shrink-0">
                <button
                  type="button"
                  :aria-label="$t('actions.edit') + ' ' + $t('objects.rule') + ' ' + (entry.index + 1)"
                  :title="$t('actions.edit')"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
                  @click="showRuleModal(entry.index)"
                >
                  <span class="material-symbols-outlined" aria-hidden="true">edit</span>
                </button>
                <button
                  type="button"
                  :aria-label="$t('actions.del') + ' ' + $t('objects.rule') + ' ' + (entry.index + 1)"
                  :title="$t('actions.del')"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-error"
                  @click="delRuleOverlay[entry.item.id] = true"
                >
                  <span class="material-symbols-outlined" aria-hidden="true">delete</span>
                </button>
              </div>
            </footer>
          </article>
        </div>
      </section>

      <!-- Delete confirmations -->
      <template v-for="item in rulesets" :key="'del-rs-' + item.tag">
        <div
          v-if="delRulesetOverlay[item.tag]"
          role="dialog"
          aria-modal="true"
          :aria-label="$t('actions.del')"
          class="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-0 sm:p-gutter-md bg-light-on-background/40 dark:bg-dark-background/70 backdrop-blur-xs"
          @click.self="delRulesetOverlay[item.tag] = false"
        >
          <div class="w-full sm:max-w-sm rounded-t-2xl sm:rounded-2xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-gutter-lg flex flex-col gap-gutter-md shadow-xl">
            <h3 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface" data-digits="latin">{{ $t('actions.del') }} — {{ item.tag }}</h3>
            <p class="font-body text-body-md text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('confirm') }}</p>
            <div class="flex items-center justify-end gap-2">
              <button
                type="button"
                class="inline-flex items-center justify-center px-4 py-2 rounded-lg border border-light-error-container dark:border-dark-error-container text-light-error dark:text-dark-error font-label text-label-lg cursor-pointer sui-btn"
                @click="delRuleset(item.tag)"
              >
                {{ $t('yes') }}
              </button>
              <button
                type="button"
                class="inline-flex items-center justify-center px-4 py-2 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface dark:text-dark-on-surface font-label text-label-lg cursor-pointer sui-btn"
                @click="delRulesetOverlay[item.tag] = false"
              >
                {{ $t('no') }}
              </button>
            </div>
          </div>
        </div>
      </template>

      <template v-for="(item, index) in rules" :key="'del-r-' + item.id">
        <div
          v-if="delRuleOverlay[item.id]"
          role="dialog"
          aria-modal="true"
          :aria-label="$t('actions.del')"
          class="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-0 sm:p-gutter-md bg-light-on-background/40 dark:bg-dark-background/70 backdrop-blur-xs"
          @click.self="delRuleOverlay[item.id] = false"
        >
          <div class="w-full sm:max-w-sm rounded-t-2xl sm:rounded-2xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-gutter-lg flex flex-col gap-gutter-md shadow-xl">
            <h3 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface">{{ $t('actions.del') }} — {{ item.name ? item.name : $t('rule.priority', { n: index + 1 }) }}</h3>
            <p class="font-body text-body-md text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('confirm') }}</p>
            <div class="flex items-center justify-end gap-2">
              <button
                type="button"
                class="inline-flex items-center justify-center px-4 py-2 rounded-lg border border-light-error-container dark:border-dark-error-container text-light-error dark:text-dark-error font-label text-label-lg cursor-pointer sui-btn"
                @click="delRule(item)"
              >
                {{ $t('yes') }}
              </button>
              <button
                type="button"
                class="inline-flex items-center justify-center px-4 py-2 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface dark:text-dark-on-surface font-label text-label-lg cursor-pointer sui-btn"
                @click="delRuleOverlay[item.id] = false"
              >
                {{ $t('no') }}
              </button>
            </div>
          </div>
        </div>
      </template>
    </div>
  </div>
</template>

<script lang="ts" setup>
import Data from '@/store/modules/data'
import type { RouteRuleRow } from '@/store/modules/data'
import { httpClientTags, refDetour } from '@/plugins/httpClient'
import { computed, ref, onBeforeMount } from 'vue'
import RuleVue from '@/layouts/modals/Rule.vue'
import RulesetVue from '@/layouts/modals/Ruleset.vue'
import RulesetImport from '@/layouts/modals/RulesetImport.vue'
import RulesetPreset from '@/layouts/modals/RulesetPreset.vue'
import RuleImport from '@/layouts/modals/RuleImport.vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import { ruleConditions } from '@/plugins/ruleSummary'
import { Config } from '@/types/config'
import { actionKeys, logicalRule, rule, ruleset } from '@/types/rules'
import { FindDiff } from '@/plugins/utils'
import { useSaving } from '@/plugins/saving'
import { mergeEdits } from '@/plugins/mergeEdits'
import { i18n } from '@/locales'

// A routing rule as this page moves it around. The rule modal fills in a whole
// one, but an imported or preset rule carries only the keys it sets, and a
// logical rule carries its own, so nothing here is required.
type RuleEntry = Partial<rule & logicalRule>

// The route block of the base config as this page edits it: every field is
// optional, because the template clears them one at a time, and the rule-sets
// are the shape the modals produce rather than the narrower ones the generated
// config declares. The rules are not in it; they and the rule-sets are saved as
// soon as they change, everything else waits for the save button.
interface RouteBlock {
  rule_set?: ruleset[]
  final?: string
  default_domain_resolver?: string
  default_interface?: string
  default_http_client?: string
  default_mark?: number
  auto_detect_interface?: boolean
}

interface ConfigWithRoute {
  route?: RouteBlock
}

// What the rule-import modal hands back: the route block it parsed out of a
// pasted config.
interface ImportedRouteBlock {
  rules?: RuleEntry[]
  rule_set?: ruleset[]
  final?: string
}

const oldConfig = ref({})
const loading = ref(false)
const { saving, once } = useSaving()
const actionMenu = ref(false)
const searchQuery = ref('')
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

const route = computed((): RouteBlock => {
  const config = appConfig.value as unknown as ConfigWithRoute
  return config.route ?? {}
})

// Adding to a missing block is a user edit; reading one must not add it.
const ensureRoute = (): RouteBlock => {
  const config = appConfig.value as unknown as ConfigWithRoute
  if (!config.route) config.route = {}
  return config.route
}

// deepCompare returns true when both objects are equal, so the saved config
// means there is nothing to send.
const isSaved = computed(() => FindDiff.deepCompare(appConfig.value, oldConfig.value))

const saveConfig = async () => {
  loading.value = true
  const success = await Data().save("config", "set", appConfig.value)
  if (success) {
    oldConfig.value = JSON.parse(JSON.stringify(Data().config))
  }
  loading.value = false
}

const setRouteField = (field: 'final' | 'default_domain_resolver' | 'default_http_client', v: string) => {
  const data = ensureRoute()
  if (v) data[field] = v
  else delete data[field]
}

const defaultInterface = computed({
  get(): string { return route.value.default_interface ?? '' },
  set(v: string) {
    const data = ensureRoute()
    if (v) data.default_interface = v
    else delete data.default_interface
  }
})

const autoBind = computed({
  get(): boolean { return !!route.value.auto_detect_interface },
  set(v: boolean) {
    const data = ensureRoute()
    if (v) data.auto_detect_interface = true
    else delete data.auto_detect_interface
  }
})

const routeMark = computed({
  get() { return route.value.default_mark ?? 0 },
  set(v:number) {
    const data = ensureRoute()
    if (v > 0) data.default_mark = v
    else delete data.default_mark
  }
})

const clients = computed((): string[] => Data().clients.map(c => c.name))
const rules = computed((): RouteRuleRow[] => Data().rules)
const rulesets = computed((): ruleset[] => Array.isArray(route.value.rule_set) ? route.value.rule_set : [])
const rulesetTags = computed((): string[] => rulesets.value.map(rs => rs.tag))

const httpClients = computed((): string[] => httpClientTags())

const dnsTags = computed((): string[] => Data().dnsServers.map(s => s.tag).filter((t: string) => t?.length > 0))

const outboundTags = computed((): string[] => [
  ...(Data().outbounds?.map(o => o.tag) ?? []),
  ...(Data().endpoints?.map(e => e.tag) ?? [])
])

const inboundTags = computed((): string[] => [
  ...(Data().inbounds?.map(o => o.tag) ?? []),
  ...(Data().endpoints?.filter(e => e.listen_port > 0).map(e => e.tag) ?? [])
])

const ruleCount = (row: RouteRuleRow): number => {
  const item = row.rule as RuleEntry
  return item.rules ? item.rules.length : Object.keys(item).filter(r => r != 'type' && !actionKeys.includes(r)).length
}

const ruleKind = (row: RouteRuleRow): string => {
  const item = row.rule as RuleEntry
  return item.type == 'logical' ? i18n.global.t('rule.logical') + ' (' + item.mode + ')' : i18n.global.t('rule.simple')
}

const rulesetDetail = (item: ruleset): string => {
  const parts: string[] = [item.type == 'remote' ? i18n.global.t('ruleset.remote') : i18n.global.t('ruleset.local')]
  const detour = refDetour(item.http_client)
  if (detour) parts.push(detour)
  if (item.update_interval) parts.push(item.update_interval)
  return parts.join(' · ')
}

const searchText = (row: RouteRuleRow, index: number): string => {
  const item = row.rule as RuleEntry
  return [
    i18n.global.t('rule.priority', { n: index + 1 }),
    String(index + 1),
    row.name ?? '',
    item.action ?? '',
    item.outbound ?? '',
    ruleKind(row),
    i18n.global.t((item.invert ?? false) ? 'yes' : 'no'),
    String(ruleCount(row)),
    JSON.stringify(item),
  ].join(' ').toLowerCase()
}

const filteredRules = computed((): { item: RouteRuleRow, index: number }[] => {
  const entries = rules.value.map((item, index) => ({ item, index }))
  const query = searchQuery.value.trim().toLowerCase()
  if (!query) return entries
  return entries.filter(({ item, index }) => searchText(item, index).includes(query))
})

// By id and by tag, not by place: a poll may change the lists while a
// confirmation or a form is open.
const delRuleOverlay = ref<Record<number, boolean>>({})
const delRulesetOverlay = ref<Record<string, boolean>>({})

const ruleModal = ref({ visible: false, index: -1, id: 0, stamp: "", data: "", name: "" })
const showRuleModal = (index: number) => {
  const row = rules.value[index]
  ruleModal.value.index = index
  ruleModal.value.id = row?.id ?? 0
  ruleModal.value.stamp = row?.stamp ?? ''
  ruleModal.value.data = row ? JSON.stringify(row.rule) : ''
  ruleModal.value.name = row?.name ?? ''
  ruleModal.value.visible = true
}
const closeRuleModal = () => { ruleModal.value.visible = false }
const saveRuleModal = async (data: RuleEntry, name: string) => {
  const id = ruleModal.value.id
  const success = await once(() => id == 0
    ? Data().save('rules', 'new', { name: name, rule: data })
    : Data().save('rules', 'edit', { id: id, stamp: ruleModal.value.stamp, name: name, rule: data }))
  if (success) ruleModal.value.visible = false
}
const delRule = async (row: RouteRuleRow) => {
  delRuleOverlay.value[row.id] = false
  await once(() => Data().save('rules', 'del', { id: row.id, stamp: row.stamp }))
}

// A rule that is off keeps its place in the list, and the core is not given it.
const toggleRule = async (row: RouteRuleRow, enable: boolean) => {
  if ((row.enable !== false) === enable) return
  await once(() => Data().save('rules', 'edit', { ...row, enable: enable }))
}

// Runs a save that brings the base config back, or a newer one when it is
// refused, and puts the edits this page has not saved yet on top of it.
const savePart = async (send: () => Promise<boolean>): Promise<boolean> => {
  const copy = <T>(v: T): T => JSON.parse(JSON.stringify(v))
  // An absent list and an empty one are the same here.
  const withRuleSets = (config: Config): Config => ({ ...config, route: { ...config.route, rule_set: config.route?.rule_set ?? [] } })
  // The answer brings a config of its own; what is typed until then is in here.
  const page = appConfig.value
  const before = withRuleSets(JSON.parse(Data().storedConfig))
  const success = await send()
  const edited = withRuleSets(copy(page))
  const stored = withRuleSets(JSON.parse(Data().storedConfig))
  Data().config = <Config>mergeEdits(before, edited, copy(stored))
  oldConfig.value = stored
  return success
}

// The rule-sets are part of the base config, yet they are saved as soon as they
// change, like the rules: a rule can only name one that is stored. What is sent
// is the stored config with the new list, not the one this page is editing.
const saveRulesets = (list: ruleset[]): Promise<boolean> => savePart(() => {
  const config = JSON.parse(Data().storedConfig)
  config.route = { ...config.route, rule_set: list }
  return Data().save('config', 'set', config, undefined, true)
})

const rulesetModal = ref({ visible: false, index: -1, tag: "", data: "" })
const showRulesetModal = (index: number) => {
  const item = rulesets.value[index]
  rulesetModal.value.index = index
  rulesetModal.value.tag = item?.tag ?? ''
  rulesetModal.value.data = item ? JSON.stringify(item) : ''
  rulesetModal.value.visible = true
}
const closeRulesetModal = () => { rulesetModal.value.visible = false }
const saveRulesetModal = async (data: ruleset) => {
  const list = [...rulesets.value]
  const place = rulesetModal.value.index == -1 ? -1 : list.findIndex(rs => rs.tag == rulesetModal.value.tag)
  if (place == -1) list.push(data)
  else list[place] = data
  if (await once(() => saveRulesets(list))) rulesetModal.value.visible = false
}
const delRuleset = async (tag: string) => {
  delRulesetOverlay.value[tag] = false
  await once(() => saveRulesets(rulesets.value.filter(rs => rs.tag != tag)))
}

// A new order is saved at once, with the one it was made from: the server
// refuses it when that is not the order it holds any more. The next move waits
// for the answer, since it has to start from the new order.
const placeRule = async (id: number, to: number) => {
  const from = rules.value.map(r => r.id)
  const place = from.indexOf(id)
  if (place == -1 || place == to || to < 0 || to >= from.length) return
  const ids = from.filter(i => i != id)
  ids.splice(to, 0, id)
  await once(() => Data().save('rules', 'sort', { ids: ids, from: from }))
}

// Dragging is mouse-only: HTML5 drag and drop never starts from a touch in
// most mobile browsers, so the buttons are the way to reorder there (#1283).
const moveRule = (index: number, delta: number) => placeRule(rules.value[index].id, index + delta)

const draggedRule = ref<number | null>(null)
const onDrop = (index: number) => {
  if (draggedRule.value !== null) {
    const id = draggedRule.value
    draggedRule.value = null
    placeRule(id, index)
  }
}

// Rules come with the rule-sets they match on, and sometimes a final outbound,
// which belong to the base config. They are saved together, in one step, so
// that no rule is ever stored naming a rule-set that is not there.
async function importRoute(mode: 'merge' | 'replace', rows: RuleEntry[], ruleSets: ruleset[], final?: string): Promise<boolean> {
  return savePart(() => Data().save('rules', 'import', {
    mode: mode,
    rules: rows.map(r => ({ name: '', rule: r })),
    rule_set: ruleSets,
    final: final ?? '',
  }))
}

const importRulesModal = ref({ visible: false })

function showImportRule() {
  importRulesModal.value.visible = true
}

function closeImportRule() {
  importRulesModal.value.visible = false
}

async function saveImportRule(block: ImportedRouteBlock, mode: 'merge' | 'replace', applyFinal: boolean) {
  const final = applyFinal ? block.final : undefined
  if (await once(() => importRoute(mode, block.rules ?? [], block.rule_set ?? [], final))) {
    importRulesModal.value.visible = false
  }
}

const importRulesetsModal = ref({ visible: false })

function showImportRulesets() {
  importRulesetsModal.value.visible = true
}

function closeImportRulesets() {
  importRulesetsModal.value.visible = false
}

async function saveImportRulesets(items: ruleset[]) {
  if (await once(() => saveRulesets([...rulesets.value, ...items]))) importRulesetsModal.value.visible = false
}

const presetRulesetsModal = ref({ visible: false })

async function savePresetRulesets(items: ruleset[], rule: RuleEntry | null) {
  if (await once(() => importRoute('merge', rule ? [rule] : [], items))) {
    presetRulesetsModal.value.visible = false
  }
}

// The page's own delete actions, for tests that drive them directly.
defineExpose({ delRuleset, delRule })
</script>
