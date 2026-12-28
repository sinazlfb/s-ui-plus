<template>
  <AdminModal
    v-model="editModal.visible"
    :visible="editModal.visible"
    :user="editModal.user"
    @close="closeEditModal"
    @save="saveEditModal"
  />
  <ChangeModal
    v-model="changesModal.visible"
    :visible="changesModal.visible"
    :admins="users.map((u:any) => u.username)"
    :actor="changesModal.actor"
    @close="closeChangesModal"
  />
  <TokenModal
    v-model="tokenModal.visible"
    :visible="tokenModal.visible"
    @close="closeTokenModal"
    @updated="setTokens"
  />

  <div class="-mx-gutter-md lg:-mx-gutter-xl -mt-gutter-md lg:-mt-gutter-xl -mb-28 lg:-mb-gutter-xl px-3 lg:px-4 pt-3 lg:pt-4 pb-20 lg:pb-4 flex flex-col">
    <div class="flex flex-col gap-2">
      <!-- Row 1: compact action and search bar -->
      <section :aria-label="$t('admin.filterBar')" class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2 flex flex-col lg:flex-row lg:items-center lg:justify-between gap-2">
        <div class="flex flex-wrap items-center gap-1.5 flex-1 min-w-0 w-full lg:w-auto">
          <button
            type="button"
            class="inline-flex items-center justify-center gap-1.5 px-3 py-1.5 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary transition-opacity cursor-pointer shrink-0 sui-btn"
            @click="showChangesModal('')"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">history</span>
            <span class="font-label text-label-lg">{{ $t('admin.changes') }}</span>
          </button>

          <button
            type="button"
            class="inline-flex items-center justify-center gap-1.5 px-2.5 py-1.5 rounded-lg bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container hover:opacity-90 transition-opacity cursor-pointer shrink-0 sui-btn"
            @click="showTokenModal()"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">key</span>
            <span class="font-label text-label-lg">{{ $t('admin.api.token') }}</span>
          </button>
        </div>

        <div class="relative w-full lg:w-56 shrink-0">
          <span class="pointer-events-none absolute start-2.5 top-1/2 -translate-y-1/2 inline-flex items-center" aria-hidden="true">
            <span class="material-symbols-outlined text-[16px] text-light-on-surface-variant dark:text-dark-on-surface-variant">search</span>
          </span>
          <input
            id="admins-search"
            v-model="searchQuery"
            type="search"
            :placeholder="$t('admin.search')"
            :aria-label="$t('admin.searchLabel')"
            class="sui-search"
          >
        </div>
      </section>

      <!-- Row 2: micro summary strip -->
      <section :aria-label="$t('admin.summary')" class="grid grid-cols-2 lg:grid-cols-4 gap-2">
        <div class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant px-3 py-2 flex items-center justify-between gap-2">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('admin.totalAdmins') }}</span>
          <span class="font-label text-label-lg text-light-primary dark:text-dark-primary tabular-nums shrink-0">{{ $t('admin.adminCount', { count: users.length }) }}</span>
        </div>
        <div class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant px-3 py-2 flex items-center justify-between gap-2">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('admin.lastLogin') }}</span>
          <span class="font-mono text-label-lg text-light-on-surface dark:text-dark-on-surface tabular-nums shrink-0" dir="ltr">{{ latestAdmin?.loginTime ?? '-' }}</span>
        </div>
        <div class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant px-3 py-2 flex items-center justify-between gap-2">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('admin.activeIp') }}</span>
          <span class="font-mono text-label-lg text-light-on-surface dark:text-dark-on-surface tabular-nums shrink-0" dir="ltr" data-digits="latin">{{ latestAdmin?.ip ?? '-' }}</span>
        </div>
        <div class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant px-3 py-2 flex items-center justify-between gap-2">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('admin.api.title') }}</span>
          <span id="summary-tokens-count" class="font-label text-label-lg text-light-on-surface-variant dark:text-dark-on-surface-variant tabular-nums shrink-0">{{ $t('admin.tokenCount', { count: tokens.length }) }}</span>
        </div>
      </section>

      <!-- Row 3: dense two-column admin cards and recent audit table -->
      <section :aria-label="$t('admin.bento')" class="grid grid-cols-1 lg:grid-cols-2 gap-2 items-start">
        <!-- Admin cards column -->
        <div class="flex flex-col gap-2">
          <article
            v-for="entry in filteredUsers"
            :key="entry.item.id"
            :data-admin-card="entry.item.username"
            :data-search="searchTextUser(entry.item)"
            class="admin-card rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col justify-between gap-2"
          >
            <header class="flex items-center justify-between gap-2">
              <div class="flex items-center gap-2 min-w-0">
                <div class="w-8 h-8 shrink-0 rounded-lg bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-primary dark:text-dark-primary">
                  <span class="material-symbols-outlined text-[18px]" aria-hidden="true">person</span>
                </div>
                <div class="flex items-center gap-1.5 min-w-0">
                  <h2 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface truncate" dir="ltr" data-digits="latin">{{ entry.item.username }}</h2>
                  <span class="shrink-0 px-1.5 py-0.5 rounded-md bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container font-label text-label-sm">{{ $t('admin.roleFull') }}</span>
                </div>
              </div>

              <span class="shrink-0 inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-light-success-container dark:bg-dark-success-container text-light-on-success-container dark:text-dark-on-success-container font-label text-label-sm">
                <span class="w-1.5 h-1.5 rounded-full bg-light-success dark:bg-dark-success" aria-hidden="true"></span>
                <span>{{ $t('main.info.active') }}</span>
              </span>
            </header>

            <dl class="grid grid-cols-2 sm:grid-cols-4 gap-1.5">
              <div class="flex items-center justify-between gap-1.5 px-1.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('admin.date') }}</dt>
                <dd class="font-body text-label-sm text-light-on-surface dark:text-dark-on-surface tabular-nums truncate">{{ entry.item.loginDate }}</dd>
              </div>
              <div class="flex items-center justify-between gap-1.5 px-1.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('admin.time') }}</dt>
                <dd class="font-mono text-label-sm text-light-on-surface dark:text-dark-on-surface tabular-nums truncate" dir="ltr">{{ entry.item.loginTime }}</dd>
              </div>
              <div class="flex items-center justify-between gap-1.5 px-1.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60 col-span-2">
                <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('admin.lastIp') }}</dt>
                <dd class="font-mono text-mono-sm text-light-primary dark:text-dark-primary tabular-nums truncate" dir="ltr" data-digits="latin">{{ entry.item.ip }}</dd>
              </div>
            </dl>

            <footer class="flex items-center justify-between gap-2 pt-1.5 border-t border-light-outline-variant/60 dark:border-dark-outline-variant/60">
              <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant truncate">{{ $t('admin.fullAccess') }}</span>
              <div class="flex items-center gap-1 shrink-0">
                <button
                  type="button"
                  :aria-label="$t('actions.edit') + ' ' + $t('objects.user') + ' ' + entry.item.username"
                  :title="$t('actions.edit')"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
                  @click="showEditModal(entry.item)"
                >
                  <span class="material-symbols-outlined" aria-hidden="true">manage_accounts</span>
                </button>
                <button
                  type="button"
                  :aria-label="$t('admin.changesDetails') + ' ' + entry.item.username"
                  :title="$t('admin.changes')"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
                  @click="showChangesModal(entry.item.username)"
                >
                  <span class="material-symbols-outlined" aria-hidden="true">receipt_long</span>
                </button>
              </div>
            </footer>
          </article>
        </div>

        <!-- Recent audit column -->
        <article class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col gap-2">
          <header class="flex items-center justify-between gap-2">
            <div class="flex items-center gap-2 min-w-0">
              <div class="w-8 h-8 shrink-0 rounded-lg bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-primary dark:text-dark-primary">
                <span class="material-symbols-outlined text-[18px]" aria-hidden="true">history</span>
              </div>
              <div class="flex items-center gap-1.5 min-w-0">
                <h2 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface truncate">{{ $t('admin.recentAudit') }}</h2>
                <span class="shrink-0 px-1.5 py-0.5 rounded-md bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant font-mono text-label-sm tabular-nums" dir="ltr">{{ changes.length }}</span>
              </div>
            </div>

            <button
              type="button"
              class="shrink-0 inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container font-label text-label-sm hover:opacity-90 transition-opacity cursor-pointer"
              @click="showChangesModal('')"
            >
              <span>{{ $t('admin.viewAll') }}</span>
              <span class="material-symbols-outlined text-[14px]" aria-hidden="true">open_in_new</span>
            </button>
          </header>

          <div class="overflow-x-auto rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
            <table class="w-full text-right border-collapse">
              <thead class="bg-light-surface-container-low dark:bg-dark-surface-container-low border-b border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                <tr>
                  <th class="px-2.5 py-1.5 font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">ID</th>
                  <th class="px-2.5 py-1.5 font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('admin.auditTime') }}</th>
                  <th class="px-2.5 py-1.5 font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('admin.key') }}</th>
                  <th class="px-2.5 py-1.5 font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant text-left">{{ $t('admin.action') }}</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-light-outline-variant/60 dark:divide-dark-outline-variant/60">
                <tr v-if="recentChanges.length === 0">
                  <td colspan="4" class="px-2.5 py-3 text-center font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('admin.noChanges') }}</td>
                </tr>
                <tr
                  v-for="item in recentChanges"
                  :key="item.id"
                  class="hover:bg-light-surface-container-low/70 dark:hover:bg-dark-surface-container-low/70"
                >
                  <td class="px-2.5 py-1.5 font-mono text-mono-sm tabular-nums" dir="ltr">{{ item.id }}</td>
                  <td class="px-2.5 py-1.5 font-body text-label-sm tabular-nums">{{ dateTimeFormatted(item.dateTime) }}</td>
                  <td class="px-2.5 py-1.5 font-mono text-mono-sm text-light-on-surface-variant dark:text-dark-on-surface-variant" dir="ltr" data-digits="latin">{{ item.key }}</td>
                  <td class="px-2.5 py-1.5 text-left">
                    <span class="inline-flex px-2 py-0.5 rounded-full font-label text-label-sm" :class="actionClass(item.action)">{{ actionLabel(item.action) }}</span>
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
import AdminModal from '@/layouts/modals/Admin.vue'
import ChangeModal  from '@/layouts/modals/Changes.vue'
import TokenModal from '@/layouts/modals/Token.vue'
import { i18n } from '@/locales'
import HttpUtils from '@/plugins/httputil'
import { Ref, ref, inject, onMounted, computed } from 'vue'

