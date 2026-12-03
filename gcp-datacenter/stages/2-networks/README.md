# Etapa `2-networks` (hub)

Raíz del hub de red (ADR 0029 §2 y §6, ADR 0014). Los spokes de cada entorno viven en
`envs/{dev,qa,prod}` y tienen su propio estado (ver [envs/dev/README.md](envs/dev/README.md)).
Todo vive en el proyecto único de la landing zone (`project_id`, ADR 0029 §1): el hub,
`onprem-sim` y los tres spokes son VPC del mismo proyecto.

## Qué crea

En el proyecto `project_id` (lo crea una persona; esta raíz no lo crea ni lo borra):

- VPC hub `<prefix>-common-net-hub` (módulo `network-hub`): subredes `hub` (región primaria) y
  `hub_dr` (región de DR) con Private Google Access y flow logs al 100 % (valor por defecto del
  módulo, CIS 3.10, ADR 0027; igual en `onprem-sim`), un Cloud Router por
  región con `hub_asn`, sin ruta por defecto a internet y con la ruta al VIP restringido
  `199.36.153.4/30`.
- Dos HA VPN, cada una con dos túneles IKEv2 y BGP (módulo `hybrid-connectivity`, SLA
  99.99 %): la primaria en el router del hub en `primary_region` (`vpn_bgp_ranges`, prioridad
  anunciada 100) y, con `enable_vpn_dr = true` (por defecto), la de DR en el router del hub en
  `dr_region` (`vpn_dr_bgp_ranges`, 169.254.0.8/30 y 169.254.0.12/30 en el plan, prioridad
  `vpn_dr_route_priority`, 200 por defecto y siempre mayor que 100). On-premises recibe los
  mismos anuncios por las dos y prefiere la primaria (MED menor); si se pierde la región
  primaria, la de DR sigue dando camino a on-premises. Anuncios personalizados:
  `hub_supernet`, cada `/16` de `spoke_supernets` y `35.199.192.0/19` (origen del reenvío de
  Cloud DNS).
- Punta on-premises según `simulate_onprem` (ADR 0006):
  - `true`: VPC `<prefix>-common-net-onprem-sim` (`onprem_sim_cidr`, 192.168.0.0/24) con un
    Cloud Router (`onprem_asn`, que debe ser privado) y un gateway HA VPN en la región primaria
    y, con `enable_vpn_dr`, otro router y otro gateway en la región de DR (sin subred, solo
    para la VPN de DR); cada punta de `hybrid-connectivity` apunta al gateway de la otra. El
    secreto compartido lo genera `random_password` y **solo existe en el estado de
    Terraform**, cifrado con la llave CMEK del bucket de estado (ADR 0006 y 0008); no sale en
    ninguna salida.
  - `false`: gateway externo con `onprem_vpn_gateway_ips` (1 o 2 IP), uno por VPN (el de DR se
    llama `<prefix>-common-net-vpn-onprem-dr-peer` y usa las mismas IP). `onprem_asn` puede
    ser público de 2 o 4 bytes. El secreto se lee de Secret Manager (`onprem_vpn_secret_id`)
    con un origen de datos, en la versión numérica `onprem_vpn_secret_version` (`latest` no
    se admite); el valor también queda en el estado cifrado, nunca en variables.
  - Las validaciones exigen las entradas de cada modo y rechazan las del otro.
- Cloud Interconnect (VLAN attachments) solo con `enable_interconnect = true`.
- Políticas de firewall de red (módulo `firewall`), una por VPC común, cada una con la
  denegación por defecto de la entrada (prioridad 65000, con registro):
  - `<prefix>-common-net-fw-hub` en la VPC hub, **sin reglas `allow`** (el hub no tiene
    cargas).
  - Con `simulate_onprem = true`, `<prefix>-common-net-fw-onprem-sim` en esa VPC: permite
    DNS (TCP/UDP 53) desde 35.199.192.0/19 y SSH por IAP (TCP 22 desde 35.235.240.0/20), para
    probar el reenvío DNS con la VM DNS de `onprem-sim`. Con `onprem_dns_vm = true` agrega
    `allow-spokes-dns-icmp`: DNS (TCP/UDP 53) e ICMP desde los /16 de `spoke_supernets` (los
    mismos que el hub anuncia por BGP), para que una VM de un spoke llegue a la VM DNS por IP
    privada (`ping`, `dig @<ip>`, Connectivity Tests). Sin la VM DNS la regla no existe.
