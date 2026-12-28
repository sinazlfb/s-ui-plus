<template>
  <ClientModal
    :id="modal.id"
    :name="modal.name"
    v-model="modal.visible"
    :visible="modal.visible"
    :groups="groups"
    :inbound-tags="inboundTags"
    @close="closeModal"
  />
  <ClientAddBulk
    v-model="addBulkModal"
    :visible="addBulkModal"
    :groups="groups"
    :inbound-tags="inboundTags"
    @close="closeAddBulk"
  />
  <ClientEditBulk
    v-model="editBulkModal"
    :visible="editBulkModal"
    :inbound-tags="inboundTags"
    :clients="localClients"
    @close="closeEditBulk"
  />
  <QrCode
    :name="qrcode.name"
    v-model="qrcode.visible"
    :visible="qrcode.visible"
    @close="closeQrCode"
  />
  <Stats
    v-model="stats.visible"
    :visible="stats.visible"
    :resource="stats.resource"
    :tag="stats.tag"
    :node="stats.node"
    @close="closeStats"
  />
  <Sessions
    v-model="sessions.visible"
    :visible="sessions.visible"
    resource="user"
    :tag="sessions.tag"
    @close="closeSessions"
  />

  <div class="-mx-gutter-md lg:-mx-gutter-xl -mt-gutter-md lg:-mt-gutter-xl -mb-28 lg:-mb-gutter-xl px-3 lg:px-4 pt-3 lg:pt-4 pb-20 lg:pb-4 flex flex-col">
    <div class="flex flex-col gap-2">
      <!-- Row 1: compact toolbar with tools, search and filters -->
      <section :aria-label="$t('client.filterBar')" class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2 flex flex-col lg:flex-row lg:items-center lg:justify-between gap-2">
        <div class="flex flex-wrap items-center gap-1.5 flex-1 min-w-0 w-full lg:w-auto">
          <button
            type="button"
            class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary transition-opacity cursor-pointer shrink-0 sui-btn"
            @click="showModal(0)"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">add_circle</span>
            <span class="font-label text-label-lg">{{ $t('actions.add') + ' ' + $t('objects.client') }}</span>
          </button>

          <!-- Bulk tools -->
          <div class="relative">
            <button
              type="button"
              :aria-label="$t('client.tools')"
              :title="$t('client.tools')"
              :aria-expanded="toolsMenu"
              class="sui-icon-btn"
              @click="toolsMenu = !toolsMenu"
            >
              <span class="material-symbols-outlined text-[17px]" aria-hidden="true">build</span>
            </button>
            <div
              v-if="toolsMenu"
              class="fixed inset-0 z-20"
              @click="toolsMenu = false"
            ></div>
            <div
              v-if="toolsMenu"
              role="menu"
              class="start-0 sui-menu"
            >
              <button
                type="button"
                role="menuitem"
                :disabled="bulkLoading"
                class="sui-menu-item"
                @click="setAllEnabled(true)"
              >
                <span class="material-symbols-outlined text-[15px] text-light-success dark:text-dark-success" aria-hidden="true">check_circle</span>
                <span>{{ $t('client.activateAll') }}</span>
              </button>
              <button
                type="button"
                role="menuitem"
                :disabled="bulkLoading"
                class="sui-menu-item"
                @click="setAllEnabled(false)"
              >
                <span class="material-symbols-outlined text-[15px] text-light-on-surface-variant dark:text-dark-on-surface-variant" aria-hidden="true">pause_circle</span>
                <span>{{ $t('client.deactivateAll') }}</span>
              </button>
              <button
                type="button"
                role="menuitem"
                class="sui-menu-item"
                @click="confirmResetTraffic"
              >
                <span class="material-symbols-outlined text-[15px] text-light-primary dark:text-dark-primary" aria-hidden="true">restart_alt</span>
                <span>{{ $t('client.resetUsage') }}</span>
              </button>
              <div class="my-1 border-t border-light-outline-variant dark:border-dark-outline-variant"></div>
              <button
                type="button"
                role="menuitem"
                class="sui-menu-item"
                @click="addBulk"
              >
                <span class="material-symbols-outlined text-[15px] text-light-success dark:text-dark-success" aria-hidden="true">person_add</span>
                <span>{{ $t('actions.addbulk') }}</span>
              </button>
              <button
                type="button"
                role="menuitem"
                class="sui-menu-item"
                @click="editBulk"
              >
                <span class="material-symbols-outlined text-[15px] text-light-primary dark:text-dark-primary" aria-hidden="true">edit</span>
                <span>{{ $t('actions.editbulk') }}</span>
              </button>
            </div>
          </div>

          <!-- Search -->
          <div class="relative w-full sm:w-auto sm:flex-1 sm:min-w-[160px] sm:max-w-xs">
            <span class="pointer-events-none absolute start-2.5 top-1/2 -translate-y-1/2 inline-flex items-center" aria-hidden="true">
            <span class="material-symbols-outlined text-[16px] text-light-on-surface-variant dark:text-dark-on-surface-variant">search</span>
          </span>
            <input
              v-model="searchQuery"
              type="search"
              :placeholder="$t('client.search')"
              :aria-label="$t('client.searchLabel')"
              class="sui-search"
            >
          </div>
        </div>

        <!-- Group & status filter pills -->
        <div class="flex items-center gap-1 overflow-x-auto max-w-full w-full lg:w-auto lg:shrink-0">
          <button
            type="button"
            class="sui-pill"
            :class="{ 'sui-pill-active': activeFilter === 'all' }"
            :aria-pressed="activeFilter === 'all'"
            @click="activeFilter = 'all'"
          >
            {{ $t('client.all', { count: clients.length }) }}
          </button>
          <button
            type="button"
            class="sui-pill"
            :class="{ 'sui-pill-active': activeFilter === 'online' }"
            :aria-pressed="activeFilter === 'online'"
            @click="activeFilter = 'online'"
          >
            {{ $t('online') }} ({{ onlineCount }})
          </button>
          <button
            v-for="g in filterGroups"
            :key="g"
            type="button"
            class="sui-pill"
            :class="{ 'sui-pill-active': activeFilter === 'group:' + g }"
            :aria-pressed="activeFilter === 'group:' + g"
            @click="activeFilter = 'group:' + g"
          >
            {{ g }}
          </button>
        </div>
      </section>

      <!-- Row 2: micro summary strip -->
      <section :aria-label="$t('client.summary')" class="grid grid-cols-2 lg:grid-cols-4 gap-2">
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('client.totalClients') }}</span>
          <span class="font-mono text-label-lg text-light-primary dark:text-dark-primary tabular-nums shrink-0" dir="ltr">{{ clients.length }}</span>
        </div>
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('main.onlineUsers') }}</span>
          <span class="font-label text-label-lg text-light-on-success-container dark:text-dark-success tabular-nums shrink-0">{{ onlineCount }} {{ $t('online') }}</span>
        </div>
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('client.totalUsage') }}</span>
          <span class="font-mono text-label-lg text-light-on-surface dark:text-dark-on-surface tabular-nums shrink-0" dir="ltr">{{ totalUsageText }}</span>
        </div>
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('client.nearExpiry') }}</span>
          <span class="font-label text-label-lg text-light-on-warning-container dark:text-dark-warning tabular-nums shrink-0">{{ $t('client.usersCount', { count: nearExpiryCount }) }}</span>
        </div>
      </section>

      <!-- Nodes that could not be reached -->
      <section v-if="nodeClientErrors.length > 0" class="rounded-xl bg-light-warning-container dark:bg-dark-warning-container border border-light-outline-variant dark:border-dark-outline-variant px-3 py-2 flex flex-col gap-1">
        <div class="flex items-center gap-1.5 text-light-on-warning-container dark:text-dark-on-warning-container">
          <span class="material-symbols-outlined text-[16px]" aria-hidden="true">warning</span>
          <span class="font-label text-label-sm">{{ $t('node.unreachable') }}</span>
        </div>
        <div
          v-for="e in nodeClientErrors"
          :key="e.nodeId"
          class="font-body text-label-sm text-light-on-warning-container dark:text-dark-on-warning-container"
        >
          {{ e.name || $t('node.target') }} — {{ e.error }}
        </div>
      </section>

      <!-- Row 3: dense client list -->
      <EmptyState
        v-if="filteredClients.length === 0"
        icon="person_add"
        :title="clients.length === 0 ? $t('client.empty') : $t('client.noMatch')"
        :hint="clients.length === 0 ? $t('client.emptyHint') : ''"
      >
        <button
          v-if="clients.length === 0"
          type="button"
          class="inline-flex items-center justify-center sui-btn bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90"
          @click="showModal(0)"
        >
          <span class="material-symbols-outlined" aria-hidden="true">add_circle</span>
          <span class="font-label text-label-lg">{{ $t('actions.add') }}</span>
        </button>
      </EmptyState>
      <section v-else :aria-label="$t('client.list')" class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant overflow-hidden">
        <div
          class="hidden md:grid md:grid-cols-[minmax(190px,1.4fr)_110px_minmax(175px,1.3fr)_80px_64px_86px_124px] items-center gap-2 px-3 py-2 bg-light-surface-container-low dark:bg-dark-surface-container-low border-b border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface-variant dark:text-dark-on-surface-variant"
        >
          <span class="font-label text-label-sm">{{ $t('client.userId') }}</span>
          <span class="font-label text-label-sm">{{ $t('client.status') }}</span>
          <span class="font-label text-label-sm">{{ $t('client.usageVolume') }}</span>
          <span class="font-label text-label-sm">{{ $t('date.expiry') }}</span>
          <span class="font-label text-label-sm text-center">{{ $t('pages.inbounds') }}</span>
          <span class="font-label text-label-sm">{{ $t('date.lastOnline') }}</span>
          <span class="font-label text-label-sm text-end">{{ $t('client.actions') }}</span>
        </div>

        <div class="divide-y divide-light-outline-variant dark:divide-dark-outline-variant">
          <article
            v-for="item in pagedClients"
            :key="item.name"
            data-client-card
            :data-group="item.group"
            :data-status="hasLocal(item) && isOnline(item.name) ? 'online' : 'offline'"
            :data-search="searchText(item)"
            class="px-3 py-2 flex flex-col gap-1.5 md:grid md:grid-cols-[minmax(190px,1.4fr)_110px_minmax(175px,1.3fr)_80px_64px_86px_124px] md:items-center md:gap-2 hover:bg-light-surface-container-low dark:hover:bg-dark-surface-container-low transition-colors"
            :class="{ 'opacity-60': item.enable === false }"
          >
            <!-- Name / ID -->
            <div class="flex items-center justify-between gap-2 min-w-0">
              <div class="flex items-center gap-2 min-w-0">
                <div class="w-7 h-7 shrink-0 rounded-lg bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-primary dark:text-dark-primary">
                  <span class="material-symbols-outlined text-[16px]" aria-hidden="true">person</span>
                </div>
                <div class="flex flex-col min-w-0">
                  <div class="flex items-center gap-1.5 min-w-0">
                    <h2 class="font-label text-label-lg text-light-on-surface dark:text-dark-on-surface truncate" :data-digits="!item.desc ? 'latin' : undefined">{{ item.desc || item.name }}</h2>
                    <span
                      v-if="item.group"
                      class="px-1.5 py-0.5 rounded-full font-label text-label-sm shrink-0"
                      :class="groupPillClass(item.group)"
                    >{{ item.group }}</span>
                    <span
                      v-for="s in nodeServers(item)"
                      :key="'server-' + s.node"
                      class="inline-flex items-center px-1.5 py-0.5 rounded-full bg-light-surface-container dark:bg-dark-surface-container-high text-light-on-surface-variant dark:text-dark-on-surface-variant font-label text-label-sm shrink-0 truncate max-w-[8rem]"
                      :title="s.nodeName"
                    >{{ s.nodeName }}</span>
                  </div>
                  <span class="font-mono text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant truncate" dir="ltr" data-digits="latin">{{ item.name }}</span>
                </div>
              </div>
              <button
                type="button"
                role="switch"
                :aria-checked="!!item.enable"
                :aria-label="$t('enable') + ' ' + item.name"
                :disabled="toggling[item.name]"
                class="md:hidden relative inline-flex h-4 w-8 shrink-0 items-center rounded-full p-0.5 transition-colors cursor-pointer disabled:opacity-60"
                :class="item.enable ? 'bg-light-primary dark:bg-dark-primary' : 'bg-light-outline dark:bg-dark-outline'"
                @click="toggleEnable(item, !item.enable)"
              >
                <span
                  class="inline-block h-3 w-3 rounded-full bg-light-surface dark:bg-dark-on-surface transform transition-transform"
                  :class="item.enable ? 'ltr:translate-x-4 rtl:-translate-x-4' : 'translate-x-0'"
                />
              </button>
            </div>

            <!-- Status -->
            <div class="flex items-center justify-between md:justify-start gap-2">
              <button
                v-if="hasLocal(item) && isOnline(item.name)"
                type="button"
                class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full bg-light-success-container dark:bg-dark-success-container text-light-on-success-container dark:text-dark-on-success-container font-label text-label-sm shrink-0 cursor-pointer"
                :title="$t('sessions.title')"
                :aria-label="$t('sessions.title')"
                @click="showSessions(item.name)"
              >
                <span class="w-1.5 h-1.5 rounded-full bg-light-success dark:bg-dark-success"></span>
                <span>{{ $t('online') }}</span>
              </button>
              <span
                v-else-if="hasLocal(item)"
                class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant font-label text-label-sm shrink-0"
              >{{ $t('node.offline') }}</span>
              <span v-else class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">-</span>
              <button
                type="button"
                role="switch"
                :aria-checked="!!item.enable"
                :aria-label="$t('enable') + ' ' + item.name"
                :disabled="toggling[item.name]"
                class="hidden md:inline-flex relative h-4 w-8 shrink-0 items-center rounded-full p-0.5 transition-colors cursor-pointer disabled:opacity-60"
                :class="item.enable ? 'bg-light-primary dark:bg-dark-primary' : 'bg-light-outline dark:bg-dark-outline'"
                @click="toggleEnable(item, !item.enable)"
              >
                <span
                  class="inline-block h-3 w-3 rounded-full bg-light-surface dark:bg-dark-on-surface transform transition-transform"
                  :class="item.enable ? 'ltr:translate-x-4 rtl:-translate-x-4' : 'translate-x-0'"
                />
              </button>
              <span class="md:hidden font-label text-label-sm tabular-nums" :class="expiryClass(item)">{{ $t('date.expiry') }}: {{ expiryText(item) }}</span>
            </div>

            <!-- Usage -->
            <div class="flex flex-col gap-1 min-w-0">
              <div class="flex items-center justify-between gap-2">
                <span class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums truncate" dir="ltr">{{ usagePair(item) }}</span>
                <span v-if="isUnlimited(item)" class="font-label text-label-sm text-light-on-success-container dark:text-dark-success shrink-0">{{ $t('client.free') }}</span>
                <span v-else class="font-mono text-label-sm tabular-nums shrink-0" :class="usagePercentClass(item)" dir="ltr">{{ usagePercent(item) }}%</span>
              </div>
              <div class="w-full h-1.5 rounded-full bg-light-surface-container dark:bg-dark-surface-container overflow-hidden">
                <div class="h-full rounded-full" :class="usageBarClass(item)" :style="{ width: usageBarWidth(item) }"></div>
              </div>
            </div>

            <!-- Expiry (desktop) -->
            <div class="hidden md:flex items-center">
              <span
                class="font-label text-label-sm tabular-nums"
                :class="expiryClass(item)"
                :title="expiryTitle(item)"
              >{{ expiryText(item) }}</span>
            </div>

            <!-- Inbounds -->
            <div class="hidden md:flex items-center justify-center">
              <span
                class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums"
                dir="ltr"
                :title="inboundTitle(item)"
              >{{ item.inboundRefs.length }}</span>
            </div>

            <!-- Last online -->
            <div class="hidden md:flex items-center">
              <span
                class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant tabular-nums"
                :title="lastOnlineTitle(item)"
              >{{ lastOnlineText(item.onlineAt) }}</span>
            </div>

            <!-- Actions -->
            <div class="flex items-center justify-between md:justify-end gap-1 pt-0.5 md:pt-0">
              <span class="md:hidden font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant tabular-nums">{{ $t('client.inboundsShort') }}: {{ item.inboundRefs.length }} · {{ lastOnlineText(item.onlineAt) }}</span>
              <div class="flex items-center gap-1 shrink-0">
                <button
                  type="button"
                  :aria-label="$t('actions.edit') + ' ' + $t('objects.client')"
                  :title="$t('actions.edit')"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
                  @click="showModal(item.id, item.name)"
                >
                  <span class="material-symbols-outlined text-[15px]" aria-hidden="true">edit</span>
                </button>
                <button
                  type="button"
                  :aria-label="$t('a11y.qrCode')"
                  :title="$t('a11y.qrCode')"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
                  @click="showQrCode(item.name)"
                >
                  <span class="material-symbols-outlined text-[15px]" aria-hidden="true">qr_code_2</span>
                </button>
                <button
                  v-if="Data().enableTraffic"
                  type="button"
                  :aria-label="$t('client.usageStats')"
                  :title="$t('client.usageStats')"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
                  @click="showStats(item)"
                >
                  <span class="material-symbols-outlined text-[15px]" aria-hidden="true">show_chart</span>
                </button>
                <button
                  type="button"
                  :aria-label="$t('actions.del') + ' ' + $t('objects.client')"
                  :title="$t('actions.del')"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-error"
                  @click="openDel(item)"
                >
                  <span class="material-symbols-outlined text-[15px]" aria-hidden="true">delete</span>
                </button>
              </div>
            </div>
          </article>

        </div>

        <!-- Paging -->
        <div v-if="totalRows > perPage" class="flex flex-wrap items-center justify-between gap-2 px-3 py-2 border-t border-light-outline-variant dark:border-dark-outline-variant">
          <label class="flex items-center gap-2 font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">
            <span>{{ $t('main.rowsPerPage') }}</span>
            <select
              :value="itemPerPage"
              class="h-8 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-body text-body-sm px-2 py-1 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
              @change="setItemPerPage(Number(($event.target as HTMLSelectElement).value))"
            >
              <option v-for="n in [10, 25, 50, 100]" :key="n" :value="n">{{ n }}</option>
            </select>
          </label>
          <div class="flex items-center gap-2">
            <button
              type="button"
              :disabled="page <= 1"
              :aria-label="$t('actions.prev')"
              class="inline-flex items-center justify-center w-7 h-7 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface-variant dark:text-dark-on-surface-variant disabled:opacity-40 cursor-pointer disabled:cursor-not-allowed sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
              @click="page--"
            >
              <span class="material-symbols-outlined text-[15px] rtl:rotate-180" aria-hidden="true">chevron_right</span>
            </button>
            <span class="font-mono text-mono-sm tabular-nums text-light-on-surface-variant dark:text-dark-on-surface-variant" dir="ltr">{{ page }} / {{ pageCount }}</span>
            <button
              type="button"
              :disabled="page >= pageCount"
              :aria-label="$t('actions.next')"
              class="inline-flex items-center justify-center w-7 h-7 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface-variant dark:text-dark-on-surface-variant disabled:opacity-40 cursor-pointer disabled:cursor-not-allowed"
              @click="page++"
            >
              <span class="material-symbols-outlined text-[15px] rtl:rotate-180" aria-hidden="true">chevron_left</span>
            </button>
          </div>
        </div>
      </section>
    </div>
  </div>

  <!-- Delete confirmation -->
  <div
    v-if="delTarget !== null"
    role="dialog"
    aria-modal="true"
    :aria-label="$t('actions.del')"
    class="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-0 sm:p-gutter-md bg-light-on-background/40 dark:bg-dark-background/70 backdrop-blur-xs"
    @click.self="delTarget = null"
  >
    <div class="w-full sm:max-w-sm rounded-t-2xl sm:rounded-2xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-gutter-lg flex flex-col gap-gutter-md shadow-xl">
      <h3 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface">{{ $t('actions.del') }}</h3>
      <p class="font-body text-body-md text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('confirm') }}</p>
      <div class="flex items-center justify-end gap-2">
        <button type="button" class="inline-flex items-center justify-center px-4 py-2 rounded-xl border border-light-error-container dark:border-dark-error-container text-light-error dark:text-dark-error font-label text-label-lg sui-btn" @click="confirmDelClient()">{{ $t('yes') }}</button>
        <button type="button" class="inline-flex items-center justify-center px-4 py-2 rounded-xl border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface dark:text-dark-on-surface font-label text-label-lg sui-btn" @click="delTarget = null">{{ $t('no') }}</button>
      </div>
    </div>
  </div>

  <!-- Reset all traffic confirmation -->
  <div
    v-if="resetTrafficModal"
    role="dialog"
    aria-modal="true"
    :aria-label="$t('client.resetUsage')"
    class="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-0 sm:p-gutter-md bg-light-on-background/40 dark:bg-dark-background/70 backdrop-blur-xs"
    @click.self="resetTrafficModal = false"
  >
    <div class="w-full sm:max-w-sm rounded-t-2xl sm:rounded-2xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-gutter-lg flex flex-col gap-gutter-md shadow-xl">
      <h3 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface">{{ $t('client.resetUsage') }}</h3>
      <p class="font-body text-body-md text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('confirm') }}</p>
      <div class="flex items-center justify-end gap-2">
        <button type="button" :disabled="resetTrafficLoading" class="inline-flex items-center justify-center px-4 py-2 rounded-xl border border-light-error-container dark:border-dark-error-container text-light-error dark:text-dark-error font-label text-label-lg sui-btn" @click="resetTraffic">{{ $t('yes') }}</button>
        <button type="button" class="inline-flex items-center justify-center px-4 py-2 rounded-xl border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface dark:text-dark-on-surface font-label text-label-lg sui-btn" @click="resetTrafficModal = false">{{ $t('no') }}</button>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import Data from '@/store/modules/data'