const loading:Ref = inject('loading')?? ref(false)

// One admin as api/users answers it. lastLogin is the date, the time and the
// address in a single space separated string.
interface AdminAccount {
  id: number
  username: string
  lastLogin: string
}

// A card on this page: the last login already split into its parts.
interface AdminRow {
  id: number
  username: string
  loginDate: string
  loginTime: string
  ip: string
  loginTs: number
}

// What the credential modal emits.
interface CredentialChange {
  id?: number
  oldPass: string
  newUsername: string
  newPass: string
}

interface ApiToken {
  id: number
  desc: string
  token: string
  expiry: number
  userId?: number
}

interface Change {
  id: number
  dateTime: number
  actor: string
  key: string
  action: string
  obj?: unknown
  index?: number
}

const users = ref(<AdminRow[]>[])
const tokens = ref(<ApiToken[]>[])
const changes = ref(<Change[]>[])
const searchQuery = ref('')

onMounted(async () => {
  loading.value = true
  await Promise.all([loadData(), loadTokens(), loadChanges()])
  loading.value = false
})

const loadData = async () => {
  const msg = await HttpUtils.get<AdminAccount[]>('api/users')
  if (msg.success) {
    users.value = []
    if (Array.isArray(msg.obj)) {
      msg.obj.forEach(u => {
        const lastLogin = u.lastLogin.split(" ")
        const localLastLogin = lastLogin.length > 2 ? dateFormatted(Date.parse(lastLogin[0] + " " + lastLogin[1])) : "- -"
        const loginDateTime = localLastLogin.split(" ")
        users.value.push({
          id: u.id,
          username: u.username,
          loginDate: loginDateTime[0].replace(/[،,]+$/, ''),
          loginTime: loginDateTime[1],
          ip: lastLogin[2]?? "-",
          loginTs: lastLogin.length > 2 ? (Date.parse(lastLogin[0] + " " + lastLogin[1]) || 0) : 0,
        })
      })
    }
  }
}