- DNS (módulo `dns`): zona de reenvío de `onprem_dns_domain` hacia `onprem_dns_servers` por la
  VPN (`forwarding_path = private`) y política de servidor con reenvío entrante y registro de
  consultas sobre la VPC hub. Con `onprem_dns_vm = true`, en lugar de esa zona de reenvío, una
  zona de peering `<prefix>-common-net-dns-onprem` en la VPC hub hacia la VPC `onprem-sim`
  (`module.dns_onprem_peering`) y la zona de reenvío `<prefix>-common-net-dns-onprem-sim`,
  autorizada solo para `onprem-sim`, hacia la VM DNS: Cloud DNS no admite como destino de
  reenvío una VM de otra VPC unida por la VPN (destino de tipo 1; ver `dns.tf` y el punto 160
  de `docs/pendientes-apply.md`). Con `simulate_onprem = true`, otra política
  `<prefix>-common-net-dns-onprem-sim-policy` solo con registro de consultas sobre la VPC
  `onprem-sim` (CIS 2.13: el detector revisa cada red).
- VM DNS de prueba (`onprem_dns.tf`), solo con `onprem_dns_vm = true` (exige
  `simulate_onprem = true`): `<prefix>-common-net-dns-<región>`, `e2-micro` con Debian 12 en
  `onprem_dns_vm_zone` (por defecto `<primary_region>-b`), en la primera IP de
  `onprem_dns_servers` y sin IP pública, Shielded VM, OS Login, sin llaves SSH del proyecto ni
  puerto serie. Corre con la cuenta `<prefix>-common-net-dns`, que crea `1-base` con solo
  `roles/logging.logWriter`. El arranque instala `files/onprem-dns.py`, un servidor DNS con
  autoridad sobre `onprem_dns_domain` hecho solo con Python 3 de la imagen (la VPC no sale a
  internet, así que no se puede instalar dnsmasq); responde `dns.<onprem_dns_domain>` con la IP
  de la VM por UDP y TCP. La salida `onprem_dns_vm` da el nombre, la zona, la IP y el registro.

No crea (regla de recursos únicos, ADR 0029 §4): las APIs del proyecto (`compute`, `dns` y, con
on-premises real, `secretmanager`), que habilita `0-bootstrap` una sola vez, ni las métricas y
alertas de auditoría del proyecto, que viven en `1-base`.

Validaciones del plan de direccionamiento (contrato §5): `hub_supernet`, `hub_cidrs` y cada
`spoke_supernets` no se traslapan con `onprem_cidrs` ni entre sí; `hub_cidrs` cabe en
`hub_supernet`; `onprem_sim_cidr` y `onprem_dns_servers` caben en `onprem_cidrs`. Con
`onprem_dns_vm = true`, la primera IP de `onprem_dns_servers` está en `onprem_sim_cidr` y no es
una de las cuatro reservadas de la subred.

### Notas de diseño

