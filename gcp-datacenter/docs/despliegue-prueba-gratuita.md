# Despliegue en la prueba gratuita de Google Cloud

Equipo 2, TC3003B, socio formador Banorte. Qué cambió del diseño para desplegarlo en el proyecto
real del equipo: un proyecto de GCP **sin organización**, ligado a una cuenta de facturación en
**prueba gratuita**, en MXN. Escrito el 2026-12-02 sobre el código de `main` en `92e2705` (PR #7).
El diseño de un solo proyecto está en el [ADR 0029](adr/0029-un-solo-proyecto.md); el plan de
trabajo de estos días, en [`plan-cierre.md`](plan-cierre.md); el registro de lo comprobado, en
[`pendientes-apply.md`](pendientes-apply.md). Este documento no los reemplaza: junta en un lugar
las limitaciones, lo que se cambió por ellas y lo que cubre el resultado.

Convenciones:

- Lo comprobado lleva fecha y comando o fuente; lo que no, **HYPOTHESIS**.
- Lo que depende de las ejecuciones del 2 dic (apply de las etapas 1 a 3, Cloud Run y
  balanceadores, `drift.yml`, el PR bloqueado por una política y el destroy de dev) queda como
  "diseñado", con un comentario `PENDIENTE-RESULTADO` que dice qué falta registrar.
- La especificación de Banorte se cita por sección, sin copiar su texto (contrato §1, regla 7).
- Rutas relativas a `gcp-datacenter/`, salvo las que empiezan con `.github/`.

Contenido:

1. [Limitaciones y su efecto en el diseño](#1-limitaciones-y-su-efecto-en-el-diseño)
2. [Qué se cambió en cada etapa y por qué](#2-qué-se-cambió-en-cada-etapa-y-por-qué)
3. [Cómo cambió el plan](#3-cómo-cambió-el-plan)
4. [Cobertura de la especificación](#4-cobertura-de-la-especificación)
5. [Huecos que no tienen lugar hoy](#5-huecos-que-no-tienen-lugar-hoy)
6. [Hechos comprobados](#6-hechos-comprobados)

---

## 1. Limitaciones y su efecto en el diseño

### 1.1 Cuenta de facturación en prueba gratuita

| Limitación | Fuente | Efecto en el diseño |
|---|---|---|
| Programa de 90 días con crédito. Mientras la cuenta esté en prueba no se pueden pedir aumentos de cuota, agregar GPU a las VM ni crear VM de Windows Server. Si se acaba el crédito o pasan los 90 días sin pasar a cuenta de pago, los recursos se detienen | [Funciones de la prueba gratuita](https://docs.cloud.google.com/free/docs/free-cloud-features), consultada el 2026-12-02 | Todo tiene que caber en las cuotas por defecto (§1.2). No se pasa a cuenta de pago (decisión D12 de `plan-cierre.md`): la prueba es un tope de gasto; si algo queda encendido por error, no hay cargo |
| Crédito de 5,605.01 MXN, 100 % disponible, vigente del 2026-11-26 al 2027-02-25 | Leído el 2026-12-01 en la consola (Facturación → Créditos) por el dueño de la cuenta | Alcanza para el despliegue mínimo: el escenario B cuesta unos 60 a 85 USD en tres días (`plan-cierre.md` §1.3; precios de lista del 2026-11-23, estimación y no factura). La equivalencia en USD depende del tipo de cambio del día (HYPOTHESIS) |
| La cuenta está en MXN | `plan-cierre.md`, versión revisada | `budget_amount` va en la moneda de la cuenta (`stages/0-bootstrap/variables.tf:265`): el presupuesto se escribe en pesos |
| Un presupuesto cuenta los créditos como ahorro: el gasto real se calcula ya descontados, y si el costo después del ahorro no llega al umbral no se manda la alerta | [Presupuestos](https://docs.cloud.google.com/billing/docs/how-to/budgets), consultada el 2026-12-02 | Con `INCLUDE_ALL_CREDITS` el gasto medido quedaría en 0 mientras dure el crédito y el presupuesto no avisaría nunca. Se cambió a `EXCLUDE_ALL_CREDITS`, que mide el costo antes de créditos (PR #6, commit `5f2435a`, `stages/0-bootstrap/main.tf:283`) |

### 1.2 Cuotas del proyecto

Leídas el 2026-12-01 con `gcloud compute project-info describe` y `gcloud compute regions
describe us-central1` / `us-east4` (`--flatten=quotas`) y registradas en el punto 9 de
[`pendientes-apply.md`](pendientes-apply.md). En prueba gratuita no se pueden aumentar (§1.1).
El uso es el del despliegue de `plan-cierre.md` §1.1 (escenario B), contado en el código, no
medido.

| Cuota (límite leído) | Uso en el despliegue | Efecto en el diseño |
|---|---|---|
| `NETWORKS` (5) | 5: hub, `onprem-sim`, dev, qa y prod (ADR 0029 §6) | Se borró la red `default` antes de `0-bootstrap` (runbook 01, paso 3): con ella las cinco VPC no cabían. Ninguna red más en el proyecto: ni Terratest ni redes a mano |
| `SECURITY_POLICY_CEVAL_RULES` (20) | 10 reglas con expresión por política de Cloud Armor: las 9 OWASP de `modules/cloud-armor/variables.tf:57-65` y `cve-canary` (`main.tf:44-52`) | Caben dos políticas, no tres: **balanceador y Cloud Armor solo en dev y prod**; qa queda sin Cloud Run y sin balanceador. La raíz no deja quitar reglas desde `GCP_TFVARS_JSON` (`stages/3-workloads/envs/prod/load_balancing.tf:166-176`). HYPOTHESIS menor: que `evaluatePreconfiguredWaf` cuente como regla con expresión; se asume que sí |
| `CPUS_ALL_REGIONS` (32), `E2_CPUS` por región (24) | 0 vCPU de Compute | GKE en su mínimo usaría 12 de las 24 vCPU E2 (3 × e2-standard-4) y su autoescalado no cabe: queda apagado (también por §1.3) |
| `IN_USE_ADDRESSES` por región (8) | Hasta 7 en `us-central1`: 3 de Cloud NAT y 4 de las interfaces de los dos gateways de HA VPN | Cabe sin margen. HYPOTHESIS: que las IP de HA VPN cuenten en esta cuota |
| `STATIC_ADDRESSES` e `IN_USE_ADDRESSES` globales (8) | 2: una IP por balanceador externo (`modules/load-balancer/main.tf:177`) | Cabe |
| `FORWARDING_RULES` (15), `URL_MAPS` (10), `TARGET_HTTPS_PROXIES` (10), `SSL_CERTIFICATES` (10), `SECURITY_POLICIES` (10) | Por balanceador: dos reglas (443 y 80), dos mapas, un proxy, un certificado (dos mientras se reemplaza) y una política | Cabe con dos balanceadores |
| `ROUTERS` (10), `VPN_GATEWAYS` (5), `VPN_TUNNELS` (10), `NETWORK_FIREWALL_POLICIES` (10) | 6 routers, 2 gateways de HA VPN, 4 túneles y 5 políticas (`plan-cierre.md` §1.1) | Cabe |
| `GPUS_ALL_REGIONS` (0) | 0 | El diseño no usa GPU |
| Instancias de Cloud SQL y peerings por red | 3 instancias (prod REGIONAL); el hub con un peering por spoke | **Sin leer.** HYPOTHESIS: que la prueba gratuita no limite su número ni la alta disponibilidad de Cloud SQL. <!-- PENDIENTE-RESULTADO: que el apply de las tres instancias de Cloud SQL (prod REGIONAL) y de los tres peerings del hub haya pasado, o el error de cuota --> |

### 1.3 Proyecto sin organización

| Limitación | Fuente | Efecto en el diseño |
|---|---|---|
| `roles/iam.denyAdmin` no se puede dar en un proyecto sin organización, y un rol personalizado tampoco lo sustituye | Punto 93, "Falló el 2026-12-01": `INVALID_ARGUMENT: Role roles/iam.denyAdmin is not supported for this resource.` y `NOT_SUPPORTED` para `iam.denypolicies.*`; la documentación pide Deny Admin en la organización ([deny-access](https://docs.cloud.google.com/iam/docs/deny-access)) | `enable_deny_policy = false`: no hay política de denegación ni ninguna de sus cuatro reglas. Riesgo aceptado en el ADR 0029 §5 (enmienda del 2026-12-02) |
| La etiqueta de protección solo sirve a la regla 1 de la denegación | `stages/0-bootstrap/deny_policy.tf:210-224` (la regla con `resource.matchTag`) | `enable_protection_tags = false` (decisión D7 de `plan-cierre.md`): sin denegación no protege nada, y sus 11 enlaces (bucket, llavero y nueve cuentas) eran HYPOTHESIS (puntos 90 a 92) en el único apply grabado. No es que las etiquetas no existan sin organización: las etiquetas seguras de los spokes sí se usan, y que funcionen con padre proyecto es HYPOTHESIS (punto 110) |
| Sin políticas de organización ni perímetro de VPC-SC | ADR 0029 §1 (HYPOTHESIS que no se puedan usar sin organización) | `org_id` sin valor: `stages/0-bootstrap/org.tf` no crea nada. Lo cubren las reglas de Conftest de cada PR |
| Sin Shared VPC ni firewall jerárquico | [Shared VPC](https://docs.cloud.google.com/vpc/docs/shared-vpc) y [políticas de firewall](https://docs.cloud.google.com/firewall/docs/firewall-policies-overview), citadas en el ADR 0029 | VPC por entorno unida al hub por peering (ADR 0003) y una política de firewall de red por VPC (ADR 0029 §6) |
| Sin dominio ni grupos de Cloud Identity | ADR 0029, "Consecuencias"; `stages/3-workloads/envs/prod/variables.tf:287-299` | `groups = {}` en `1-base` (que un grupo de Google Groups sirva sin organización es HYPOTHESIS). GKE no se puede encender: exige `gke_authenticator_security_group` con la forma `gke-security-groups@<dominio>` |
| Security Command Center por proyecto | [Activación](https://docs.cloud.google.com/security-command-center/docs/activate-scc-overview) | Que se active sin organización es HYPOTHESIS (puntos 2 y 23). `enable_scc_notification` sigue en `false` |

### 1.4 Repositorio público temporal

El dueño hizo público el repositorio el 25 nov 2026 para poder tener entornos de GitHub con
GitHub Free ([guía](guia-colaborador-gcp.md), sección D.1; [`pipeline.md`](pipeline.md) §4). Se
vuelve a privado al terminar (`plan-cierre.md`, fase 8). Mientras tanto:

- Los registros de Actions son públicos. `GCP_TFVARS_JSON` entra a los pasos por `env:`
  (`.github/workflows/_terraform-root.yml:145`, `:180`, `:293`, `:333`), así que los registros
  muestran el JSON, con el correo de alertas. No lleva la cuenta de facturación: solo
  `0-bootstrap` declara `billing_account` (`stages/0-bootstrap/variables.tf:12`), y esa etapa se
  aplica a mano con su `terraform.tfvars`, fuera del pipeline.
- `tf-read` la toma cualquier trabajo del repositorio y lee todos los estados (punto 122).
- Los entornos `common`, `dev`, `qa` y `prod` existen solo para `main`, sin revisores, y `main`
  no tiene protección (guía, sección D.1; decisión D13 de `plan-cierre.md`).

---

## 2. Qué se cambió en cada etapa y por qué

Los valores de `terraform.tfvars` de `0-bootstrap` y de `GCP_TFVARS_JSON` viven fuera del
repositorio. Las filas de las etapas 1 a 3 son las del esqueleto de `plan-cierre.md` §3.1; lo
que cambió en el código tiene su commit.
<!-- PENDIENTE-RESULTADO: confirmar contra el GCP_TFVARS_JSON cargado que las etapas 1 a 3 llevan estos valores -->

### 2.1 `0-bootstrap` (a mano)

| Cambio | Dónde | Por qué |
|---|---|---|
| `enable_deny_policy = false` | `terraform.tfvars`; el código sigue con `true` por defecto (`stages/0-bootstrap/variables.tf:294-299`) | Punto 93 (§1.3) |
| `enable_protection_tags = false` | `terraform.tfvars`; `true` por defecto (`variables.tf:287-292`) | Sin denegación la etiqueta no protege nada (§1.3) |
| Presupuesto con `EXCLUDE_ALL_CREDITS` y monto en MXN | `stages/0-bootstrap/main.tf:283` (PR #6); `budget_amount` en `terraform.tfvars` | Con el crédito, el gasto medido sería 0 y no habría alertas (§1.1) |
| Red `default` borrada antes de la etapa | Runbook 01, paso 3 (a mano) | Reglas abiertas y `NETWORKS` 5 de 5 (§1.2). Verificado el 2026-12-01 (punto 9) |
| 11 APIs que Google habilita por defecto y 3 que habilitó como dependencia, en la lista de permitidos | `scripts/unmanaged-allowlist.txt:26-35` (PR #7: `741fe8f` y `262ee5c`) | Ni `0-bootstrap` las declara ni el código las usa; sin la regla, el trabajo de recursos no administrados de `drift.yml` saldría en rojo |
| Sin `org_id`, `directory_customer_id` ni `access_policy_id`; `onprem_dns_vm = false` | `terraform.tfvars` | Sin organización (§1.3); sin cómputo en la primera ejecución |

### 2.2 `1-base`

| Cambio | Dónde | Por qué |
|---|---|---|
| `groups = {}` | Llave `stages/1-base` de `GCP_TFVARS_JSON` | Sin organización no hay grupos de Cloud Identity, y `user:` está prohibido (Conftest, regla 7). Nadie recibe lectura por Terraform: el dueño la tiene como `owner` |
| `dr_environments = []` (por defecto `["prod"]`, `stages/1-base/variables.tf:249-253`) | Llave `stages/1-base` | Sin DR no se crean las 7 llaves de la región de DR y de la multirregión de prod, que no se pueden borrar (`estimacion-de-costos.md:608-611`) |
| Correos de `security_alert_email` y `essential_contacts` | Llave `stages/1-base` | Salen en los registros públicos (§1.4). `plan-cierre.md` recomendaba una cuenta del equipo (D8); el dueño decidió el 2026-12-01 usar su correo personal y aceptó que se vea en los registros mientras el repositorio sea público |

### 2.3 `2-networks` (hub y spokes)

| Cambio | Dónde | Por qué |
|---|---|---|
| `enable_vpn_dr = false` en el hub (por defecto `true`, `stages/2-networks/variables.tf:206-210`) | Llave `stages/2-networks` | Sin DR. La VPN de DR son otros 4 túneles: 146.00 USD/mes (`estimacion-de-costos.md:422`) |
| `enable_dr = false` en el spoke de prod (el ejemplo trae `true`) | Llave `stages/2-networks/envs/prod` | Sin subredes, router ni NAT de DR |
| `simulate_onprem = true` (por defecto) | — | No hay sitio on-premises; con la VPN real el plan del hub falla en el pipeline (punto 151) |

### 2.4 `3-workloads`

| Cambio | Dónde | Por qué |
|---|---|---|
| Cloud Run, balanceador externo y Cloud Armor solo en dev y prod, en la segunda ejecución (`enable_cloud_run`, `cloud_run_image`) | Llaves `stages/3-workloads/envs/{dev,prod}` | Cuota de reglas con expresión de Cloud Armor (§1.2). El balanceador solo existe con un backend encendido (`load_balancing.tf:75-86`). La imagen tiene que estar antes en el repositorio del entorno (Binary Authorization) |
| `enable_gke = false` en los tres | Llaves de `3-workloads` | Exige un dominio con `gke-security-groups@<dominio>` (§1.3) y 12 vCPU; 405.56 USD/mes en el diseño completo (`estimacion-de-costos.md:566`) |
| `enable_filestore`, `enable_memorystore` y `enable_internal_lb` en `false` | Llaves de `3-workloads` | Costo: 460.80, 295.65 y 109.54 USD/mes (`estimacion-de-costos.md:565-570`); no los pide el video |
| `enable_backup = false` en los tres | Llaves de `3-workloads` | La bóveda de Backup and DR tiene retención forzada de 30 días y pone un gravamen en el proyecto con respaldos retenidos: frenaría el destroy de dev y el borrado del proyecto (punto 86) |
| `enable_dr = false` en prod | Llave `stages/3-workloads/envs/prod` | Sin DR (la réplica de Cloud SQL son 229.77 USD/mes, `estimacion-de-costos.md:423`) |
| `off_hours_shutdown.enabled = false` en dev y qa | Llaves de dev y qa | Con Cloud SQL detenida de noche fallan la prueba de humo y los apply ([guía](guia-colaborador-gcp.md), sección D.3) |
| `enable_mig = false` en los tres; `lb_backend_paths = {}` en qa y prod y `gke_node_pools = {}` en prod | Llaves de `3-workloads` | Sin cómputo de VM en la primera ejecución. Los ejemplos traen rutas `mig` y un pool de GKE; las pruebas sin cómputo los vacían (`stages/3-workloads/envs/prod/tests/workloads.tftest.hcl:839-860`, `:886-898`). HYPOTHESIS: que sin vaciarlos el plan falle |

El MIG de prod que `plan-cierre.md` deja como opcional (fase 6.4) necesita una imagen endurecida:
el módulo rechaza en prod las imágenes públicas base de Google, `debian-cloud` incluida
(`modules/compute-mig/variables.tf:85-92`). Una imagen pública solo pasa en dev y qa.

---

## 3. Cómo cambió el plan

Fuentes: `git log` de `main` y los ADR. Fechas de los commits (UTC−6).

| Fecha | Qué cambió | Por qué | Fuente |
|---|---|---|---|
| 2026-11-20 | Contrato de construcción con el diseño de la especificación: organización, carpetas, proyecto semilla y seis etapas (`0-bootstrap`, `1-org`, `2-security`, `3-networks`, `4-projects`, `5-workloads`) | Seguir la estructura que pide la especificación | `8c29c13`; rama `archivo/multiproyecto` |
| 2026-11-20 y 21 | Construcción en paralelo y sin GCP: módulos, etapas, políticas de Conftest y flujos; ADR 0001 a 0026; auditoría y revisiones 2 y 3 | No había acceso a GCP: se cambió el orden de construcción, no el de despliegue (ADR 0011); código con Terraform 1.9 y pruebas con 1.11 (ADR 0021) | `dcd9c08` a `936b2a0` |
| 2026-11-23 | Revisiones 4 y 5, estimación de costos, mapa CIS (ADR 0027), `destroy.yml`, apagado fuera de horario (ADR 0028) y backlog | Costo y cumplimiento antes del primer apply | `076f48f` a `d22d164` |
| 2026-11-23 | Junta con Banorte: todo en un solo proyecto, un video de la ejecución y una presentación | Pedido del cliente | ADR 0029, línea `Tipo`; [`plan-presentacion-final.md`](plan-presentacion-final.md) |
| 2026-11-24 | **Un solo proyecto** (ADR 0029): cuatro etapas, organización opcional, nueve cuentas del pipeline, sin Shared VPC, carpetas ni firewall jerárquico, política de denegación con etiqueta en el proyecto; ADR 0009 y 0019 reemplazados; se retiran `folders` y `project-factory` (24 módulos) | Pedido del cliente; en un proyecto suelto no existen Shared VPC, carpetas ni firewall jerárquico | `f548f6e`, `c526bf9` (R0) a `559bd22` |
| 2026-11-24 | Revisión y re-revisión de seguridad, y tres enmiendas del ADR 0029 el mismo día: cuentas de ejecución en `1-base`, WIF de escritura solo desde `main` (`attribute.deploy`), denegación con cuatro reglas, roles de cargas condicionados por entorno | La cuenta de cargas de un entorno alcanzaba cuentas, secretos y Cloud SQL de otro | `d54dcb2`, `9e3ee07`; ADR 0029, "Estado" |
| 2026-11-25 | PR #1 integra el diseño de un solo proyecto en `main`; PR #2, el guion del video. Repositorio público temporal; entornos sin revisores y `main` sin protección | GitHub Free no da entornos en un repositorio privado | `7b1e4d5`, `de1e77c`; guía, sección D.1 |
| 2026-11-25 | Un merge de solo `gcp-datacenter/docs/` no dispara `apply.yml` (punto 144) | — | `e726078` (PR #4) |
| 2026-12-01 | Proyecto real, sin organización y en prueba gratuita: cuotas leídas, red `default` borrada, APIs mínimas habilitadas y Deny Admin imposible (puntos 9, 22 y 93) | Primer contacto con GCP | `a0eb21b`, `581099d` (PR #5) |
| 2026-12-01 | **Plan de cierre:** se despliega el escenario B (sin GKE, MIG, Filestore, Memorystore, balanceador interno, Backup and DR ni DR); balanceador solo en dev y prod; `enable_deny_policy` y `enable_protection_tags` en `false`; la primera ejecución de `apply.yml` es la cadena completa sin cómputo, pensada para salir en verde y grabada, en lugar de la rebanada vertical que terminaba en rojo a propósito | Crédito, cuotas (`NETWORKS` 5, reglas con expresión 20), gravamen de la bóveda y dos días hasta la entrega del 3 dic | `9391f4c`, `062a572` (PR #5); [`plan-cierre.md`](plan-cierre.md) |
| 2026-12-01 | Presupuesto con `EXCLUDE_ALL_CREDITS` | §1.1 | `5f2435a` (PR #6) |
| 2026-12-01 y 02 | Lista de permitidos con 11 APIs por defecto y 3 dependencias | `drift.yml` las reportaría como no administradas | `741fe8f`, `262ee5c` (PR #7) |
| 2026-12-02 | `0-bootstrap` aplicado a mano y grabado; la primera ejecución de `apply.yml` falla en `terraform init` del plan de `1-base` | §6 | Ejecución 46824239644; el arreglo va en la rama `fix/primer-plan-sin-estado` |
| 2026-12-02 | Este documento; enmienda del ADR 0029 (sin organización no hay política de denegación) | Punto 93 | Rama `docs/cierre-prueba-gratuita` |

---

## 4. Cobertura de la especificación

Estados:

- **Demostrado:** comprobado con evidencia (fecha y comando), en GCP o, si el requisito es sobre
  el repositorio, en el repositorio.
- **Diseñado y probado sin GCP:** construido y probado con proveedores simulados, Conftest o
  `selftest.sh`; no se despliega en este proyecto.
- **Diseñado:** construido y desplegado (o por desplegar) el 2 dic; el resultado falta
  (`PENDIENTE-RESULTADO`). Estado provisional.
- **Imposible en este proyecto:** lo impide la falta de organización o la prueba gratuita.
- **Hueco:** no tiene lugar hoy (§5). **No construido:** fuera del diseño.

### 4.1 Objetivos medibles y criterios de aceptación

| Requisito (sección de la especificación) | Estado | Dónde |
|---|---|---|
| Plataforma desde cero en menos de 90 minutos con un pipeline (Objetivos medibles) | Diseñado <!-- PENDIENTE-RESULTADO: tiempo de la primera ejecución completa de apply.yml en verde, por raíz, y cuántos intentos hubo --> | `apply.yml`; punto 10. El apply de `0-bootstrap` duró unos 6 minutos, de 00:05 a 00:11 aproximadamente (§6) |
| Cero recursos creados a mano en producción, comprobado con Cloud Asset Inventory (Objetivos medibles) | Diseñado <!-- PENDIENTE-RESULTADO: resultado del trabajo de recursos no administrados de drift.yml --> | `drift.yml`, `scripts/unmanaged-resources.py`, `scripts/unmanaged-allowlist.txt`; punto 49 |
| 99.9 % de disponibilidad, RPO ≤ 15 min y RTO ≤ 4 h (Objetivos medibles); simulacro de DR de Cloud SQL y GKE en `us-east4` (Criterios de aceptación) | Diseñado y probado sin GCP | DR apagado por costo y tiempo (§2); [runbook 04](runbooks/04-conmutacion-a-dr.md); ADR 0002 y 0022. Sin GKE no hay carga de GKE que restaurar |
| CIS sin hallazgos críticos ni altos en SCC (Objetivos medibles y Criterios de aceptación) | Diseñado y probado sin GCP | checkov en cada PR, [`cumplimiento-cis.md`](cumplimiento-cis.md), ADR 0027. Activar SCC sin organización es HYPOTHESIS <!-- PENDIENTE-RESULTADO: si SCC se pudo activar en el proyecto y qué hallazgos críticos o altos mostró --> |
| Despliegue limpio de las etapas en una organización de prueba, sin pasos manuales fuera de la etapa 0 (Criterios de aceptación) | Diseñado. Imposible en una organización | `0-bootstrap` demostrado el 2026-12-02 (§6). Pasos a mano fuera de la etapa 0, a propósito: red `default`, APIs mínimas, imagen de prueba y activación de SCC (runbook 01, guía E.3) <!-- PENDIENTE-RESULTADO: apply de 1-base, hub, spokes y cargas de dev, qa y prod en verde (número de ejecución) --> |
| Segundo `plan` sin cambios (Criterios de aceptación) | Demostrado en `0-bootstrap`; diseñado en las etapas 1 a 3 <!-- PENDIENTE-RESULTADO: drift.yml sin incidencias en las raíces de las etapas 1 a 3 --> | `terraform plan -detailed-exitcode` dio 0 en `0-bootstrap` el 2026-12-02 (§6); `drift.yml`; punto 11 |
| `destroy` de dev sin huérfanos (Criterios de aceptación) | Diseñado <!-- PENDIENTE-RESULTADO: destroy.yml de dev y su búsqueda de huérfanos (número de ejecución y resultado) --> | `destroy.yml`, `scripts/destroy-orphans.py`; puntos 11 y 85 a 89. `enable_backup = false` evita el freno de la bóveda |
| El pipeline bloquea un PR que viola una política (Criterios de aceptación) | Diseñado <!-- PENDIENTE-RESULTADO: PR de prueba con la comprobación de Conftest en rojo (número de PR) --> | 12 reglas en `policies/`; `pr.yml`. Con `main` sin protección, lo que se demuestra es la comprobación en rojo, no que GitHub impida el merge (decisión D13) |
| Una VM de prod alcanza on-premises por IP privada y resuelve su DNS (Criterios de aceptación) | Diseñado <!-- PENDIENTE-RESULTADO: ruta de dev a onprem-sim en la prueba de humo y, si se hizo, la Connectivity Test de prod a onprem-sim --> | Hub con HA VPN a `onprem-sim` y reenvío de DNS. Sin cómputo en prod no hay VM que pruebe el DNS; el MIG de prod necesita imagen endurecida (§2.4). Puntos 6, 7 y 128 a 130 |
| Cada módulo con README, ejemplo funcional y al menos una prueba (Criterios de aceptación) | Demostrado en el repositorio | `ls modules/*/README.md`, `ls modules/*/examples/basic/main.tf` y `ls modules/*/tests/*.tftest.hcl`, cada uno con `\| wc -l` → 24 (2026-12-02); `bash scripts/docs.sh --check` → `PASS (33)`. Los ejemplos validan y planean; no se aplicaron |

### 4.2 Alcance y componentes

| Requisito (sección de la especificación) | Estado | Dónde |
|---|---|---|
| Organización, carpetas, proyectos y políticas de organización (Dentro del alcance; Jerarquía de recursos) | Imposible en este proyecto | Pedido del cliente de un solo proyecto (ADR 0029). Las políticas existen como código opcional (`stages/0-bootstrap/org.tf`, `modules/org`); sin organización las cubre Conftest |
| Facturación con presupuesto y alertas (Dentro del alcance; Riesgos) | Demostrado en parte | El presupuesto lo creó `0-bootstrap` el 2026-12-02, con `EXCLUDE_ALL_CREDITS`. Que lleguen los correos no está comprobado |
| IAM por grupos, sin usuarios, mínimo privilegio y WIF (Componentes: identidad) | Demostrado en parte | `0-bootstrap` creó las nueve cuentas, sus roles y WIF el 2026-12-02. `groups = {}` (§2.2); `user:` lo rechaza Conftest <!-- PENDIENTE-RESULTADO: que los apply obtengan su cuenta por attribute.deploy y los plan solo tf-read (puntos 123 y 124) --> |
| Hub-and-spoke con Shared VPC, subredes privadas, Private Google Access, Cloud NAT y flow logs (Componentes: red núcleo) | Diseñado; Shared VPC imposible | VPC por entorno con peering al hub (ADR 0003 y 0029 §6), NAT por spoke (ADR 0004), flow logs al 50 % en dev y qa y al 100 % en prod y el hub (ADR 0027) <!-- PENDIENTE-RESULTADO: apply del hub y de los tres spokes, con los peerings activos --> |
| Firewall jerárquico que niega por defecto, reglas por etiqueta segura (Componentes: seguridad perimetral) | Diseñado; jerárquico imposible | Política de firewall de red por VPC (ADR 0029 §6); etiquetas seguras con padre proyecto, HYPOTHESIS (punto 110) <!-- PENDIENTE-RESULTADO: que el spoke de dev cree sus etiquetas seguras y su política (punto 110) --> |
| Cloud Armor con OWASP y balanceador HTTPS global con certificado administrado (Componentes: seguridad perimetral y balanceo) | Diseñado, solo en dev y prod | `modules/cloud-armor`, `modules/load-balancer`; cuota de §1.2. El certificado necesita que el dominio apunte a la IP <!-- PENDIENTE-RESULTADO: segunda ejecución con Cloud Run, balanceador y Cloud Armor en dev y prod, y estado del certificado --> |
| Balanceador interno para servicios internos (Componentes: balanceo) | Diseñado y probado sin GCP | Apagado por costo (§2.4); ADR 0005 y 0022 |
| Cloud IDS (Componentes: seguridad perimetral) | No construido | Pendientes, §5; backlog M18 |
| Zonas privadas por entorno y reenvío condicional a on-premises (Componentes: DNS) | Diseñado | `stages/2-networks/dns.tf`, zonas de cada spoke; punto 7 <!-- PENDIENTE-RESULTADO: zonas y reenvío creados por el hub y los spokes --> |
| HA VPN con dos túneles y BGP; Interconnect opcional (Componentes: conectividad híbrida) | Diseñado con on-premises simulado | `onprem-sim` y HA VPN entre VPC (ADR 0006); VPN de DR apagada; Interconnect solo como interruptor del módulo <!-- PENDIENTE-RESULTADO: túneles establecidos y sesiones BGP arriba --> |
| MIG con imagen endurecida, Shielded VM, autoescalado y autocuración (Componentes: cómputo virtual) | Diseñado y probado sin GCP | `modules/compute-mig`; Conftest `shielded_vm`. Apagado en el despliegue (§2.4) |
| GKE privado y regional en prod, Workload Identity y Binary Authorization (Componentes: contenedores) | Diseñado y probado sin GCP; imposible sin dominio | `modules/gke`, ADR 0012 y 0024; exige `gke-security-groups@<dominio>` (§1.3) |
| Cloud Run (Componentes: contenedores) | Diseñado | Dev y prod, detrás del balanceador (ADR 0020) <!-- PENDIENTE-RESULTADO: servicio de Cloud Run de dev y prod respondiendo detrás del balanceador --> |
| Cloud Storage con CMEK, versionado y ciclo de vida; Filestore (Componentes: almacenamiento) | Demostrado en parte; Filestore diseñado y probado sin GCP | Bucket de estado creado por `0-bootstrap` el 2026-12-02. Buckets de cada entorno en `3-workloads`; Filestore apagado <!-- PENDIENTE-RESULTADO: buckets de 1-base y de 3-workloads creados --> |
| Cloud SQL con HA regional en prod, IP privada y réplica en DR; Memorystore (Componentes: bases de datos) | Diseñado; réplica y Memorystore diseñados y probados sin GCP | `modules/cloud-sql` (REGIONAL en prod), Conftest `sql_public_ip`; réplica apagada con DR <!-- PENDIENTE-RESULTADO: tres instancias de Cloud SQL con IP privada y sin IP pública --> |
| KMS con rotación de 90 días; secretos sin texto plano en Terraform (Componentes: llaves y secretos) | Demostrado en parte | Llave del estado creada por `0-bootstrap` el 2026-12-02; llaves de entorno y contenedores de secretos en `1-base`; ADR 0015 <!-- PENDIENTE-RESULTADO: llaves y contenedores de secretos de 1-base creados --> |
| Perímetro de VPC-SC para prod (Componentes: perímetro de datos) | Imposible en este proyecto | Pide organización y política de acceso; código opcional en `0-bootstrap` (ADR 0029 §1) |
| Sink de auditoría a bucket con retención bloqueada; alertas y dashboards (Componentes: monitoreo y auditoría) | Diseñado | `1-base` (`log-export`, `audit-alerts`); `log_retention_locked` es irreversible y queda a decisión del equipo <!-- PENDIENTE-RESULTADO: sink, bucket de logs y alertas de 1-base creados --> |
| Backup and DR con políticas diarias, retención de 30 días y región secundaria (Componentes: respaldo y DR) | Diseñado y probado sin GCP | `modules/backup-dr`; apagado por el gravamen (punto 86) |

### 4.3 Entregable, pipeline, pruebas y documentación

| Requisito (sección de la especificación) | Estado | Dónde |
|---|---|---|
| Módulos reutilizables y raíces por etapa y entorno (Estructura del repositorio) | Demostrado, con desviación | 24 módulos y 9 raíces en cuatro etapas, no seis (ADR 0029) |
| Cada etapa lee la anterior; la etapa 0 una vez a mano, las demás solo desde el pipeline (Orden de despliegue) | Demostrado en `0-bootstrap`; diseñado en las etapas 1 a 3 | `remote_state.tf` de cada raíz; `apply.yml` |
| Backend `gcs` con prefijo por etapa y entorno, versionado, CMEK, acceso uniforme y bloqueo nativo; cada cuenta solo su prefijo (Estado remoto) | Demostrado en parte | Estado de `0-bootstrap` migrado al bucket el 2026-12-02 (§6). Las condiciones por prefijo son el punto 1 <!-- PENDIENTE-RESULTADO: que cada cuenta de raíz inicialice, lea y escriba solo su prefijo (punto 1) --> |
| Versiones fijadas con `.terraform.lock.hcl`, nombres, etiquetas obligatorias, README con terraform-docs, sin secretos, WIF sin llaves JSON (Convenciones obligatorias) | Demostrado en el repositorio | `versions.tf` y lock de cada raíz; Conftest `required_labels`; `bash scripts/docs.sh --check` → `PASS (33)` (2026-12-02); ADR 0001 y 0023 |
| `fmt`, `validate`, `tflint` y checkov en cada PR; Conftest sobre el plan (Flujo del pipeline, pasos 1 y 2) | Diseñado y probado sin GCP | `pr.yml`; `policy-check.sh` → 138 pruebas y 43 planes de ejemplo con el resultado esperado (README, 24 nov 2026) |
| Plan por etapa y entorno con resumen en el PR y costo con Infracost (paso 3) | Diseñado; Infracost es hueco (§5) | `pr.yml` con `GCP_ENABLED`; `plan-gate` |
| Merge a `main` aplica dev; qa después de dev; prod con dos revisores (pasos 4 y 5) | Diseñado; los revisores son hueco (§5) | `apply.yml`: dev, prueba de humo de dev, qa y prod en cadena |
| Drift diario (paso 6) | Diseñado <!-- PENDIENTE-RESULTADO: ejecución de drift.yml sin incidencias --> | `drift.yml` |
| Ramas protegidas y CODEOWNERS por etapa (Gobierno) | Hueco (§5) | `.github/CODEOWNERS` con marcadores |
| Una cuenta por etapa con mínimo privilegio, por WIF (Gobierno) | Demostrado en parte | Nueve cuentas creadas por `0-bootstrap`; su uso es el pendiente de la fila de IAM de §4.2 |
| Versionado semántico de módulos con etiquetas Git (Gobierno) | Hueco (§5) | Módulos por ruta relativa (ADR 0013) |
| ADR en `docs/adr/` (Gobierno) | Demostrado | 29 ADR con su índice ([`adr/README.md`](adr/README.md)) |
| Integración nocturna y extremo a extremo con Terratest (Estrategia de pruebas) | Hueco (§5); la organización de prueba es imposible | `tests/`; la prueba de humo de dev corre en `apply.yml` |
| README, diagramas, runbooks y ADR de regiones, GKE frente a VM y CI/CD (Documentación entregable) | Demostrado | `README.md`, cinco diagramas en `docs/diagramas/`, runbooks 01 a 05, ADR 0002, 0012 y 0007 |
| Tres sesiones de transferencia de conocimiento (Documentación entregable) | Diseñado | [`transferencia-de-conocimiento.md`](transferencia-de-conocimiento.md); las sesiones no se registran en el repositorio |
| Estimación de costos y mitigación (presupuesto, Infracost, apagado fuera de horario) (Riesgos y estimación de costos) | Demostrado en parte | [`estimacion-de-costos.md`](estimacion-de-costos.md); presupuesto creado; apagado fuera de horario diseñado y apagado en el despliegue (ADR 0028); Infracost es hueco |
| Regiones `us-central1` y `us-east4`; Terraform ≥ 1.9 y proveedor 6.x (Supuestos y restricciones) | Demostrado | Variables `primary_region` y `dr_region`; `pr.yml` comprueba el código con Terraform 1.9.8 (ADR 0021) |

---

## 5. Huecos que no tienen lugar hoy

| Hueco | Cómo está hoy | Por qué no se cierra ahora | Qué lo cerraría |
|---|---|---|---|
| Infracost | Sin el secreto `INFRACOST_API_KEY`: `pr.yml` omite el costo (`.github/workflows/pr.yml:319-325`) y el resumen lo dice (`:366`) | Nadie del equipo ha generado la llave; generarla es darse de alta en un servicio externo, y eso lo decide el equipo | `gh secret set INFRACOST_API_KEY` con una llave del equipo |
| Dos revisores en prod | Los entornos `common` y `prod` no tienen revisores requeridos (decisión del dueño del 25 nov, guía D.1); el diseño los pide ([`pipeline.md`](pipeline.md) §2: revisores en `common`, dos en `prod` y "Prevent self-review") | Decisión del dueño: sin revisores, cualquier colaborador despliega sin esperar una aprobación | Required reviewers y "Prevent self-review" en `common` y `prod`. En privado, con GitHub Pro o Team (`pipeline.md` §4) |
| Ramas protegidas y CODEOWNERS | `main` sin protección (decisión D13); `.github/CODEOWNERS` con `@PENDIENTE-red`, `@PENDIENTE-seguridad` y `@PENDIENTE-plataforma`, que GitHub ignora | Faltan los usuarios de cada área, y en privado la protección depende del plan de GitHub | Usuarios reales en `CODEOWNERS` y protección de `main` con las comprobaciones de `pr.yml` y `plan-gate` como obligatorias ([guía](guia-colaborador-gcp.md), D.4) |
| Etiquetas Git de versión de módulos | `git tag` no lista ninguna; las raíces consumen los módulos por ruta relativa (ADR 0013; contrato §9.3) | Una etiqueta `modules/<módulo>/vX.Y.Z` solo dispara `terratest.yml`, que está desactivado | Publicar etiquetas y consumirlas con `?ref=` cuando haya Terratest |
| Terratest y la corrida nocturna | `terratest.yml` desactivado en GitHub (fase 1.3 de `plan-cierre.md`): con `GCP_ENABLED` su corrida nocturna (`.github/workflows/terratest.yml:48-49`) fallaría cada noche por variables que no existen | Necesita un proyecto de pruebas distinto del de la landing zone (`scripts/terratest-project-check.py`), y este ya usa sus 5 redes | Un proyecto de pruebas propio con `TERRATEST_PROJECT_ID` y volver a habilitar el flujo |
| Registros públicos de Actions con el JSON | Mientras el repositorio sea público, cualquiera lee los registros, con `GCP_TFVARS_JSON` y su correo de alertas (§1.4) | Los entornos con GitHub Free solo existen en un repositorio público | Volver a privado (fase 8.6), borrar los registros (`gh run delete`, fase 8.5) y una cuenta del equipo en los correos (D8) |

---

## 6. Hechos comprobados

- **Cuotas y red `default`:** verificado el 2026-12-01 con `gcloud compute project-info
  describe` y `gcloud compute regions describe` (§1.2) y, después de borrar la red `default`,
  `NETWORKS` en uso 0 de 5 (punto 9).
- **Deny Admin:** falló el 2026-12-01 con `gcloud projects add-iam-policy-binding` (punto 93,
  §1.3).
- **Crédito:** 5,605.01 MXN, 100 % disponible, vigente del 2026-11-26 al 2027-02-25, leído el
  2026-12-01 en Facturación → Créditos.
- **`0-bootstrap`:** aplicado a mano el 2026-12-02, de 00:05 a 00:11 aproximadamente (hora
  local), y grabado. Su estado quedó en
  `gs://bnt-bootstrap-ops-tfstate-eq2/0-bootstrap/default.tfstate`, y después de migrarlo
  `terraform plan -detailed-exitcode` salió con 0.
- **APIs:** el 2026-12-02, después del apply, `gcloud services list --enabled` lista 61 APIs,
  todas declaradas en `0-bootstrap` o permitidas con motivo en `scripts/unmanaged-allowlist.txt`
  (commit `262ee5c`, PR #7).
- **Primera ejecución de `apply.yml`** (46824239644, 2026-12-02): falló en `terraform init` del
  trabajo `plan` de `1-base`. Con una raíz que todavía no tiene estado, el backend `gcs` toma el
  candado y escribe un estado vacío al inicializarse aunque el plan lleve `-lock=false` (código
  de Terraform 1.16.5, `internal/backend/remote-state/gcs/backend_state.go:113-121`), y la cuenta
  de lectura `tf-read` no puede escribir en el bucket. El arreglo va en la rama
  `fix/primer-plan-sin-estado`.
  <!-- PENDIENTE-RESULTADO: número de la ejecución que pasó después del arreglo y qué cambió -->