import ClientModal from '@/layouts/modals/Client.vue'
import ClientAddBulk from '@/layouts/modals/ClientAddBulk.vue'
import ClientEditBulk from '@/layouts/modals/ClientEditBulk.vue'
import QrCode from '@/layouts/modals/QrCode.vue'
import Stats from '@/layouts/modals/Stats.vue'
import Sessions from '@/layouts/modals/Sessions.vue'
import EmptyState from '@/components/EmptyState.vue'
import { Client } from '@/types/clients'
import { Inbound } from '@/types/inbounds'
import { NodeClientError } from '@/types/nodes'
import { computed, onMounted, ref, watch } from 'vue'
import { i18n, locale } from '@/locales'
import HttpUtils from '@/plugins/httputil'

// Where one user has a client: on this server when node is 0, else on the
// node with that id. id is the client's own id on that server.
interface ServerRef {
  node: number
  nodeName: string
  id: number
}

// One inbound the user is attached to: the id is the inbound's own on the
// server it lives on (0 is this server).
interface InboundRef {
  node: number
  id: number
}

// A user as the page lists them: the same name is the same user on every
// server, so a client of this server and a node's client of the same name
// are one row that carries every server the user lives on.
type ClientRow = Client & {
  id: number
  createdAt: number
  onlineAt: number
  servers: ServerRef[]
  inboundRefs: InboundRef[]
}