- **Sin política jerárquica (ADR 0029 §6).** Antes, la organización negaba por defecto y
  delegaba con `goto_next` las verificaciones de salud, el IAP, el tráfico interno y el de
  on-premises a la política de red de cada VPC. En un proyecto sin organización ni carpetas no
  hay dónde asociarla, así que cada VPC tiene su propia política de red con la misma intención:
  la denegación por defecto pasa a cada política, y lo que se delegaba lo decide la política de
  la VPC de destino, igual que antes. En los spokes solo pasan las verificaciones de salud
  hacia la etiqueta segura `lb_backend` (puertos `lb_backend_ports`) y el SSH por IAP hacia
  `iap_ssh`; en `onprem-sim`, el DNS del reenvío, el SSH por IAP y, con la VM DNS, DNS e ICMP
  desde los spokes. La VPC hub no tenía política de red y lo delegado terminaba en la
  denegación implícita de la VPC; su política nueva tampoco permite nada. `VERIFICAR-EN-APPLY` (en `firewall.tf`): que la VPN y el reenvío DNS entrante
  sigan funcionando con esa denegación.
- **Servidor DNS de on-premises simulado.** Con `onprem_dns_vm = false` (por defecto) la VPC
  `onprem-sim` no tiene servidor DNS en `onprem_dns_servers`: la zona de reenvío queda creada
  pero las consultas a `onprem_dns_domain` no reciben respuesta. Con `onprem_dns_vm = true` la
  VM DNS de prueba responde, sin pasos a mano; la consulta de un spoke sigue zona de peering del
  spoke → zona de peering del hub → zona de reenvío de `onprem-sim` → VM, sin cruzar la VPN.
  Al cambiar `onprem_dns_vm`, el plan borra una zona `<prefix>-common-net-dns-onprem` y crea la
  otra con el mismo nombre; el `depends_on` de `module.dns_onprem_peering` hace que el borrado
  vaya primero. Orden: `0-bootstrap` con `onprem_dns_vm = true`
  (le da a esta cuenta `compute.instanceAdmin.v1`), después `1-base` (crea la cuenta de la VM y
  le da a `<prefix>-tf-net` `serviceAccountUser` sobre ella) y al final el hub. Si falta alguno,
  el apply del hub falla al crear la VM (falla cerrado). `VERIFICAR-EN-APPLY` (en
  `onprem_dns.tf`): que Debian 12 traiga `python3`, que el servicio arranque y que `dig
  dns.<onprem_dns_domain>` desde un spoke devuelva la IP de la VM. El servidor se probó solo
  localmente (respuestas A, NXDOMAIN, NODATA, REFUSED y NOTIMP por UDP y TCP).
- **Rotación del secreto de la VPN real.** En el proveedor, `shared_secret` fuerza el
  reemplazo del túnel, y los túneles tienen nombre fijo (se destruyen antes de crearse). Por
  eso la versión es numérica y una rotación entra por PR, y se hace de a un túnel:
  `onprem_vpn_secret_version_overrides = { "primary-if0" = "<nueva>" }`, aplicar, cambiar la
  llave en el equipo on-premises para ese túnel, comprobar que su sesión BGP vuelve, y repetir
  con `primary-if1`, `dr-if0` y `dr-if1`; al final se sube `onprem_vpn_secret_version` y se
  vacía el mapa. Mientras se reemplaza un túnel, los otros mantienen la conectividad.
- **Enrutamiento con dos VPN.** La VPC hub usa enrutamiento global: una VM aprende las rutas
  de on-premises por los dos routers, con el costo entre regiones sumado a las del router de
  la otra región, así que cada región sale por su VPN mientras las dos estén arriba.
  On-premises entra por la primaria (MED menor). El regreso de un flujo hacia la región de DR
  puede ser asimétrico (entra por la VPN primaria y vuelve por la de DR); un firewall con
  estado en on-premises debe admitirlo (`VERIFICAR-EN-APPLY`).
- **Lectura de estado: ninguna.** El proyecto entra por `project_id` y ninguna salida de
  `1-base` le hace falta al hub (ADR 0029 §2 permite leer `1-base`). Por eso la raíz no tiene
  `remote_state.tf` ni `state_bucket`.

## Cómo se ejecuta

```sh
cd stages/2-networks
cp terraform.tfvars.example terraform.tfvars   # ajustar valores
terraform init -backend-config="bucket=<state_bucket>"
terraform plan -out=tfplan
terraform apply tfplan
```

