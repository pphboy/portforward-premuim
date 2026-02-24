export interface PortMapping {
  id: string
  local_port: number
  remote_host: string
  remote_port: number
  enabled: boolean
}

export interface Config {
  mappings: PortMapping[]
}