// This server's clients as the bulk tools take them.
const localClients = computed((): Client[] => {
  return (Data().clients ?? []).map(c => ({ ...c, id: c.id ?? 0 }))
})

// Every user once: this server's clients first, then a node's client that
// is not already a row under the same name. The row's own fields come from
// the first server the user is on, the usage adds up the servers', and the
// inbounds are kept per server since their ids are each server's own.
const clients = computed((): ClientRow[] => {
  const rows: ClientRow[] = []
  const byName = new Map<string, ClientRow>()
  const add = (c: Client, node: number, nodeName: string) => {
    const id = c.id ?? 0
    const inbounds = c.inbounds ?? []
    let row = byName.get(c.name)
    if (!row) {
      row = {
        ...c,
        id: node == 0 ? id : 0,
        createdAt: c.createdAt ?? 0,
        onlineAt: c.onlineAt ?? 0,
        servers: [],
        inboundRefs: [],
        up: 0,
        down: 0,
        totalUp: 0,
        totalDown: 0,
      }
      byName.set(c.name, row)
      rows.push(row)
    }
    row.servers.push({ node, nodeName, id })
    row.inboundRefs.push(...inbounds.map(i => ({ node, id: i })))
    row.up += c.up ?? 0
    row.down += c.down ?? 0
    row.totalUp = (row.totalUp ?? 0) + (c.totalUp ?? c.up ?? 0)
    row.totalDown = (row.totalDown ?? 0) + (c.totalDown ?? c.down ?? 0)
    row.onlineAt = Math.max(row.onlineAt, c.onlineAt ?? 0)
  }
  for (const c of Data().clients ?? []) add(c, 0, '')
  for (const c of Data().nodeClients ?? []) add(c, c.node_id, c.node_name)
  return rows
})