Orden (ADR 0029 §2): después de `1-base` y antes de cualquier spoke. En el pipeline la aplica la
cuenta `<prefix>-tf-net` en el entorno `common` de GitHub. Las salidas
`vpn_gateway_ip_addresses`, `vpn_dr_gateway_ip_addresses` y `dns_inbound_forwarder_ips` sirven
para configurar el equipo y el DNS de on-premises (cuatro túneles: dos por VPN).

## Permisos de la cuenta de servicio `<prefix>-tf-net`

Todos en el proyecto y otorgados por `0-bootstrap` (ADR 0029 §3: ninguna raíz de red da
permisos de proyecto). Lo que esta raíz necesita:

| Alcance | Rol | Para qué |
|---|---|---|
| Proyecto | `roles/compute.networkAdmin` | VPC, subredes, routers, rutas, HA VPN, Interconnect |
| Proyecto | `roles/compute.securityAdmin` | Políticas de firewall de red del hub y de `onprem-sim`, sus reglas y asociaciones |
| Proyecto | `roles/dns.admin` | Zonas y políticas de servidor DNS |
| Proyecto | `roles/compute.instanceAdmin.v1` | Solo con `onprem_dns_vm = true` en `0-bootstrap`: la VM DNS de `onprem-sim`. Sin condición: con él, el hub también podría cambiar las VM de los entornos (riesgo aceptado mientras la opción esté activa) |
| Cuenta `<prefix>-common-net-dns` | `roles/iam.serviceAccountUser` | Solo con `onprem_dns_vm = true`: adjuntar la cuenta a la VM DNS (lo da `1-base`) |
| Bucket de estado | escritura de `2-networks/hub` | Estado |
| Secreto `onprem_vpn_secret_id` | `roles/secretmanager.secretAccessor` | Solo con `simulate_onprem = false`: el secreto lo crea el equipo de red fuera de Terraform y le da este permiso a `<prefix>-tf-net` (paso manual) |

Que `roles/compute.securityAdmin` alcance para crear, asociar y cambiar las reglas de una
política de firewall de red global es HYPOTHESIS (`VERIFICAR-EN-APPLY`).

<!-- BEGIN_TF_DOCS -->
## Requirements