const loadTokens = async () => {
  const msg = await HttpUtils.get<ApiToken[]>('api/tokens')
  if (msg.success) {
    tokens.value = Array.isArray(msg.obj) ? msg.obj : []
  }
}

const loadChanges = async () => {
  const msg = await HttpUtils.get<Change[]>('api/changes', { a: '', k: '', c: 10 })
  if (msg.success) {
    changes.value = Array.isArray(msg.obj) ? msg.obj : []
  }
}

const setTokens = (list: ApiToken[]) => {
  tokens.value = Array.isArray(list) ? list : []
}

const locale = computed((): string => {
  const l = i18n.global.locale.value
  switch (l) {
    case "zhHans":
      return "zh-cn"
    case "zhHant":
      return "zh-tw"
    default:
      return l
  }
})

const dateFormatted = (dt: number): string => {
  const date = new Date(dt)
  return date.toLocaleString(locale.value)
}

const dateTimeFormatted = (dt: number): string => {
  const date = new Date(dt*1000)
  return date.toLocaleTimeString(locale.value)
}

const latestAdmin = computed((): AdminRow | null => {
  let latest: AdminRow | null = null
  for (const user of users.value) {
    if (!latest || (user.loginTs ?? 0) > (latest.loginTs ?? 0)) latest = user
  }
  return latest
})

