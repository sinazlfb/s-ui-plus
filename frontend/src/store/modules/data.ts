import HttpUtils from '@/plugins/httputil'
import { defineStore } from 'pinia'
import { push } from 'notivue'
import { i18n } from '@/locales'
import { Inbound } from '@/types/inbounds'
import { Client } from '@/types/clients'
import { Outbound } from '@/types/outbounds'
import { Node, NodeInbound, NodeInboundError, NodeClient, NodeClientError } from '@/types/nodes'
import { Srv } from '@/types/services'
import { Endpoint } from '@/types/endpoints'
import { Config } from '@/types/config'
import { tls } from '@/types/tls'
import { DnsServer, dnsRule, logicalDnsRule } from '@/types/dns'
import { RuleRow, rule, logicalRule } from '@/types/rules'

// A route rule the way the panel stores it. The rule itself may be simple or
// logical, and an imported one carries only the keys it sets.
export type RouteRuleRow = RuleRow<Partial<rule & logicalRule>>
export type DnsRuleRow = RuleRow<Partial<dnsRule & logicalDnsRule>>
// A DNS server with the id of its row and the stamp of its content (see
// RuleRow).
export type DnsServerRow = DnsServer & { id: number, stamp: string }

// Online tags, by kind. The backend marks each list `omitempty`, so a poll
// with nobody online answers with {} rather than three empty lists. Every
// reader guards accordingly.
export interface Onlines {
  inbound?: string[]
  outbound?: string[]
  user?: string[]
}

// Everything the panel keeps in sync with api/load. Only `onlines`,
// `maintenance` and sometimes `lastLog` ride on every poll; the rest is sent
// only when something actually changed since the last one, which is why every
// field here is optional and setNewData tests for presence before assigning.
export interface LoadedData {
  // Marks the last change the data has in it: what to ask for the changes
  // since. The answer to a save leaves it out when something else has changed
  // that this page has not loaded.
  time?: number
  onlines?: Onlines
  maintenance?: boolean
  lastLog?: string
  subURI?: string
  os?: string
  version?: string
  enableTraffic?: boolean
  config?: Config
  // Identifies the stored config `config` was read from; sent back on a config
  // save so the server can refuse one made from a stale page.
  configStamp?: string
  clients?: Client[]
  inbounds?: Inbound[]
  outbounds?: Outbound[]
  nodes?: Node[]
  services?: Srv[]
  endpoints?: Endpoint[]
  tls?: tls[]
  rules?: RouteRuleRow[]
  dnsservers?: DnsServerRow[]
  dnsrules?: DnsRuleRow[]
}

// What api/checkUpdate answers with. The server caches the lookup and answers
// with an empty `latest` when GitHub could not be reached. `method` is how this
// installation can take the update: in place under systemd, by pulling the
// image under docker, or by hand from the shell.
export interface UpdateInfo {
  current: string
  latest: string
  url: string
  hasUpdate: boolean
  method: 'systemd' | 'docker' | 'manual'
}

// The duplicate-tag check works on any of the five lists without caring which
// one it was handed.
type Tagged = Inbound | Outbound | Srv | Endpoint | DnsServerRow

