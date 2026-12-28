import { Inbound } from './inbounds'
import { Client } from './clients'

// A node is another server running this same panel, reached over its token
// API: the fields here are everything needed to make that connection.
export interface Node {
  id: number
  enable: boolean
  name: string
  remark: string
  region: string
  scheme: string
  address: string
  port: number
  basePath: string
  token: string
  tlsVerification: string
  tlsPin: string
  tlsCert: string
  tlsKey: string
  allowPrivate: boolean
  desc: string
}

// What api/nodeRestore answers with after restoring a backup on a node.
export interface NodeRestoreResult {
  node?: Node
  clearedTls: string[]
  panelMoved: boolean
  reachable: boolean
  warning?: string
}

// What api/nodeStatus and api/nodeTest answer with for one node.
export interface NodeStatus {
  ok: boolean
  error?: string
  latency: number
  cpu: number
  memCurrent: number
  memTotal: number
  netSent: number
  netRecv: number
  singboxRunning: boolean
  singboxUptime: number
  singboxVersion: string
  panelVersion: string
  hostName: string
}

// An inbound a node listed: the inbound as that node's api lists it, with the
// node it was read from on it.
export type NodeInbound = Inbound & {
  node_id: number
  node_name: string
  // The client names the API adds to each entry of an inbound list.
  users?: string[]
}

// A node whose inbounds could not be read, as api/nodeInbounds reports it.
export interface NodeInboundError {
  nodeId: number
  name: string
  error: string
}

// A client a node listed: the client as that node's api lists it, with the
// node it was read from on it.
export type NodeClient = Client & {
  node_id: number
  node_name: string
}

// A node whose clients could not be read, as api/nodeClients reports it.
export interface NodeClientError {
  nodeId: number
  name: string
  error: string
}

export const TlsVerifications = ['verify', 'pin', 'skip', 'mtls']

export function createNode(json?: Partial<Node>): Node {
  return {
    id: 0,
    enable: true,
    name: '',
    remark: '',
    region: '',
    scheme: 'https',
    address: '',
    port: 2095,
    basePath: '/app/',
    token: '',
    tlsVerification: 'verify',
    tlsPin: '',
    tlsCert: '',
    tlsKey: '',
    allowPrivate: false,
    desc: '',
    ...(json || {}),
  }
}