const hasLocal = (item: ClientRow): boolean => item.servers.some(s => s.node == 0)
const nodeServers = (item: ClientRow): ServerRef[] => item.servers.filter(s => s.node > 0)

const nodeClientErrors = computed((): NodeClientError[] => {
  return Data().nodeClientErrors ?? []
})

onMounted(() => {
  Data().loadNodeClients()
  Data().loadNodeInbounds()
})

const inbounds = computed((): Inbound[] => {
  return Data().inbounds?? []
})

// Only the inbound types that declare users are in the union, but any inbound
// can carry one, so the field is read through a shape that only says that.
const inboundTags = computed((): { title: string, value: number }[] => {
  if (!inbounds.value) return []
  return inbounds.value?.filter(i => i.tag != "" && (i as { users?: unknown }).users).map(i => { return { title: i.tag, value: i.id } })
})

const groups = computed((): string[] => {
  return Array.from(new Set([
    ...(Data().clients ?? []).map(c => c.group),
    ...(Data().nodeClients ?? []).map(c => c.group),
  ].filter(g => g !== '')))
})

const filterGroups = computed((): string[] => {
  return Array.from(new Set(clients.value.map(c => c.group).filter(g => g !== '')))
})

const itemPerPage = ref(localStorage.getItem('items-per-page') || '10')

