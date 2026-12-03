# Políticas de firewall de red de las VPC comunes (ADR 0029 §6). Sin organización ni carpetas
# no hay política jerárquica: cada VPC (hub, onprem-sim y cada spoke) tiene su propia política
# de red global con la denegación por defecto de la entrada (módulo firewall, prioridad 65000,
# con registro). Orden de evaluación en cada VPC: reglas de VPC (no hay ninguna) → política de
# red → reglas implícitas.
#
# Misma intención que la política jerárquica anterior:
# - Lo que la organización negaba por defecto lo niega ahora la política de cada VPC.
# - Lo que delegaba con goto_next (verificaciones de salud, IAP, tráfico interno y de
#   on-premises) lo decidía la política de red de cada VPC: los spokes lo permiten solo hacia
#   sus etiquetas seguras (envs/<env>/firewall.tf) y onprem-sim el DNS del reenvío, el SSH por
#   IAP y, con la VM DNS, DNS e ICMP desde los spokes (abajo). La VPC hub no tenía política de
#   red y lo delegado terminaba en la denegación implícita de la VPC: su política no permite nada.

locals {
  iap_range = "35.235.240.0/20"
}

# Política de red de la VPC hub: solo la denegación por defecto. El hub no tiene cargas.
# HYPOTHESIS: la VPN (IKE y BGP con el Cloud Router) y el tráfico de paso por el peering no se
# evalúan contra las reglas del hub, sino contra las de la VM de destino (las del spoke).
# VERIFICAR-EN-APPLY: que los túneles y las sesiones BGP suban con esta política, y que las
# consultas de on-premises a las IP de reenvío entrante de Cloud DNS (salida
# dns_inbound_forwarder_ips) no las corte esta denegación (la guía de políticas de servidor DNS
# no habla de firewall para el reenvío entrante). Si las corta, agregar una regla allow desde
# onprem_cidrs, TCP y UDP 53; antes las cortaba igual la denegación implícita de la VPC.
module "firewall_hub" {
  source = "../../modules/firewall"

  prefix      = var.prefix
  environment = local.environment
  name_suffix = "hub"
  # Se arma con valores que se conocen en el plan; la referencia a module.hub ordena la
  # creación después de la VPC.
  parent = "projects/${var.project_id}/global/networks/${module.hub.network_name}"
}

# Política de red de la VPC onprem-sim (solo con simulate_onprem = true): las consultas de Cloud
# DNS (TCP y UDP 53 desde 35.199.192.0/19), el SSH por IAP para administrar la VM DNS y, con la
# VM DNS, DNS e ICMP desde los spokes (local.onprem_sim_spoke_rules, abajo). Lo demás lo deniega
# la regla por defecto del módulo.
# VERIFICAR-EN-APPLY: que la VM DNS de onprem_dns.tf responda a una consulta de un
# spoke (zona de peering del spoke → zona de peering del hub → zona de reenvío de onprem-sim,
# dns.tf) y que la respuesta vuelva a 35.199.192.0/19 por el camino especial de Cloud DNS de la
# misma VPC; y, con onprem_dns_vm, que una VM de un spoke llegue a la VM DNS por IP privada
# (ping, TCP y UDP 53) y que las Connectivity Tests de esa VM a la VM DNS den REACHABLE.
module "firewall_onprem_sim" {
  source = "../../modules/firewall"
  count  = var.simulate_onprem ? 1 : 0

  prefix      = var.prefix
  environment = local.environment
  name_suffix = "onprem-sim"
  parent      = "projects/${var.project_id}/global/networks/${module.onprem_sim[0].network_name}"

  rules = merge({
    allow-dns-forwarding = {
      description    = "Consultas del reenvío de Cloud DNS hacia el servidor DNS de prueba."
      priority       = 1000
      action         = "allow"
      src_ip_ranges  = [local.cloud_dns_forwarding_range]
      layer4_configs = [{ ip_protocol = "tcp", ports = ["53"] }, { ip_protocol = "udp", ports = ["53"] }]
    }
    allow-iap-ssh = {
      description    = "SSH por Identity-Aware Proxy para administrar la VM DNS de prueba."
      priority       = 1010
      action         = "allow"
      src_ip_ranges  = [local.iap_range]
      layer4_configs = [{ ip_protocol = "tcp", ports = ["22"] }]
    }
  }, local.onprem_sim_spoke_rules)
}

# Con la VM DNS (onprem_dns_vm = true), las VM de los spokes llegan a on-premises por IP privada
# (spoke → peering → hub → VPN → onprem-sim): DNS (TCP y UDP 53) e ICMP (ping) hacia la VM DNS,
# la única VM de onprem-sim. Origen: los /16 de spoke_supernets, los mismos que el hub anuncia por
# BGP (local.spoke_supernet_ranges en main.tf), así que la respuesta tiene ruta de vuelta. Sin la
# VM no hay a quién llegar y la regla no existe. La vuelta al spoke no necesita regla: el
# firewall es con estado.
locals {
  onprem_sim_spoke_rules = {
    for k, r in {
      allow-spokes-dns-icmp = {
        description   = "VM de los spokes hacia la VM DNS de prueba por la VPN: DNS (TCP y UDP 53) y ping."
        priority      = 1020
        action        = "allow"
        src_ip_ranges = local.spoke_supernet_ranges
        layer4_configs = [
          { ip_protocol = "tcp", ports = ["53"] },
          { ip_protocol = "udp", ports = ["53"] },
          { ip_protocol = "icmp", ports = [] },
        ]
      }
    } : k => r if var.onprem_dns_vm
  }
}
