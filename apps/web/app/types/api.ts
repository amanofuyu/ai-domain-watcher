export interface RootDomain {
  id: number
  domain_name: string
  registrar: string
}

export interface Subdomain {
  id: number
  prefix: string
  record_type: 'A' | 'CNAME' | 'MX'
  value: string
  domain_id: number
}

export interface PingSuccess {
  status: 'ok'
  latency: string
}

export interface PingTimeout {
  status: 'timeout'
}

export type PingResponse = PingSuccess | PingTimeout