const setItemPerPage = (items: number) => {
  itemPerPage.value = items.toString()
  localStorage.setItem('items-per-page', items.toString())
}

const searchQuery = ref('')
const activeFilter = ref('all')

const isOnline = (cname: string): boolean => Data().onlines?.user?.includes(cname) ?? false

const onlineCount = computed((): number => Data().onlines?.user?.length ?? 0)

const searchText = (item: ClientRow): string => {
  return [item.name, item.desc, item.group, item.remark ?? '', ...item.servers.map(s => s.nodeName)].join(' ').toLowerCase()
}

const filteredClients = computed((): ClientRow[] => {
  const query = searchQuery.value.trim().toLowerCase()
  return clients.value.filter(item => {
    if (activeFilter.value === 'online' && (!hasLocal(item) || !isOnline(item.name))) return false
    if (activeFilter.value.startsWith('group:') && item.group !== activeFilter.value.slice(6)) return false
    if (!query) return true
    return searchText(item).includes(query)
  })
})

// The redesign lists the clients in its own dense list, so paging is done here
// with the same page size the old table kept.
const page = ref(1)
const perPage = computed((): number => {
  const n = Number(itemPerPage.value)
  return n > 0 ? n : 10
})
const totalRows = computed((): number => filteredClients.value.length)
const pageCount = computed((): number => Math.max(1, Math.ceil(totalRows.value / perPage.value)))
const pagedClients = computed((): ClientRow[] => {
  const start = (page.value - 1) * perPage.value
  return filteredClients.value.slice(start, start + perPage.value)
})
watch([totalRows, perPage], () => {
  if (page.value > pageCount.value) page.value = pageCount.value
  if (page.value < 1) page.value = 1
})
watch([searchQuery, activeFilter], () => { page.value = 1 })