const searchTextUser = (item: AdminRow): string => {
  return [
    item.username,
    item.loginDate,
    item.loginTime,
    item.ip,
  ].join(' ').toLowerCase()
}

const filteredUsers = computed((): { item: AdminRow, index: number }[] => {
  const entries = users.value.map((item, index) => ({ item, index }))
  const query = searchQuery.value.trim().toLowerCase()
  if (!query) return entries
  return entries.filter(({ item }) => searchTextUser(item).includes(query))
})

const recentChanges = computed((): Change[] => changes.value.slice(0, 4))

const actionLabel = (action?: string): string => {
  if (!action) return '-'
  const key = 'actions.' + action
  const label = i18n.global.t(key)
  return label == key ? action : label
}

const actionClass = (action?: string): string => {
  if (action == 'new') return 'bg-light-success-container dark:bg-dark-success-container text-light-on-success-container dark:text-dark-on-success-container'
  if (action == 'set') return 'bg-light-warning-container dark:bg-dark-warning-container text-light-on-warning-container dark:text-dark-on-warning-container'
  if (action?.startsWith('del') || action == 'disable') return 'bg-light-error-container dark:bg-dark-error-container text-light-on-error-container dark:text-dark-on-error-container'
  return 'bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container'
}

const editModal = ref<{ visible: boolean, user: Partial<AdminRow> }>({
  visible: false,
  user: {},
})

const showEditModal = (user: AdminRow) => {
  editModal.value.user = user
  editModal.value.visible = true
}
const closeEditModal = () => {
  editModal.value.visible = false
  editModal.value.user = {}
}
const saveEditModal = async (data:CredentialChange) => {
  loading.value=true
  const response = await HttpUtils.post('api/changePass',data)
  if(response.success){
    setTimeout(() => {
      loading.value=false
      editModal.value.visible = false
    }, 500)
  } else {
    loading.value=false
  }
}

const changesModal = ref({
  visible: false,
  actor: '',
})
const showChangesModal = (actor: string) => {
  changesModal.value.actor = actor
  changesModal.value.visible = true
}
const closeChangesModal = () => {
  changesModal.value.visible = false
  changesModal.value.actor = ''
  loadChanges()
}

const tokenModal = ref({
  visible: false,
})
const showTokenModal = () => {
  tokenModal.value.visible = true
}
const closeTokenModal = () => {
  tokenModal.value.visible = false
  loadTokens()
}
</script>
