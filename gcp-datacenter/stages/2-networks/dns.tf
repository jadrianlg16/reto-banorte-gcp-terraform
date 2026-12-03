# DNS del hub (contrato §7.3, en el proyecto único del ADR 0029):
# - dominio on-premises (onprem_dns_domain), según dónde esté su servidor DNS:
#   - on-premises real o simulado sin VM DNS (onprem_dns_vm = false): zona de reenvío del hub
#     hacia onprem_dns_servers por la VPN (forwarding_path = private: las consultas salen de
#     35.199.192.0/19, que se anuncia por BGP). Es un destino de tipo 2 de Cloud DNS.
#   - con la VM DNS de onprem-sim (onprem_dns_vm = true, onprem_dns.tf): zona de peering del hub
#     hacia la VPC onprem-sim y, en onprem-sim, zona de reenvío hacia la VM (destino de tipo 1,
#     en la misma VPC). Un destino de tipo 1 no puede estar en otra VPC unida por la VPN; la
#     documentación pide justo este arreglo
#     (https://docs.cloud.google.com/dns/docs/zones/zones-overview, "Forwarding targets and
#     routing methods"): "If you have a forwarding target in a second VPC network, create a
#     forwarding zone and authorize that zone for the second network, and then create a peering
#     zone in the first VPC network." El 2026-12-03 la zona de reenvío del hub daba SERVFAIL
#     desde un spoke aunque la VM respondía a `dig @<IP>` (pendientes-apply.md, punto 160).
# - política de servidor con reenvío entrante, para que on-premises resuelva las zonas de
#   Cloud DNS visibles desde el hub (incluidas las privadas de cada entorno, que los spokes
#   adjuntan también a la VPC hub), y registro de consultas.
# Los spokes resuelven el dominio on-premises con una zona de peering hacia la VPC hub: con la VM
# DNS la cadena es spoke → hub → onprem-sim, tres VPC, el máximo del peering DNS transitivo (un
# salto intermedio, misma página, "DNS peering limitations and key points"). La política de red
# de onprem-sim permite 35.199.192.0/19 (TCP/UDP 53) y SSH por IAP (firewall.tf).
# VERIFICAR-EN-APPLY: resolución de dns.<onprem_dns_domain> desde un spoke con la VM DNS.
module "dns" {
  source = "../../modules/dns"

  project_id  = var.project_id
  prefix      = var.prefix
  environment = local.environment
  networks    = [module.hub.network_id]
  labels      = local.labels

  zones = merge(
    var.onprem_dns_vm ? {} : {
      onprem = {
        type        = "forwarding"
        domain      = var.onprem_dns_domain
        description = "Reenvío condicional del dominio on-premises por la VPN."
        target_name_servers = [
          for ip in var.onprem_dns_servers : { ipv4_address = ip, forwarding_path = "private" }
        ]
      }
    },
    # Zona de reenvío de onprem-sim (<prefix>-common-net-dns-onprem-sim): autorizada solo para
    # esa VPC, donde está la VM, así que la consulta sale de la red de la VM y la respuesta
    # vuelve por el camino especial de Cloud DNS, sin cruzar la VPN.
    var.onprem_dns_vm ? {
      onprem-sim = {
        type        = "forwarding"
        domain      = var.onprem_dns_domain
        description = "Reenvío del dominio on-premises simulado a la VM DNS de la misma VPC (destino de tipo 1)."
        networks    = [module.onprem_sim[0].network_id]
        target_name_servers = [
          for ip in var.onprem_dns_servers : { ipv4_address = ip, forwarding_path = "private" }
        ]
      }
    } : {},
  )

  server_policy = {
    enable_inbound_forwarding = true
    enable_logging            = true
  }
}

# Zona de peering del hub hacia onprem-sim (solo con onprem_dns_vm = true): reemplaza a la zona
# de reenvío del hub con el mismo nombre (<prefix>-common-net-dns-onprem). Va en otra instancia
# del módulo porque el proveedor (google 6.50.0) cambia forwarding_config y peering_config en el
# mismo recurso con un PUT, no con un reemplazo, y no hay fuente oficial de que la API acepte
# cambiar el tipo de una zona. El depends_on hace que Terraform borre la zona de reenvío del hub
# antes de crear esta (y, al apagar onprem_dns_vm, que borre esta antes de recrear aquella): dos
# zonas privadas autorizadas para la misma VPC no pueden tener el mismo origen
# (zones-overview, "Overlapping zones"), y el nombre de la zona es único en el proyecto.
module "dns_onprem_peering" {
  source = "../../modules/dns"
  count  = var.onprem_dns_vm ? 1 : 0

  project_id  = var.project_id
  prefix      = var.prefix
  environment = local.environment
  networks    = [module.hub.network_id]
  labels      = local.labels

  zones = {
    onprem = {
      type         = "peering"
      domain       = var.onprem_dns_domain
      description  = "Dominio on-premises simulado: se resuelve con la VPC onprem-sim (VM DNS)."
      peer_network = module.onprem_sim[0].network_id
    }
  }

  depends_on = [module.dns]
}

# Registro de consultas de Cloud DNS también en la VPC onprem-sim (CIS 2.13: el detector
# DNS_LOGGING_DISABLED busca, por red, una política DNS con registro). Solo registro: sin
# reenvío entrante, porque onprem-sim simula on-premises y no consulta a Cloud DNS por una IP de
# reenvío entrante. Una red admite una sola política, y onprem-sim no tiene otra; la zona de
# reenvío de onprem-sim (con onprem_dns_vm) no necesita política.
# VERIFICAR-EN-APPLY: que el detector deje de marcar onprem-sim (pendiente 61).
resource "google_dns_policy" "onprem_sim" {
  count = var.simulate_onprem ? 1 : 0

  project                   = var.project_id
  name                      = "${var.prefix}-${local.environment}-net-dns-onprem-sim-policy"
  description               = "Registro de consultas DNS de la VPC onprem-sim (CIS 2.13)."
  enable_inbound_forwarding = false
  enable_logging            = true

  networks {
    network_url = module.onprem_sim[0].network_id
  }
}