// The summary strip and the list use the same compact Latin figures as the
// prototype: two decimals, one unit at the end.
const BYTE_UNITS = [1024 ** 0, 1024, 1024 ** 2, 1024 ** 3, 1024 ** 4, 1024 ** 5]
const UNIT_NAMES = ['B', 'KB', 'MB', 'GB', 'TB', 'PB']

const unitIndex = (bytes: number): number => {
  let u = 0
  while (u < BYTE_UNITS.length - 1 && bytes >= BYTE_UNITS[u + 1]) u++
  return u
}

const formatSize = (bytes: number): string => {
  const value = Math.max(0, bytes || 0)
  const u = unitIndex(value)
  return (value / BYTE_UNITS[u]).toFixed(2) + ' ' + UNIT_NAMES[u]
}

const totalUsage = computed((): number => {
  return clients.value.reduce((sum, c) => sum + (c.up ?? 0) + (c.down ?? 0), 0)
})
const totalUsageText = computed((): string => formatSize(totalUsage.value))

const nearExpiryCount = computed((): number => {
  const now = Date.now() / 1000
  return clients.value.filter(c => c.expiry > now && c.expiry - now <= 3 * 86400).length
})

const usedBytes = (item: ClientRow): number => (item.up ?? 0) + (item.down ?? 0)
const isUnlimited = (item: ClientRow): boolean => !item.volume || item.volume <= 0