const Data = defineStore('Data', {
  state: () => ({ 
    lastLoad: 0,
    reloadItems: localStorage.getItem("reloadItems")?.split(',')?? <string[]>[],
    subURI: "",
    os: "",
    version: "",
    enableTraffic: false,
    // The core is stopped on purpose. Polled with the rest so every page can
    // say so, not just the one that turned it on.
    maintenance: false,
    // A newer release, looked up once per page load.
    update: <UpdateInfo | null>null,
    updateVisible: false,
    onlines: <Onlines>{inbound: [], outbound: [], user: []},
    config: <Config>{},
    configStamp: "",
    // The config as the server sent it with configStamp. Pages edit `config` in
    // place, so it is no longer that once somebody has typed something.
    storedConfig: "{}",
    inbounds: <Inbound[]>[],
    outbounds: <Outbound[]>[],
    nodes: <Node[]>[],
    nodeInbounds: <NodeInbound[]>[],
    nodeInboundErrors: <NodeInboundError[]>[],
    nodeClients: <NodeClient[]>[],
    nodeClientErrors: <NodeClientError[]>[],
    services: <Srv[]>[],
    endpoints: <Endpoint[]>[],
    clients: <Client[]>[],
    tlsConfigs: <tls[]>[],
    rules: <RouteRuleRow[]>[],
    dnsServers: <DnsServerRow[]>[],
    dnsRules: <DnsRuleRow[]>[],
  }),
  actions: {
    async loadData() {
      const msg = await HttpUtils.get<LoadedData>('api/load', this.lastLoad >0 ? {lu: this.lastLoad} : {} )
      if(msg.success) {
        if (msg.obj.onlines) this.onlines = msg.obj.onlines
        this.maintenance = msg.obj.maintenance ?? false
        if (msg.obj.lastLog) {
          push.error({
            title: i18n.global.t('error.core'),
            duration: 5000,
            message: msg.obj.lastLog
          })
        }
        
        if (msg.obj.config) {
          this.setNewData(msg.obj)
        }
      }
    },
    async checkUpdate() {
      const msg = await HttpUtils.get<UpdateInfo>('api/checkUpdate')
      if (msg.success && msg.obj?.hasUpdate) this.update = msg.obj
    },
    setNewData(data: LoadedData) {
      // Without it the page keeps the old one, and its next poll loads it all.
      if (data.time) this.lastLoad = data.time
      if (data.subURI) this.subURI = data.subURI
      if (data.os) this.os = data.os
      if (data.version) this.version = data.version
      // hasOwn, not truthiness: turning traffic accounting off sends false,
      // which the old test discarded, so the panel kept showing it as on until
      // the page was reloaded.
      if (Object.hasOwn(data, 'enableTraffic')) this.enableTraffic = data.enableTraffic ?? false
      if (data.config) {
        this.config = data.config
        this.storedConfig = JSON.stringify(data.config)
      }
      if (data.configStamp) this.configStamp = data.configStamp
      if (Object.hasOwn(data, 'clients')) this.clients = data.clients ?? []
      if (Object.hasOwn(data, 'inbounds')) this.inbounds = data.inbounds ?? []
      if (Object.hasOwn(data, 'outbounds')) this.outbounds = data.outbounds ?? []
      if (Object.hasOwn(data, 'nodes')) this.nodes = data.nodes ?? []
      if (Object.hasOwn(data, 'services')) this.services = data.services ?? []
      if (Object.hasOwn(data, 'endpoints')) this.endpoints = data.endpoints ?? []
      if (Object.hasOwn(data, 'tls')) this.tlsConfigs = data.tls ?? []
      if (Object.hasOwn(data, 'rules')) this.rules = data.rules ?? []
      if (Object.hasOwn(data, 'dnsservers')) this.dnsServers = data.dnsservers ?? []
      if (Object.hasOwn(data, 'dnsrules')) this.dnsRules = data.dnsrules ?? []
    },
    async loadInbounds(ids: number[], node?: number): Promise<Inbound[]> {
      const options: Record<string, string | number> = ids.length > 0 ? {id: ids.join(",")} : {}
      if (node) options.node = node
      const msg = await HttpUtils.get<{ inbounds: Inbound[] }>('api/inbounds', options)
      if(msg.success) {
        return msg.obj.inbounds
      }
      return <Inbound[]>[]
    },
    // The inbounds of every enabled node. A node that cannot be reached is
    // named in the errors instead of failing the list.
    async loadNodeInbounds(): Promise<void> {
      const msg = await HttpUtils.get<{ inbounds?: NodeInbound[], errors?: NodeInboundError[] }>('api/nodeInbounds')
      if (msg.success) {
        this.nodeInbounds = msg.obj?.inbounds ?? []
        this.nodeInboundErrors = msg.obj?.errors ?? []
      }
    },
    // The clients of every enabled node. A node that cannot be reached is
    // named in the errors instead of failing the list.
    async loadNodeClients(): Promise<void> {
      const msg = await HttpUtils.get<{ clients?: NodeClient[], errors?: NodeClientError[] }>('api/nodeClients')
      if (msg.success) {
        this.nodeClients = msg.obj?.clients ?? []
        this.nodeClientErrors = msg.obj?.errors ?? []
      }
    },
    // The subscription base a node hands out, so the links of a client that
    // lives on that node point at the node's own subscription server.
    async loadNodeSubURI(node: number): Promise<string> {
      const msg = await HttpUtils.get<{ subURI?: string }>('api/nodeSubURI', { node })
      if (msg.success) {
        return msg.obj?.subURI ?? ''
      }
      return ''
    },
    async loadClients(id: number, node?: number): Promise<Client> {
      const options: Record<string, string | number> = id > 0 ? {id: id} : {}
      if (node) options.node = node
      const msg = await HttpUtils.get<{ clients: Client[] }>('api/clients', options)
      if(msg.success) {
        return <Client>msg.obj.clients[0]??{}
      }
      return <Client>{}
    },
    // keepEdits is for a page that saves one part of the config and holds edits
    // of others: a refusal then leaves them alone, and only fetches what the
    // next attempt has to start from. The fifth argument is either the node
    // whose objects are being saved, or that flag.
    async save (object: string, action: string, data: unknown, initUsers?: number[], nodeOrKeep?: number | boolean, keepEditsArg = false): Promise<boolean> {
      const node = typeof nodeOrKeep === 'number' ? nodeOrKeep : undefined
      const keepEdits = typeof nodeOrKeep === 'boolean' ? nodeOrKeep : keepEditsArg
      const postData = {
        object: object,
        action: action,
        data: JSON.stringify(data, null, 2),
        initUsers: initUsers?.join(',') ?? undefined,
        // A config is saved whole, so a page that went stale -- open across a
        // restore, or in another tab -- would write the old one over the
        // stored one (#1374).
        configBase: object === 'config' ? this.configStamp : undefined,
        lu: this.lastLoad > 0 ? this.lastLoad : undefined,
        // A node save is the node's change: the panel forwards it there and
        // keeps none of it.
        node: node ? node : undefined,
      }
      const msg = await HttpUtils.post<LoadedData>('api/save', postData)
      if (!msg.success && object === 'config' && !keepEdits) {
        // Refused, most likely as stale: fetch everything on the next poll.
        this.lastLoad = 0
      }
      if (!msg.success && object === 'config' && keepEdits) await this.reloadStoredConfig()
      if (!msg.success && ['rules', 'dnsrules', 'dnsservers'].includes(object)) {
        // Somebody else may have changed the list. Only the list is fetched:
        // the config may hold edits the operator has not saved yet.
        await this.reloadList(object)
      }
      if (msg.success) {
        const objectName = ['tls', 'config'].includes(object) ? object : object.substring(0, object.length - 1)
        push.success({
          title: i18n.global.t('success'),
          duration: 5000,
          message: i18n.global.t('actions.' + action) + " " + i18n.global.t('objects.' + objectName)
        })
        if (node) {
          // A node save can change the node's inbounds or its clients: an
          // inbound's users are clients and a client lists its inbounds, so
          // both lists are read again.
          if (['inbounds', 'clients'].includes(object)) {
            await Promise.all([this.loadNodeInbounds(), this.loadNodeClients()])
          } else {
            await this.loadNodeInbounds()
          }
        } else {
          this.setNewData(msg.obj)
        }
      }
      return msg.success
    },
    async reloadStoredConfig (): Promise<void> {
      const msg = await HttpUtils.get<LoadedData>('api/config')
      if (!msg.success || !msg.obj?.config) return
      this.storedConfig = JSON.stringify(msg.obj.config)
      if (msg.obj.configStamp) this.configStamp = msg.obj.configStamp
    },
    async reloadList (object: string): Promise<void> {
      const msg = await HttpUtils.get<LoadedData>('api/' + object)
      if (!msg.success || !msg.obj) return
      if (msg.obj.rules) this.rules = msg.obj.rules
      if (msg.obj.dnsrules) this.dnsRules = msg.obj.dnsrules
      if (msg.obj.dnsservers) this.dnsServers = msg.obj.dnsservers
    },
    // Check duplicate client name
    checkClientName (id: number, newName: string, node?: number): boolean {
      const list = node
        ? (this.nodeClients ?? []).filter(c => c.node_id == node)
        : this.clients
      const oldName = id > 0 ? list.findLast(i => i.id == id)?.name : null
      if (newName != oldName && list.findIndex(c => c.name == newName) != -1) {
        push.error({
          message: i18n.global.t('error.dplData') + ": " + i18n.global.t('client.username')
        })
        return true
      }
      return false
    },
    // Check bulk client names
    checkBulkClientNames (names: string[]): boolean {
      const newNames = new Set(names)
      const oldNames = new Set(this.clients.map(c => c.name))
      const allNames = new Set([...oldNames, ...newNames])
      if (newNames.size != names.length || oldNames.size + newNames.size != allNames.size) {
        push.error({
          message: i18n.global.t('error.dplData') + ": " + i18n.global.t('client.username')
        })
        return true
      }
      return false
    },
    // check duplicate tag
    checkTag (object: string, id: number, tag: string, node?: number): boolean {
      let objects: Tagged[]
      switch (object) {
        case 'inbound':
          objects = node ? this.nodeInbounds.filter(i => i.node_id == node) : this.inbounds
          break
        case 'outbound':
          objects = this.outbounds
          break
        case 'service':
          objects = this.services
          break
        case 'endpoint':
          objects = this.endpoints
          break
        case 'dnsserver':
          objects = this.dnsServers
          break
        default:
          return false
      }
      const oldObject = id > 0 ? objects.findLast(i => i.id == id) : null
      if (tag != oldObject?.tag && objects.findIndex(i => i.tag == tag) != -1) {
        push.error({
          message: i18n.global.t('error.dplData') + ": " + i18n.global.t('objects.tag')
        })
        return true
      }
      return false
    },
  }
})

export default Data