| Name | Version |
| ---- | ------- |
| <a name="requirement_terraform"></a> [terraform](#requirement\_terraform) | >= 1.9 |
| <a name="requirement_google"></a> [google](#requirement\_google) | ~> 6.0 |
| <a name="requirement_google-beta"></a> [google-beta](#requirement\_google-beta) | ~> 6.0 |
| <a name="requirement_random"></a> [random](#requirement\_random) | ~> 3.6 |

## Providers

| Name | Version |
| ---- | ------- |
| <a name="provider_google"></a> [google](#provider\_google) | ~> 6.0 |
| <a name="provider_random"></a> [random](#provider\_random) | ~> 3.6 |

## Modules

| Name | Source | Version |
| ---- | ------ | ------- |
| <a name="module_dns"></a> [dns](#module\_dns) | ../../modules/dns | n/a |
| <a name="module_dns_onprem_peering"></a> [dns\_onprem\_peering](#module\_dns\_onprem\_peering) | ../../modules/dns | n/a |
| <a name="module_firewall_hub"></a> [firewall\_hub](#module\_firewall\_hub) | ../../modules/firewall | n/a |
| <a name="module_firewall_onprem_sim"></a> [firewall\_onprem\_sim](#module\_firewall\_onprem\_sim) | ../../modules/firewall | n/a |
| <a name="module_hub"></a> [hub](#module\_hub) | ../../modules/network-hub | n/a |
| <a name="module_onprem_sim"></a> [onprem\_sim](#module\_onprem\_sim) | ../../modules/network-hub | n/a |
| <a name="module_vpn_hub"></a> [vpn\_hub](#module\_vpn\_hub) | ../../modules/hybrid-connectivity | n/a |
| <a name="module_vpn_hub_dr"></a> [vpn\_hub\_dr](#module\_vpn\_hub\_dr) | ../../modules/hybrid-connectivity | n/a |
| <a name="module_vpn_onprem_sim"></a> [vpn\_onprem\_sim](#module\_vpn\_onprem\_sim) | ../../modules/hybrid-connectivity | n/a |
| <a name="module_vpn_onprem_sim_dr"></a> [vpn\_onprem\_sim\_dr](#module\_vpn\_onprem\_sim\_dr) | ../../modules/hybrid-connectivity | n/a |

## Resources

| Name | Type |
| ---- | ---- |
| [google_compute_instance.onprem_dns](https://registry.terraform.io/providers/hashicorp/google/latest/docs/resources/compute_instance) | resource |
| [google_dns_policy.onprem_sim](https://registry.terraform.io/providers/hashicorp/google/latest/docs/resources/dns_policy) | resource |
| [random_password.vpn_shared_secret](https://registry.terraform.io/providers/hashicorp/random/latest/docs/resources/password) | resource |
| [google_secret_manager_secret_version.vpn_shared_secret](https://registry.terraform.io/providers/hashicorp/google/latest/docs/data-sources/secret_manager_secret_version) | data source |

## Inputs

| Name | Description | Type | Default | Required |
| ---- | ----------- | ---- | ------- | :------: |
| <a name="input_dr_region"></a> [dr\_region](#input\_dr\_region) | Región de recuperación (subred hub\_dr y su Cloud Router). | `string` | n/a | yes |
| <a name="input_hub_asn"></a> [hub\_asn](#input\_hub\_asn) | ASN privado de los Cloud Router del hub (plan: 64514). | `number` | n/a | yes |
| <a name="input_hub_cidrs"></a> [hub\_cidrs](#input\_hub\_cidrs) | Subredes del hub: llave hub (región primaria) y hub\_dr (región de DR) → CIDR (plan: 10.0.0.0/24 y 10.0.1.0/24). | `map(string)` | n/a | yes |
| <a name="input_hub_supernet"></a> [hub\_supernet](#input\_hub\_supernet) | Bloque /16 del hub (plan de direccionamiento: 10.0.0.0/16). Se anuncia a on-premises por BGP y debe contener hub\_cidrs. | `string` | n/a | yes |
| <a name="input_labels"></a> [labels](#input\_labels) | Etiquetas comunes de la raíz (app, owner, cost\_center y las que se agreguen). env y managed\_by las fija la raíz. | `map(string)` | n/a | yes |
| <a name="input_onprem_asn"></a> [onprem\_asn](#input\_onprem\_asn) | ASN del router on-premises (plan: 65001). Con on-premises real puede ser público (de 2 o 4 bytes) o privado. En modo simulado es el ASN del Cloud Router de la VPC onprem-sim y debe ser privado. | `number` | n/a | yes |
| <a name="input_onprem_cidrs"></a> [onprem\_cidrs](#input\_onprem\_cidrs) | Rangos de on-premises, real o simulado (plan: 192.168.0.0/16). Ningún rango de GCP puede traslaparse con ellos. | `list(string)` | n/a | yes |
| <a name="input_onprem_dns_domain"></a> [onprem\_dns\_domain](#input\_onprem\_dns\_domain) | Dominio DNS de on-premises que el hub reenvía a onprem\_dns\_servers (por ejemplo corp.example.com.). Termina en punto. | `string` | n/a | yes |
| <a name="input_onprem_dns_servers"></a> [onprem\_dns\_servers](#input\_onprem\_dns\_servers) | IP de los servidores DNS de on-premises (destino del reenvío por la VPN). Deben estar dentro de onprem\_cidrs. | `list(string)` | n/a | yes |
| <a name="input_prefix"></a> [prefix](#input\_prefix) | Prefijo de la empresa en los nombres (por ejemplo, bnt). | `string` | n/a | yes |
| <a name="input_primary_region"></a> [primary\_region](#input\_primary\_region) | Región primaria (subred hub, HA VPN y su Cloud Router). | `string` | n/a | yes |
| <a name="input_project_id"></a> [project\_id](#input\_project\_id) | ID del proyecto único de la landing zone (ADR 0029 §1; salida project\_id de 0-bootstrap). Aquí viven el hub, onprem-sim y los spokes. Lo crea una persona: esta raíz no lo crea ni lo borra. | `string` | n/a | yes |
| <a name="input_spoke_supernets"></a> [spoke\_supernets](#input\_spoke\_supernets) | Mapa entorno (dev, qa, prod) → /16 de su spoke (plan: 10.10.0.0/16, 10.20.0.0/16, 10.30.0.0/16). El hub los anuncia a on-premises por BGP. | `map(string)` | n/a | yes |
| <a name="input_vpn_bgp_ranges"></a> [vpn\_bgp\_ranges](#input\_vpn\_bgp\_ranges) | Dos /30 de 169.254.0.0/16 para las sesiones BGP de los túneles de la interfaz 0 y 1 (plan: 169.254.0.0/30 y 169.254.0.4/30). El Cloud Router del hub toma la primera IP de cada /30. | `list(string)` | n/a | yes |
| <a name="input_enable_interconnect"></a> [enable\_interconnect](#input\_enable\_interconnect) | Crea los VLAN attachments de Cloud Interconnect de interconnect\_attachments en el router primario del hub. Apagado por defecto. | `bool` | `false` | no |
| <a name="input_enable_vpn_dr"></a> [enable\_vpn\_dr](#input\_enable\_vpn\_dr) | Crea la segunda HA VPN (dos túneles y BGP) en el Cloud Router del hub en dr\_region, y con simulate\_onprem = true su punta en onprem-sim. Sin ella, perder la región primaria deja a la región de DR sin camino a on-premises. | `bool` | `true` | no |
| <a name="input_interconnect_attachments"></a> [interconnect\_attachments](#input\_interconnect\_attachments) | VLAN attachments de Cloud Interconnect (solo con enable\_interconnect = true). Mismo formato que la variable del módulo hybrid-connectivity: type DEDICATED (interconnect, bandwidth, vlan\_tag, candidate\_subnets) o PARTNER (edge\_availability\_domain). | <pre>map(object({<br/>    type                     = optional(string, "DEDICATED")<br/>    interconnect             = optional(string)<br/>    edge_availability_domain = optional(string)<br/>    bandwidth                = optional(string)<br/>    vlan_tag                 = optional(number)<br/>    candidate_subnets        = optional(list(string), [])<br/>    mtu                      = optional(number, 1440)<br/>  }))</pre> | `{}` | no |
| <a name="input_onprem_dns_vm"></a> [onprem\_dns\_vm](#input\_onprem\_dns\_vm) | Crea en onprem-sim la VM DNS de prueba (onprem\_dns.tf): e2-micro sin IP pública, Shielded VM y OS Login, en la primera IP de onprem\_dns\_servers, que responde con autoridad dns.<onprem\_dns\_domain>. Solo con simulate\_onprem = true. Antes deben estar aplicados 0-bootstrap con onprem\_dns\_vm = true (rol de instancias del hub) y 1-base (cuenta <prefix>-common-net-dns). | `bool` | `false` | no |
| <a name="input_onprem_dns_vm_zone"></a> [onprem\_dns\_vm\_zone](#input\_onprem\_dns\_vm\_zone) | Zona de la VM DNS de onprem-sim. null (por defecto): <primary\_region>-b. Debe ser una zona de primary\_region, donde está la subred de onprem-sim. | `string` | `null` | no |
| <a name="input_onprem_sim_cidr"></a> [onprem\_sim\_cidr](#input\_onprem\_sim\_cidr) | Subred de la VPC simulada onprem-sim (plan: 192.168.0.0/24). Solo se usa con simulate\_onprem = true y debe caber en onprem\_cidrs. | `string` | `"192.168.0.0/24"` | no |
| <a name="input_onprem_vpn_gateway_ips"></a> [onprem\_vpn\_gateway\_ips](#input\_onprem\_vpn\_gateway\_ips) | IP públicas del gateway VPN on-premises (1 o 2). Obligatorias con simulate\_onprem = false; deben ir vacías con simulate\_onprem = true. | `list(string)` | `[]` | no |
| <a name="input_onprem_vpn_secret_id"></a> [onprem\_vpn\_secret\_id](#input\_onprem\_vpn\_secret\_id) | Secreto de Secret Manager con la llave compartida IKE de la VPN real, como projects/<proyecto>/secrets/<nombre>. Obligatorio con simulate\_onprem = false y null con simulate\_onprem = true. El valor nunca pasa por variables. | `string` | `null` | no |
| <a name="input_onprem_vpn_secret_version"></a> [onprem\_vpn\_secret\_version](#input\_onprem\_vpn\_secret\_version) | Versión numérica del secreto onprem\_vpn\_secret\_id que usan los túneles (obligatoria con simulate\_onprem = false). No se admite latest: cambiar el secreto reemplaza los túneles, y una versión nueva en Secret Manager no debe cambiar la VPN sin un PR. Para rotar un túnel a la vez, ver onprem\_vpn\_secret\_version\_overrides. | `string` | `null` | no |
| <a name="input_onprem_vpn_secret_version_overrides"></a> [onprem\_vpn\_secret\_version\_overrides](#input\_onprem\_vpn\_secret\_version\_overrides) | Versión del secreto propia de algunos túneles de la VPN real, para rotarlos de uno en uno: llave primary-if0, primary-if1, dr-if0 o dr-if1 → versión numérica. Los túneles sin entrada usan onprem\_vpn\_secret\_version. Solo con simulate\_onprem = false. | `map(string)` | `{}` | no |
| <a name="input_region_short_names"></a> [region\_short\_names](#input\_region\_short\_names) | Mapa región → código corto que se agrega a los nombres de recursos regionales (contrato §4.2). | `map(string)` | <pre>{<br/>  "northamerica-south1": "nas1",<br/>  "us-central1": "usc1",<br/>  "us-east4": "use4"<br/>}</pre> | no |
| <a name="input_simulate_onprem"></a> [simulate\_onprem](#input\_simulate\_onprem) | true: crea la VPC onprem-sim y una HA VPN entre VPC como punta on-premises (ADR 0006), con secreto generado. false: VPN hacia el gateway real de onprem\_vpn\_gateway\_ips con el secreto de onprem\_vpn\_secret\_id. | `bool` | `true` | no |
| <a name="input_vpn_dr_bgp_ranges"></a> [vpn\_dr\_bgp\_ranges](#input\_vpn\_dr\_bgp\_ranges) | Dos /30 de 169.254.0.0/16 para las sesiones BGP de la VPN de DR, interfaz 0 y 1 (plan: 169.254.0.8/30 y 169.254.0.12/30). Distintos entre sí y de vpn\_bgp\_ranges. | `list(string)` | <pre>[<br/>  "169.254.0.8/30",<br/>  "169.254.0.12/30"<br/>]</pre> | no |
| <a name="input_vpn_dr_route_priority"></a> [vpn\_dr\_route\_priority](#input\_vpn\_dr\_route\_priority) | advertised\_route\_priority (MED) de las sesiones BGP de la VPN de DR. Mayor que el de la primaria (100) para que on-premises prefiera la primaria mientras exista. | `number` | `200` | no |

## Outputs

| Name | Description |
| ---- | ----------- |
| <a name="output_bgp_advertised_ranges"></a> [bgp\_advertised\_ranges](#output\_bgp\_advertised\_ranges) | Rangos que el hub anuncia a on-premises por BGP, leídos de la sesión if0 de la VPN primaria (ordenados). Todas las sesiones de las dos VPN anuncian los mismos. |
| <a name="output_dns_inbound_forwarder_ips"></a> [dns\_inbound\_forwarder\_ips](#output\_dns\_inbound\_forwarder\_ips) | IP de reenvío entrante de Cloud DNS en el hub, a las que on-premises reenvía las zonas de GCP. Se conocen hasta el apply. |
| <a name="output_firewall_policy_id"></a> [firewall\_policy\_id](#output\_firewall\_policy\_id) | ID de la política de firewall de red de la VPC hub (projects/<proyecto>/global/firewallPolicies/<nombre>). Reemplaza a la política jerárquica de la organización (ADR 0029 §6). |
| <a name="output_firewall_policy_rules"></a> [firewall\_policy\_rules](#output\_firewall\_policy\_rules) | Reglas propias de la política de red de la VPC hub, leídas de los recursos (nombre → prioridad, acción, orígenes y protocolos/puertos). Vacío a propósito: el hub no tiene cargas y solo queda la denegación por defecto de la entrada que crea el módulo (prioridad 65000, con registro). |
| <a name="output_hub_network_name"></a> [hub\_network\_name](#output\_hub\_network\_name) | Nombre de la VPC hub. |
| <a name="output_hub_network_self_link"></a> [hub\_network\_self\_link](#output\_hub\_network\_self\_link) | self\_link de la VPC hub, para el peering y las zonas de peering DNS de los spokes. |
| <a name="output_hub_routers"></a> [hub\_routers](#output\_hub\_routers) | Mapa región → nombre del Cloud Router del hub. |
| <a name="output_onprem_dns_vm"></a> [onprem\_dns\_vm](#output\_onprem\_dns\_vm) | VM DNS de prueba de onprem-sim: { name, zone, ip, record } (record: el nombre que responde, dns.<onprem\_dns\_domain>), o null sin onprem\_dns\_vm. |
| <a name="output_onprem_sim_firewall_policy_id"></a> [onprem\_sim\_firewall\_policy\_id](#output\_onprem\_sim\_firewall\_policy\_id) | ID de la política de firewall de red de la VPC onprem-sim (DNS desde 35.199.192.0/19, IAP y, con onprem\_dns\_vm, DNS e ICMP desde los spokes), o null con simulate\_onprem = false. |
| <a name="output_onprem_sim_network_name"></a> [onprem\_sim\_network\_name](#output\_onprem\_sim\_network\_name) | Nombre de la VPC onprem-sim, o null con simulate\_onprem = false. |
| <a name="output_spoke_supernets"></a> [spoke\_supernets](#output\_spoke\_supernets) | Mapa entorno → /16 del spoke que el hub anuncia a on-premises. Cada spoke comprueba que su spoke\_supernet coincida. |
| <a name="output_vpn_dr_gateway_ip_addresses"></a> [vpn\_dr\_gateway\_ip\_addresses](#output\_vpn\_dr\_gateway\_ip\_addresses) | IP externas del gateway HA VPN de DR del hub, para configurar el equipo on-premises (vacía con enable\_vpn\_dr = false). Se conocen hasta el apply. |
| <a name="output_vpn_dr_tunnel_names"></a> [vpn\_dr\_tunnel\_names](#output\_vpn\_dr\_tunnel\_names) | Mapa interfaz → nombre del túnel HA VPN de DR del hub hacia on-premises (vacío con enable\_vpn\_dr = false). |
| <a name="output_vpn_gateway_ip_addresses"></a> [vpn\_gateway\_ip\_addresses](#output\_vpn\_gateway\_ip\_addresses) | IP externas del gateway HA VPN del hub, para configurar el equipo on-premises. Se conocen hasta el apply. |
| <a name="output_vpn_tunnel_names"></a> [vpn\_tunnel\_names](#output\_vpn\_tunnel\_names) | Mapa interfaz → nombre del túnel HA VPN del hub hacia on-premises. |
<!-- END_TF_DOCS -->