const usagePercent = (item: ClientRow): number => {
  return item.volume > 0 ? Math.round(usedBytes(item) * 100 / item.volume) : 0
}

const usagePair = (item: ClientRow): string => {
  const used = usedBytes(item)
  if (isUnlimited(item)) return formatSize(used) + ' / ∞'
  const u = unitIndex(Math.max(used, item.volume))
  const figure = (v: number): string => (v / BYTE_UNITS[u]).toFixed(2)
  return figure(used) + ' / ' + figure(item.volume) + ' ' + UNIT_NAMES[u]
}

const usagePercentClass = (item: ClientRow): string => {
  if (usagePercent(item) >= 100) return 'text-light-error dark:text-dark-error'
  if (usagePercent(item) > 90) return 'text-light-on-warning-container dark:text-dark-warning'
  return 'text-light-primary dark:text-dark-primary'
}

const usageBarClass = (item: ClientRow): string => {
  if (isUnlimited(item)) return 'bg-light-success dark:bg-dark-success'
  if (usagePercent(item) >= 100) return 'bg-light-error dark:bg-dark-error'
  if (usagePercent(item) > 90) return 'bg-light-warning dark:bg-dark-warning'
  return 'bg-light-primary dark:bg-dark-primary'
}

const usageBarWidth = (item: ClientRow): string => {
  if (isUnlimited(item)) return '100%'
  return Math.min(100, usagePercent(item)) + '%'
}

const expiryText = (item: ClientRow): string => {
  if (!item.expiry || item.expiry <= 0) return i18n.global.t('unlimited')
  const remain = item.expiry - Date.now() / 1000
  if (remain <= 0) return i18n.global.t('date.expired')
  return i18n.global.t('client.days', { count: Math.ceil(remain / 86400) })
}

const expiryClass = (item: ClientRow): string => {
  if (!item.expiry || item.expiry <= 0) return 'text-light-on-success-container dark:text-dark-success'
  const remain = item.expiry - Date.now() / 1000
  if (remain <= 0) return 'text-light-error dark:text-dark-error'
  if (remain <= 3 * 86400) return 'text-light-on-warning-container dark:text-dark-warning'
  return 'text-light-primary dark:text-dark-primary'
}

const expiryTitle = (item: ClientRow): string => {
  return item.expiry > 0 ? new Date(item.expiry * 1000).toLocaleString(locale) : ''
}

// The first group is the one the prototype highlights; the rest stay neutral.
const groupPillClass = (group: string): string => {
  if (group && group === filterGroups.value[0]) {
    return 'bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container'
  }
  return 'bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant'
}

const lastOnlineTitle = (item: ClientRow): string => {
  return item.onlineAt > 0 ? new Date(item.onlineAt * 1000).toLocaleString(locale) : ''
}

const lastOnlineText = (ts: number): string => {
  if (!ts) return '-'
  const date = new Date(ts * 1000)
  const now = new Date()
  if (date.toDateString() === now.toDateString()) {
    return date.toLocaleTimeString(locale, { hour: '2-digit', minute: '2-digit', second: '2-digit', hour12: false })
  }
  return date.toLocaleDateString(locale)
}

const inboundTitle = (item: ClientRow): string => {
  const tagsOf = (node: number) => node == 0
    ? inbounds.value.map(i => ({ id: i.id, tag: i.tag }))
    : (Data().nodeInbounds ?? []).filter(i => i.node_id == node).map(i => ({ id: i.id, tag: i.tag }))
  const lines: string[] = []
  for (const ref of item.inboundRefs) {
    const tag = tagsOf(ref.node).find(inb => inb.id == ref.id)?.tag ?? ''
    if (tag == '') continue
    const server = item.servers.find(s => s.node == ref.node)
    lines.push(ref.node > 0 && server?.nodeName ? server.nodeName + ' · ' + tag : tag)
  }
  return lines.join('\n')
}

const toolsMenu = ref(false)
const bulkLoading = ref(false)

const setAllEnabled = async (enable: boolean) => {
  toolsMenu.value = false
  const targets = localClients.value.filter(c => c.enable !== enable)
  if (targets.length === 0) return
  const payload = <Client[]>JSON.parse(JSON.stringify(targets.map(c => ({ ...c, enable }))))
  bulkLoading.value = true
  await Data().save("clients", "editbulk", payload)
  bulkLoading.value = false
}

const delTarget = ref<ClientRow | null>(null)
const openDel = (item: ClientRow) => { delTarget.value = item }
const confirmDelClient = async () => {
  if (delTarget.value !== null) {
    // The user is one across servers: every client of that name is removed.
    for (const server of delTarget.value.servers) {
      await delClient(server.id, server.node)
    }
  }
  delTarget.value = null
}

const modal = ref({
  visible: false,
  id: 0,
  name: '',
})

const showModal = async (id: number, name: string = '') => {
  modal.value.id = id
  modal.value.name = name
  modal.value.visible = true
}
const closeModal = () => {
  modal.value.visible = false
}

const toggling = ref<Record<string, boolean>>({})

const toggleEnable = async (item: ClientRow, val: boolean) => {
  if (item.enable === val) return
  toggling.value = { ...toggling.value, [item.name]: true }
  for (const server of item.servers) {
    const full = await Data().loadClients(server.id, server.node || undefined)
    if (full?.id) {
      full.enable = val
      await Data().save("clients", "edit", full, undefined, server.node || undefined)
    }
  }
  toggling.value = { ...toggling.value, [item.name]: false }
}

const delClient = async (id: number, node: number = 0) => {
  await Data().save("clients", "del", id, undefined, node || undefined)
}

const qrcode = ref({
  visible: false,
  name: '',
})

const showQrCode = (name: string) => {
  qrcode.value.name = name
  qrcode.value.visible = true
}
const closeQrCode = () => {
  qrcode.value.visible = false
}

const stats = ref({
  visible: false,
  resource: "user",
  tag: "",
  node: 0,
})

// Traffic is kept per server: this server's history is shown when the user
// has a client here, else the first node's.
const showStats = (item: ClientRow) => {
  const server = item.servers.find(s => s.node == 0) ?? item.servers[0]
  stats.value.tag = item.name
  stats.value.node = server?.node ?? 0
  stats.value.visible = true
}
const closeStats = () => {
  stats.value.visible = false
}

const sessions = ref({
  visible: false,
  tag: "",
})

const showSessions = (tag: string) => {
  sessions.value.tag = tag
  sessions.value.visible = true
}
const closeSessions = () => {
  sessions.value.visible = false
}

const addBulkModal = ref(false)

const addBulk = () => {
  addBulkModal.value = true
  toolsMenu.value = false
}

const closeAddBulk = () => {
  addBulkModal.value = false
}

const editBulkModal = ref(false)

const editBulk = () => {
  editBulkModal.value = true
  toolsMenu.value = false
}

const closeEditBulk = () => {
  editBulkModal.value = false
}

const resetTrafficModal = ref(false)
const resetTrafficLoading = ref(false)

const confirmResetTraffic = () => {
  resetTrafficModal.value = true
  toolsMenu.value = false
}

const resetTraffic = async () => {
  resetTrafficLoading.value = true
  const msg = await HttpUtils.post('api/resetTraffic', {})
  resetTrafficLoading.value = false
  if (msg.success) {
    resetTrafficModal.value = false
    await Data().loadData()
  }
}
</script>
