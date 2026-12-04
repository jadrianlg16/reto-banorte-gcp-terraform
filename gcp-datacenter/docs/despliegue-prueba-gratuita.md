# Despliegue en la prueba gratuita de Google Cloud

Equipo 2, TC3003B, socio formador Banorte. Qué cambió del diseño para desplegarlo en el proyecto
real del equipo: un proyecto de GCP **sin organización**, ligado a una cuenta de facturación en
**prueba gratuita**, en MXN. Escrito el 2026-12-02 sobre el código de `main` en `92e2705` (PR #7)
y actualizado el mismo día, después del despliegue, sobre `679ead0` (PR #15).
El diseño de un solo proyecto está en el [ADR 0029](adr/0029-un-solo-proyecto.md); el plan de
trabajo de estos días, en [`plan-cierre.md`](plan-cierre.md); el registro de lo comprobado, en
[`pendientes-apply.md`](pendientes-apply.md). Este documento no los reemplaza: junta en un lugar
las limitaciones, lo que se cambió por ellas y lo que cubre el resultado.

Convenciones:

- Lo comprobado lleva fecha y comando o fuente; lo que no, **HYPOTHESIS**.
- Los números de ejecución son de GitHub Actions (`apply.yml` salvo que se diga otro flujo); las
  horas, locales (UTC−6). Las duraciones salen de `createdAt` y `updatedAt` de `gh run view`.
- El destroy de dev y el PR bloqueado por una política se registraron el mismo 2 dic (§4.1, §6).
- La especificación de Banorte se cita por sección, sin copiar su texto (contrato §1, regla 7).
- Rutas relativas a `gcp-datacenter/`, salvo las que empiezan con `.github/`.

Contenido:

0. [En resumen: limitaciones y cambios, de punta a punta](#0-en-resumen-limitaciones-y-cambios-de-punta-a-punta)
1. [Limitaciones y su efecto en el diseño](#1-limitaciones-y-su-efecto-en-el-diseño)
2. [Qué se cambió en cada etapa y por qué](#2-qué-se-cambió-en-cada-etapa-y-por-qué)
3. [Cómo cambió el plan](#3-cómo-cambió-el-plan)
4. [Cobertura de la especificación](#4-cobertura-de-la-especificación)
5. [Huecos que no tienen lugar hoy](#5-huecos-que-no-tienen-lugar-hoy)
6. [Hechos comprobados](#6-hechos-comprobados)

---

## 0. En resumen: limitaciones y cambios, de punta a punta

El diseño pasó por cuatro recortes. Ninguno borró código: lo que no cabe se apaga con una
variable (`enable_*`, `org_id`), así que con una organización y una cuenta de pago el mismo
código enciende el diseño completo.

| Paso | Qué cambió | Por qué | Detalle |
|---|---|---|---|
| 1. Diseño de la especificación (20 nov) | Organización, carpetas, proyecto semilla, varios proyectos y seis etapas | Es la estructura que pide la especificación | §3; rama `archivo/multiproyecto` |
| 2. Un solo proyecto (24 nov) | Cuatro etapas (`0-bootstrap`, `1-base`, `2-networks`, `3-workloads`); una VPC por entorno con peering al hub; sin Shared VPC, carpetas ni firewall jerárquico | Pedido de Banorte en la junta del 23 nov; en un proyecto suelto esas piezas no existen | ADR 0029; §3 |
| 3. Proyecto real sin organización y en prueba gratuita (1 dic) | Sin políticas de organización, VPC-SC, política de denegación, grupos ni GKE. Red `default` borrada para que quepan las cinco VPC. Escenario B: sin MIG, Filestore, Memorystore, balanceador interno, Backup and DR ni DR. Balanceador y Cloud Armor solo en dev y prod. Presupuesto con `EXCLUDE_ALL_CREDITS` | Sin organización no hay Deny Admin ni dominio; en prueba gratuita las cuotas no se aumentan (`NETWORKS` 5, reglas con expresión de Cloud Armor 20) y el crédito es de 5,605.01 MXN; la bóveda de respaldos frenaría el borrado del proyecto | §1, §2.1 a §2.4 |
| 4. Despliegue real (2 dic) | Siete PR de arreglo (#8 y #10 a #15) y dos cambios de valores (Cloud Run en dev y prod; dominios de sslip.io) | Cada uno corrige algo que solo GCP podía mostrar: estado vacío del primer plan, nombre del servicio de auditoría de Cloud SQL, prueba de humo, diferencias perpetuas del tablero y de Cloud Run, permiso para leer la imagen, reemplazo de la verificación de disponibilidad, región en URL en Conftest y formas de Cloud Asset. Una cuota que no estaba en la lista (cuentas de servicio por minuto) solo pidió volver a correr | §2, §3, §6 |

Resultado al 2026-12-02: las cuatro etapas aplicadas en el proyecto, con las etapas 1 a 3 solo
por el pipeline; Cloud Run detrás del balanceador con certificado válido en dev y prod; `drift.yml`
sin cambios y sin recursos no administrados; un PR que viola dos políticas, en rojo; y dev
destruido por `destroy.yml` (28 recursos), con la búsqueda de huérfanos en rojo por un respaldo
retenido de Cloud SQL que después se borró a mano (§4 y §6). qa, prod, el hub y `1-base`
siguieron encendidos hasta la noche del 3 dic. Ese día se desvinculó la facturación y se cerraron
este proyecto y el nuevo del 3 dic (§3; `plan-cierre.md`, fase 8). El repositorio se queda público
por decisión del dueño (§1.4).

---

## 1. Limitaciones y su efecto en el diseño

### 1.1 Cuenta de facturación en prueba gratuita

| Limitación | Fuente | Efecto en el diseño |
|---|---|---|
| Programa de 90 días con crédito. Mientras la cuenta esté en prueba no se pueden pedir aumentos de cuota, agregar GPU a las VM ni crear VM de Windows Server. Si se acaba el crédito o pasan los 90 días sin pasar a cuenta de pago, los recursos se detienen | [Funciones de la prueba gratuita](https://docs.cloud.google.com/free/docs/free-cloud-features), consultada el 2026-12-02 | Todo tiene que caber en las cuotas por defecto (§1.2). No se pasa a cuenta de pago (decisión D12 de `plan-cierre.md`): la prueba es un tope de gasto; si algo queda encendido por error, no hay cargo |
| Crédito de 5,605.01 MXN, 100 % disponible, vigente del 2026-11-26 al 2027-02-25 | Leído el 2026-12-01 en la consola (Facturación → Créditos) por el dueño de la cuenta | Alcanza para el despliegue mínimo: el escenario B cuesta unos 60 a 85 USD en tres días (`plan-cierre.md` §1.3; precios de lista del 2026-11-23, estimación y no factura). La equivalencia en USD depende del tipo de cambio del día (HYPOTHESIS). El 2026-12-02 a las 15:50 (hora local), con todo desplegado desde la mañana, la barra de la prueba gratuita de la consola mostraba 5,604.79 de crédito y 84 días restantes: el gasto del día todavía no se reflejaba (HYPOTHESIS: los cargos llegan a Facturación con retraso). El gasto real no está registrado en el repositorio |
| La cuenta está en MXN | `plan-cierre.md`, versión revisada | `budget_amount` va en la moneda de la cuenta (`stages/0-bootstrap/variables.tf:265`): el presupuesto se escribe en pesos |
| Un presupuesto cuenta los créditos como ahorro: el gasto real se calcula ya descontados, y si el costo después del ahorro no llega al umbral no se manda la alerta | [Presupuestos](https://docs.cloud.google.com/billing/docs/how-to/budgets), consultada el 2026-12-02 | Con `INCLUDE_ALL_CREDITS` el gasto medido quedaría en 0 mientras dure el crédito y el presupuesto no avisaría nunca. Se cambió a `EXCLUDE_ALL_CREDITS`, que mide el costo antes de créditos (PR #6, commit `5f2435a`, `stages/0-bootstrap/main.tf:283`) |

### 1.2 Cuotas del proyecto

Leídas el 2026-12-01 con `gcloud compute project-info describe` y `gcloud compute regions
describe us-central1` / `us-east4` (`--flatten=quotas`) y registradas en el punto 9 de
[`pendientes-apply.md`](pendientes-apply.md). En prueba gratuita no se pueden aumentar (§1.1).
El uso es el del despliegue de `plan-cierre.md` §1.1 (escenario B), contado en el código, no
medido. El 2026-12-02 el escenario B se aplicó entero sin un error de estas cuotas (punto 9).

| Cuota (límite leído) | Uso en el despliegue | Efecto en el diseño |
|---|---|---|
| `NETWORKS` (5) | 5: hub, `onprem-sim`, dev, qa y prod (ADR 0029 §6) | Se borró la red `default` antes de `0-bootstrap` (runbook 01, paso 3): con ella las cinco VPC no cabían. Ninguna red más en el proyecto: ni Terratest ni redes a mano |
| `SECURITY_POLICY_CEVAL_RULES` (20) | 10 reglas con expresión por política de Cloud Armor: las 9 OWASP de `modules/cloud-armor/variables.tf:57-65` y `cve-canary` (`main.tf:44-52`) | Caben dos políticas, no tres: **balanceador y Cloud Armor solo en dev y prod**; qa queda sin Cloud Run y sin balanceador. La raíz no deja quitar reglas desde `GCP_TFVARS_JSON` (`stages/3-workloads/envs/prod/load_balancing.tf:166-176`). HYPOTHESIS menor: que `evaluatePreconfiguredWaf` cuente como regla con expresión; se asume que sí. Comprobado el 2026-12-02: las dos políticas se crearon sin error de cuota (dev en 46958993442, prod en 46965091280) |
| `CPUS_ALL_REGIONS` (32), `E2_CPUS` por región (24) | 0 vCPU de Compute | GKE en su mínimo usaría 12 de las 24 vCPU E2 (3 × e2-standard-4) y su autoescalado no cabe: queda apagado (también por §1.3) |
| `IN_USE_ADDRESSES` por región (8) | Hasta 7 en `us-central1`: 3 de Cloud NAT y 4 de las interfaces de los dos gateways de HA VPN | Cabe sin margen. HYPOTHESIS: que las IP de HA VPN cuenten en esta cuota |
| `STATIC_ADDRESSES` e `IN_USE_ADDRESSES` globales (8) | 2: una IP por balanceador externo (`modules/load-balancer/main.tf:177`) | Cabe |
| `FORWARDING_RULES` (15), `URL_MAPS` (10), `TARGET_HTTPS_PROXIES` (10), `SSL_CERTIFICATES` (10), `SECURITY_POLICIES` (10) | Por balanceador: dos reglas (443 y 80), dos mapas, un proxy, un certificado (dos mientras se reemplaza) y una política | Cabe con dos balanceadores. Comprobado el 2026-12-02: el cambio de dominio (46971274044) creó el certificado nuevo antes de borrar el anterior en dev y prod |
| `ROUTERS` (10), `VPN_GATEWAYS` (5), `VPN_TUNNELS` (10), `NETWORK_FIREWALL_POLICIES` (10) | 6 routers, 2 gateways de HA VPN, 4 túneles y 5 políticas (`plan-cierre.md` §1.1) | Cabe |
| `GPUS_ALL_REGIONS` (0) | 0 | El diseño no usa GPU |
| Instancias de Cloud SQL y peerings por red | 3 instancias (prod REGIONAL); el hub con un peering por spoke | Límites sin leer, pero **cupo**: el 2026-12-02 se crearon las tres instancias (prod `REGIONAL`, dev y qa `ZONAL`, según el plan) y los tres peerings del hub, sin error de cuota ni de la prueba gratuita (46933340320 para dev; 46941537473 para qa y prod) |
| Cuentas de servicio creadas por minuto (límite sin leer; no estaba en la lista) | `1-base` crea 14 cuentas de ejecución en un solo apply | `Error 429 ... Service accounts created per minute per project` en dos cuentas (46929070967). El estado guarda lo creado: bastó volver a correr el flujo (46933340320). Ese día no se cambió el código; desde el PR #18 (`2da03a1`, sin aplicar) `1-base` crea las cuentas en cinco tandas con `time_sleep` de 60 s (punto 28) |

### 1.3 Proyecto sin organización

| Limitación | Fuente | Efecto en el diseño |
|---|---|---|
| `roles/iam.denyAdmin` no se puede dar en un proyecto sin organización, y un rol personalizado tampoco lo sustituye | Punto 93, "Falló el 2026-12-01": `INVALID_ARGUMENT: Role roles/iam.denyAdmin is not supported for this resource.` y `NOT_SUPPORTED` para `iam.denypolicies.*`; la documentación pide Deny Admin en la organización ([deny-access](https://docs.cloud.google.com/iam/docs/deny-access)) | `enable_deny_policy = false`: no hay política de denegación ni ninguna de sus cuatro reglas. Riesgo aceptado en el ADR 0029 §5 (enmienda del 2026-12-02) |
| La etiqueta de protección solo sirve a la regla 1 de la denegación | `stages/0-bootstrap/deny_policy.tf:210-224` (la regla con `resource.matchTag`) | `enable_protection_tags = false` (decisión D7 de `plan-cierre.md`): sin denegación no protege nada, y sus 11 enlaces (bucket, llavero y nueve cuentas) eran HYPOTHESIS (puntos 90 a 92) en el único apply grabado. No es que las etiquetas no existan sin organización: las etiquetas seguras de los spokes sí se usan y se crearon el 2026-12-02 con padre el proyecto (punto 110) |
| Sin políticas de organización ni perímetro de VPC-SC | ADR 0029 §1 (HYPOTHESIS que no se puedan usar sin organización) | `org_id` sin valor: `stages/0-bootstrap/org.tf` no crea nada. Lo cubren las reglas de Conftest de cada PR |
| Sin Shared VPC ni firewall jerárquico | [Shared VPC](https://docs.cloud.google.com/vpc/docs/shared-vpc) y [políticas de firewall](https://docs.cloud.google.com/firewall/docs/firewall-policies-overview), citadas en el ADR 0029 | VPC por entorno unida al hub por peering (ADR 0003) y una política de firewall de red por VPC (ADR 0029 §6) |
| Sin dominio ni grupos de Cloud Identity | ADR 0029, "Consecuencias"; `stages/3-workloads/envs/prod/variables.tf:287-296`; `modules/gke/main.tf:78-89` | `groups = {}` en `1-base` (que un grupo de Google Groups sirva sin organización es HYPOTHESIS). Al desplegar, GKE no se podía encender: `enable_gke` exigía `gke_authenticator_security_group` con la forma `gke-security-groups@<dominio>`. Desde el PR #18 (`2da03a1`) el código ya no lo exige: con el grupo en `null` el clúster se crea sin Google Groups for RBAC (sin `authenticator_groups_config`). Verificado el 2026-12-03 en el proyecto nuevo: los clústeres de prod (`us-central1`) y de DR (`us-east4`) se crearon así y están `RUNNING`, sin `authenticatorGroupsConfig` (punto 161, §4.2). En el proyecto del 2 dic quedó apagado por costo y vCPU (§1.2, §2.4) |
| Sin dominio público para el certificado administrado | Decisión D9 de `plan-cierre.md`; `modules/load-balancer/main.tf:187` (el certificado solo pasa a `ACTIVE` cuando el nombre apunta a la IP) | `domain_names` con nombres de sslip.io de la IP real de cada balanceador (`app-dev.<ip-con-guiones>.sslip.io` y `app.<ip-con-guiones>.sslip.io`) en la tercera ejecución con balanceadores (46971274044). Los dos certificados quedaron `ACTIVE` (§6). Con los nombres provisionales de la ejecución anterior, que no apuntaban a las IP, se quedaron en `PROVISIONING` |
| Security Command Center por proyecto | [Activación](https://docs.cloud.google.com/security-command-center/docs/activate-scc-overview); [activación por proyecto](https://docs.cloud.google.com/security-command-center/docs/activate-scc-for-a-project), "Project requirements", citada en [`escaneo-cis-prowler.md`](escaneo-cis-prowler.md) §1 | Sin organización no se activa: Google pide que el proyecto esté asociado a una organización (antes era HYPOTHESIS, puntos 2 y 23). El CIS se mide con Prowler ([`escaneo-cis-prowler.md`](escaneo-cis-prowler.md)). `enable_scc_notification` sigue en `false` |

### 1.4 Repositorio público temporal

El dueño hizo público el repositorio el 25 nov 2026 para poder tener entornos de GitHub con
GitHub Free ([guía](guia-colaborador-gcp.md), sección D.1; [`pipeline.md`](pipeline.md) §4). El
plan era volverlo a privado al terminar (`plan-cierre.md`, fase 8). El 3 dic, al cerrar los
proyectos, el dueño decidió dejarlo público. Mientras siga público:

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
repositorio. Las filas de valores de las etapas 1 a 3 son las del esqueleto de `plan-cierre.md`
§3.1; lo que cambió en el código tiene su PR y su commit.

Contra el `GCP_TFVARS_JSON` cargado se comprobó, con las ejecuciones del 2026-12-02, solo esto:
Cloud Run en dev y prod y qa sin él (46958993442 y 46965091280), y `domain_names` con nombres de
sslip.io de las IP reales, lo único que cambió entre la segunda y la tercera ejecución con
balanceadores (diff de las dos versiones del JSON antes de 46971274044). Las demás llaves no se
compararon una por una. Lo que sí muestran los registros de los apply: ninguna raíz creó ni
planeó un clúster de GKE, un MIG, Filestore, Memorystore ni una bóveda de Backup and DR (`grep`
de `google_container_cluster`, `google_compute_instance_group_manager`,
`google_filestore_instance`, `google_redis_instance` y `google_backup_dr_backup_vault` en los
registros de 46929070967 a 46971274044: 0 líneas), y el hub creó cuatro túneles, los de la VPN
primaria (con la de DR serían ocho).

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
| Auditoría de acceso a datos de Cloud SQL con el servicio `cloudsql.googleapis.com`, no `sqladmin.googleapis.com` | `stages/1-base/main.tf`, `data_access_services` (PR #10, `0e78c05`) | La API rechazó `sqladmin.googleapis.com` con un 400 en 46929070967; la documentación de Cloud SQL da `cloudsql.googleapis.com` (punto 28) |
| `workloads_reader`: `tf-wl-<env>` recibe Artifact Registry Reader solo sobre los repositorios de su entorno | `stages/1-base/artifacts.tf` (PR #13, `814c485`) | Quien despliega Cloud Run necesita leer la imagen; sin eso, 403 en 46958993442 (punto 42) |

### 2.3 `2-networks` (hub y spokes)

| Cambio | Dónde | Por qué |
|---|---|---|
| `enable_vpn_dr = false` en el hub (por defecto `true`, `stages/2-networks/variables.tf:206-210`) | Llave `stages/2-networks` | Sin DR. La VPN de DR son otros 4 túneles: 146.00 USD/mes (`estimacion-de-costos.md:422`) |
| `enable_dr = false` en el spoke de prod (el ejemplo trae `true`) | Llave `stages/2-networks/envs/prod` | Sin subredes, router ni NAT de DR |
| `simulate_onprem = true` (por defecto) | — | No hay sitio on-premises; con la VPN real el plan del hub falla en el pipeline (punto 151) |

### 2.4 `3-workloads`

| Cambio | Dónde | Por qué |
|---|---|---|
| Cloud Run, balanceador externo y Cloud Armor solo en dev y prod, después de la primera cadena en verde (`enable_cloud_run`, `cloud_run_image`): falló en 46958993442 y quedó en 46965091280 | Llaves `stages/3-workloads/envs/{dev,prod}` | Cuota de reglas con expresión de Cloud Armor (§1.2). El balanceador solo existe con un backend encendido (`load_balancing.tf:75-86`). La imagen `hello:1.0.0` se publicó antes en el repositorio de cada entorno (Binary Authorization) |
| `domain_names` con nombres de sslip.io de la IP de cada balanceador | Llaves `stages/3-workloads/envs/{dev,prod}` | Sin dominio propio (§1.3); aplicado en 46971274044 |
| `enable_gke = false` en los tres | Llaves de `3-workloads` | Al desplegar exigía un dominio con `gke-security-groups@<dominio>` (§1.3; desde el PR #18 el código ya no lo exige, punto 161) y usa 12 vCPU; 405.56 USD/mes en el diseño completo (`estimacion-de-costos.md:566`) |
| `enable_filestore`, `enable_memorystore` y `enable_internal_lb` en `false` | Llaves de `3-workloads` | Costo: 460.80, 295.65 y 109.54 USD/mes (`estimacion-de-costos.md:565-570`); no los pide el video |
| `enable_backup = false` en los tres | Llaves de `3-workloads` | La bóveda de Backup and DR tiene retención forzada de 30 días y pone un gravamen en el proyecto con respaldos retenidos: frenaría el destroy de dev y el borrado del proyecto (punto 86) |
| `enable_dr = false` en prod | Llave `stages/3-workloads/envs/prod` | Sin DR (la réplica de Cloud SQL son 229.77 USD/mes, `estimacion-de-costos.md:423`) |
| `off_hours_shutdown.enabled = false` en dev y qa | Llaves de dev y qa | Con Cloud SQL detenida de noche fallan la prueba de humo y los apply ([guía](guia-colaborador-gcp.md), sección D.3) |
| `enable_mig = false` en los tres; `lb_backend_paths = {}` en qa y prod y `gke_node_pools = {}` en prod | Llaves de `3-workloads` | Sin cómputo de VM en la primera ejecución. Los ejemplos traen rutas `mig` y un pool de GKE; las pruebas sin cómputo los vacían (`stages/3-workloads/envs/prod/tests/workloads.tftest.hcl:889-910`, `:936-948`). HYPOTHESIS: que sin vaciarlos el plan falle |
| Tablero base en la forma que devuelve la API | `modules/observability/main.tf` (PR #12, `ec98943`) | La API agrega `targetAxis` y omite `xPos`/`yPos` en 0: cambio perpetuo en cada plan (46941537473, punto 48) |
| `create_before_destroy` en la verificación de disponibilidad | `modules/observability/main.tf` (PR #14, `5bfb3da`) | Cambiar el host la reemplaza, y la API no borra una verificación que usa una alerta (punto 153) |
| `ignore_changes = [scaling]` en el servicio de Cloud Run | `modules/cloud-run/main.tf` (PR #14, `38d2393`) | La API devuelve un bloque `scaling` que el módulo no declara: cambio perpetuo en el plan de `pr.yml` 46965605317 (punto 48) |

El MIG de prod que `plan-cierre.md` deja como opcional (fase 6.4) necesita una imagen endurecida:
el módulo rechaza en prod las imágenes públicas base de Google, `debian-cloud` incluida
(`modules/compute-mig/variables.tf:85-92`). Una imagen pública solo pasa en dev y qa.

### 2.5 Pipeline, políticas, scripts y pruebas

| Cambio | Dónde | Por qué |
|---|---|---|
| Primer plan sin estado: si el prefijo no tiene `default.tfstate`, el plan de `tf-read` parte de un backend local vacío y el apply crea el estado | `.github/workflows/_terraform-root.yml`, paso `terraform init` del plan (PR #8, `1c71e39`) | El backend `gcs` toma el candado y escribe al inicializarse, y `tf-read` no puede escribir: 403 en 46824239644 (punto 50) |
| `resource_locations` revisa el nombre final de una URL o ruta de región o zona de Compute | `policies/resource_locations.rego` (PR #14, `38d2393`) | El NEG ya creado trae la región como URL y la regla lo rechazaba (`pr.yml` 46965605317, punto 147) |
| Formas reales de Cloud Asset (zona por ID, política de Binary Authorization por número, hijos por `parentFullResourceName`) y reglas para rutas, direcciones y respaldos que crea Google | `scripts/unmanaged-resources.py`, `scripts/unmanaged-allowlist.txt` (PR #15, `6347943`) | La corrida a mano después de Cloud Run dio 103 no administrados (punto 49) |
| Prueba de humo: salida null tomada como ausente, red en el formato que acepta gcloud y `UNKNOWN_IP` después del túnel aceptado | `tests/e2e/connectivity_test.go` (PR #11, `daba141` y `fd30b90`) | Tres causas en el código de la prueba, ninguna en la infraestructura (46933340320, punto 50) |

---

## 3. Cómo cambió el plan

Fuentes: `git log` de `main`, los ADR y `gh run view`. Fechas de los commits (UTC−6).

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
| 2026-12-02, 00:05 | `0-bootstrap` aplicado a mano y grabado; la primera ejecución de `apply.yml` (00:23) falla en `terraform init` del plan de `1-base` | §6 | Ejecución 46824239644; arreglo en el PR #8 (`6ae3c78`, 00:48) |
| 2026-12-02, 01:09 | Este documento; enmienda del ADR 0029 (sin organización no hay política de denegación) | Punto 93 | PR #9 (`9e35322`) |
| 2026-12-02, 10:50 | El plan de `1-base` pasa contra un estado vacío local (arreglo del PR #8); el apply falla con un 400 en la auditoría de `sqladmin.googleapis.com` y un 429 de cuentas creadas por minuto | El servicio de auditoría de Cloud SQL se llama `cloudsql.googleapis.com`; el 429 solo pedía volver a correr | Ejecución 46929070967; PR #10 (`39076b3`, 11:25) |
| 2026-12-02, 11:27 | `1-base` (85 recursos que faltaban), hub (36), spoke de dev (43) y cargas de dev (12) aplicados; la prueba de humo de dev falla y qa y prod se saltan | Tres causas en el código de la prueba, ninguna en la infraestructura | Ejecución 46933340320; PR #11 (`10adc6a`, 12:23) |
| 2026-12-02, 12:33 | **Primera cadena completa en verde:** prueba de humo de dev en verde; spokes y cargas de qa y prod creados (43 y 12 cada uno). El tablero de dev planea un cambio perpetuo | La API devuelve el tablero en otra forma | Ejecución 46941537473; PR #12 (`3b5cd54`, 13:27) |
| 2026-12-02, 14:03 | Cloud Run en dev y prod (imagen `hello:1.0.0` en el repositorio de cada entorno): el apply de dev crea las piezas del balanceador y falla con un 403 al leer la imagen | Quien despliega Cloud Run necesita Artifact Registry Reader sobre el repositorio | Ejecución 46958993442; PR #13 (`671c1ed`, 14:31) |
| 2026-12-02, 14:35 | `1-base` con la lectura de los repositorios (3 recursos); Cloud Run, balanceador externo y Cloud Armor en dev (6 más) y prod (16), en verde | — | Ejecución 46965091280 |
| 2026-12-02 | El plan de `pr.yml` del PR #14 marca un cambio perpetuo del escalado de Cloud Run y un rechazo de `resource_locations`; el plan local con los dominios reemplaza la verificación de disponibilidad borrando primero | La API devuelve `scaling` y la región del NEG como URL; una verificación que usa una alerta no se puede borrar | `pr.yml` 46965605317; PR #14 (`0596203`, 15:05) |
| 2026-12-02, 15:09 | `domain_names` con nombres de sslip.io de las IP reales; certificados `ACTIVE` y respuesta 200 con TLS válido | Sin dominio propio (§1.3) | Ejecución 46971274044 |
| 2026-12-02, 15:25 | Recursos no administrados con las formas reales de Cloud Asset; `drift.yml` sin cambios y con 0 no administrados | La corrida a mano dio 103 no administrados (punto 49) | PR #15 (`679ead0`, 15:23); `drift.yml` 46974125950 |
| 2026-12-02, 15:23 | PR #16 de prueba (dirección en `europe-west1` con `managed_by = "manual"`): Conftest con 3 fallas y `plan-gate` en rojo; se cierra sin integrar | Criterio "el pipeline bloquea un PR" (§4.1) | `pr.yml` 46973830840 |
| 2026-12-02, 16:07 | El dueño decide dejar qa, prod, el hub y `1-base` encendidos hasta el viernes 4 dic y borrar el proyecto ese día (enmienda a D14) | Queda crédito | `plan-cierre.md`, D14 |
| 2026-12-02, 16:09 | `GCP_DISABLED_ENVS=dev` y destroy de dev: 28 recursos destruidos; la búsqueda de huérfanos, en rojo por el respaldo retenido de Cloud SQL | Criterio "`destroy` de dev sin huérfanos" | `destroy.yml` 46981969680 |
| 2026-12-02, 19:13 | Respaldo retenido de dev borrado a mano con el sí del dueño; segundo intento de la búsqueda (19:37), en rojo por la entrada que Cloud Asset no quita | §4.1, §6 | `gcloud sql backups delete`; 46981969680, intento 2 |
| 2026-12-02 | Este documento y los registros de `pendientes-apply.md` al día con el despliegue | — | Rama `verif/2026-12-02` |
| 2026-12-03, 09:06 | `drift.yml` programado en el proyecto nuevo, en rojo. Las raíces no tienen cambios, pero hay 1 recurso no administrado: una verificación de disponibilidad de dev (`monitoring.googleapis.com/UptimeCheckConfig`, `bnt-dev-ops-uptime-web-…`). No se investigó antes de cerrar el proyecto; la anterior de las 05:07 estaba en verde | — | `drift.yml` 47134443857 |
| 2026-12-03, 23:16 | Cierre de la prueba. Primero `GCP_ENABLED=false`. Después, la facturación desvinculada de los dos proyectos (el del 2 dic y el nuevo). Por último, los dos cerrados con `gcloud projects delete`. Antes de cerrar seguían encendidos 14 VM (6 de nodos de GKE), 6 instancias de Cloud SQL, 2 clústeres de GKE, 4 servicios de Cloud Run y 12 túneles de VPN. Los dos quedan en `DELETE_REQUESTED`; se pueden restaurar 30 días, y los buckets quizá solo 7. El repositorio se queda público | Costo en cero, un día antes de lo planeado, por decisión del dueño. Google: "Shutting down a project stops all billing and resource usage" ([delete-restore-projects](https://cloud.google.com/resource-manager/docs/delete-restore-projects)) | `gcloud billing projects unlink`; `gcloud projects delete`; `gcloud projects describe` → `DELETE_REQUESTED`; `gcloud billing projects list` ya no los lista |

---

## 4. Cobertura de la especificación

Estados:

- **Demostrado:** comprobado con evidencia (fecha y comando o ejecución), en GCP o, si el
  requisito es sobre el repositorio, en el repositorio.
- **Demostrado en parte:** una parte comprobada con evidencia; la fila dice qué falta.
- **Diseñado y probado sin GCP:** construido y probado con proveedores simulados, Conftest o
  `selftest.sh`; no se despliega en este proyecto.
- **Diseñado:** construido, sin resultado en GCP: no se desplegó o el 2 dic no se comprobó.
- **Imposible en este proyecto:** lo impide la falta de organización o la prueba gratuita.
- **Hueco:** no tiene lugar hoy (§5). **No construido:** fuera del diseño.

### 4.1 Objetivos medibles y criterios de aceptación

| Requisito (sección de la especificación) | Estado | Dónde |
|---|---|---|
| Plataforma desde cero en menos de 90 minutos con un pipeline (Objetivos medibles) | **Demostrado** (2026-12-03) | Corrida medida y grabada en un proyecto nuevo y vacío, con el código de `main` en `0d83f05`. T0 = 01:18:38, el primer comando de `0-bootstrap` (`terraform plan`), aplicado a mano; dentro del reloj, la migración del estado al bucket, las 5 variables del repositorio, la imagen de VM del MIG (01:19:13) y `hello:1.0.0` en los repositorios de dev y prod (01:27:48). `apply.yml` 47057774144, lanzado a las 01:25:44, en verde a la primera (1-base, hub, dev, qa y prod, con las pruebas de humo): fin a las 02:12:01, **53:23** desde T0. La segunda ejecución con los dominios de sslip.io (47064521034) terminó a las 02:23:41: **1:05:03** desde T0. Certificados `ACTIVE` y HTTPS 200 en dev y prod después. La medición del 2 dic, por partes y con siete PR de arreglo, queda en el §3. Punto 10 |
| Cero recursos creados a mano en producción, comprobado con Cloud Asset Inventory (Objetivos medibles) | Demostrado | `drift.yml` 46974125950 (2026-12-02), con `tf-read`: 438 recursos en Cloud Asset, 266 administrados por Terraform, 91 hijos, 80 permitidos por regla y `NO ADMINISTRADOS: 0`. En el proyecto nuevo, con la DR activa y GKE en prod y en DR, `drift.yml` 47092799901 (2026-12-03, `main` en `d774785`): las ocho raíces con `No changes`; 1646 recursos en Cloud Asset, 307 administrados, 1182 hijos, 148 permitidos por regla y `NO ADMINISTRADOS: 0`. Antes, 47087125439 había dado 8: la subred y Service Directory del endpoint privado que crea GKE (PR #22). Antes del PR #15 la corrida a mano daba 103 (punto 49). Lo que se hizo a mano a propósito (la imagen de prueba, las APIs que habilita Google) está permitido con su motivo en `scripts/unmanaged-allowlist.txt` |
| 99.9 % de disponibilidad, RPO ≤ 15 min y RTO ≤ 4 h (Objetivos medibles); simulacro de DR de Cloud SQL y GKE en `us-east4` (Criterios de aceptación) | **Demostrado en parte** (2026-12-03): simulacro de Cloud SQL y de la aplicación con RTO 18:01 y RPO estimado 0 s; el clúster de GKE de DR creado en `us-east4` por el pipeline. Sin medir: el 99.9 % y una carga de GKE restaurada | Simulacro grabado en el proyecto nuevo, con el [runbook 04](runbooks/04-conmutacion-a-dr.md) (su tabla del final). DR de prod encendida por `apply.yml` (47076977363, después de los PR #20 y #21); réplica con `replica_lag` 0 s; promoción en 46 s; `apply.yml` 47080585140 con `dr_active = true` (prod `7 added, 3 changed, 0 destroyed`, la réplica actualizada en sitio, punto 24); tres HTTP 200 seguidos por HTTPS desde `us-east4` a T+18:01, después de unos 2.5 min de 502 del balanceador mientras cambiaba el backend. Sin vuelta a `us-central1`. GKE, después del simulacro: con `enable_gke` y `dr_active`, `apply.yml` 47083422965 (prod `5 to add`) creó `<prefix>-prod-<app>-gke` en `us-central1` y `<prefix>-prod-<app>-gke-dr` en `us-east4`, los dos `RUNNING` con 3 nodos (`gcloud container clusters list`); la aplicación no tiene carga de GKE que desplegar ni respaldo de Backup for GKE que restaurar (punto 161). El 99.9 % es un objetivo de diseño (ADR 0002 y 0022): un despliegue de días no lo mide |
| CIS sin hallazgos críticos ni altos en SCC (Objetivos medibles y Criterios de aceptación) | Imposible con SCC en este proyecto; **sustituto demostrado** con Prowler | Sin organización no hay SCC (ADR 0029 §7). En su lugar, Prowler 5.53.0 con el marco CIS 3.0 de GCP sobre el proyecto, con las credenciales del dueño: 0 hallazgos críticos y 0 altos en FAIL sin silenciar, también en el proyecto nuevo con DR y GKE encendidos (2026-12-03, grabado: 365 hallazgos, 48 FAIL, 40 silenciados y 8 medios abiertos de GKE); cada FAIL silenciado tiene su fila en el ADR 0027 y su motivo en [`escaneo-cis-prowler.md`](escaneo-cis-prowler.md) §5. checkov en cada PR y [`cumplimiento-cis.md`](cumplimiento-cis.md). Prowler no es SCC: cubre el CIS, no la detección de amenazas |
| Despliegue limpio de las etapas en una organización de prueba, sin pasos manuales fuera de la etapa 0 (Criterios de aceptación) | Demostrado en un proyecto (2026-12-03). Imposible en una organización | En el proyecto nuevo, el 2026-12-03, las etapas 1 a 3 salieron limpias a la primera con una sola ejecución de `apply.yml` (47057774144, en verde, 53:23 desde T0; criterio de los 90 minutos). El 2026-12-02, en el primer proyecto, `0-bootstrap` (§6) y las etapas 1 a 3 solo por `apply.yml`: `1-base`, hub y dev en 46933340320 (`1-base` empezó en 46929070967), qa y prod en 46941537473, Cloud Run y balanceadores en 46965091280; no fue limpio a la primera: siete PR de arreglo (§2, §3). Pasos a mano fuera de la etapa 0, a propósito: red `default`, APIs mínimas e imagen de prueba (runbook 01, guía E.3); la activación de SCC, también prevista a mano, no consta |
| Segundo `plan` sin cambios (Criterios de aceptación) | Demostrado | `terraform plan -detailed-exitcode` dio 0 en `0-bootstrap` el 2026-12-02 (§6) y otra vez el 2026-12-03 en el proyecto nuevo (en cámara, después de migrar el estado). `drift.yml` 46974125950 (2026-12-02) y 47066161826 (2026-12-03, proyecto nuevo): las ocho raíces de las etapas 1 a 3 con `No changes`; en el proyecto nuevo, también `apply.yml` 47069659045 dio `No changes` en siete raíces (la octava cambió solo lo pedido). Hicieron falta dos arreglos de cambios perpetuos (tablero, PR #12; escalado de Cloud Run, PR #14). Puntos 11 y 48 |
| `destroy` de dev sin huérfanos (Criterios de aceptación) | **Demostrado** (2026-12-03) | `destroy.yml` 47052353779 (2026-12-03, proyecto del 2 dic, grabado): destroy de `3-workloads/envs/dev` y búsqueda de huérfanos en verde, con el código del PR #18 (respaldos solo en prod y contraste con la API de Cloud SQL). El primer intento, 46981969680 (2026-12-02), destruyó 28 recursos en 3.7 min, pero su búsqueda salió en rojo por el respaldo que Cloud SQL conservó (`retain_backups_on_delete = true` en todos los entornos antes del PR #18). Puntos 11, 85 y 89. `enable_backup = false` evitó el freno de la bóveda (punto 86) |
| El pipeline bloquea un PR que viola una política (Criterios de aceptación) | Demostrado (la comprobación en rojo) | PR #16 de prueba (rama `fix/prueba-politica`, nunca integrado): una dirección interna en `europe-west1` con `managed_by = "manual"` en `stages/3-workloads/envs/dev`. En `pr.yml` 46973830840 (commit `e2414f9`, 2026-12-02) el plan de dev se hizo y Conftest dio `29 tests, 26 passed, 0 warnings, 3 failures` (`required_labels` dos veces y `resource_locations`), con `plan-gate` en rojo. La primera versión (un bucket público, 46971469381) la frenó antes checkov en las revisiones estáticas. El PR se cerró sin integrar el mismo día. Con `main` sin protección, lo que se demuestra es la comprobación en rojo, no que GitHub impida el merge (decisión D13). 12 reglas en `policies/` |
| Una VM de prod alcanza on-premises por IP privada y resuelve su DNS (Criterios de aceptación) | **Demostrado** (2026-12-03), con on-premises simulado | En el proyecto nuevo, desde una VM del MIG de prod por IAP: `dig dns.onprem.eq2.internal` contra el servidor de metadatos (`169.254.169.254`, Cloud DNS) da `192.168.0.10`, `status: NOERROR` (zona de peering del hub hacia `onprem-sim` y zona de reenvío en `onprem-sim`, PR #19). Dos Connectivity Tests de esa VM a la VM DNS de `onprem-sim`, UDP y TCP 53: `REACHABLE` (grabado; en el proyecto del 2 dic también dieron `REACHABLE` por la VPN). La prueba de humo de dev exige ahora `REACHABLE` en TCP y UDP 53 hacia la VM DNS y pasó en 47057774144. El primer intento del 3 dic dio SERVFAIL: la zona de reenvío del hub no puede apuntar a una VM de otra VPC (destino de tipo 1, documentación de Cloud DNS). Puntos 6, 7, 50, 128 a 130 y 160 |
| Cada módulo con README, ejemplo funcional y al menos una prueba (Criterios de aceptación) | Demostrado en el repositorio | `ls modules/*/README.md`, `ls modules/*/examples/basic/main.tf` y `ls modules/*/tests/*.tftest.hcl`, cada uno con `\| wc -l` → 24 (2026-12-02); `bash scripts/docs.sh --check` → `PASS (33)`. Los ejemplos validan y planean; no se aplicaron |

### 4.2 Alcance y componentes

| Requisito (sección de la especificación) | Estado | Dónde |
|---|---|---|
| Organización, carpetas, proyectos y políticas de organización (Dentro del alcance; Jerarquía de recursos) | Imposible en este proyecto | Pedido del cliente de un solo proyecto (ADR 0029). Las políticas existen como código opcional (`stages/0-bootstrap/org.tf`, `modules/org`); sin organización las cubre Conftest |
| Facturación con presupuesto y alertas (Dentro del alcance; Riesgos) | Demostrado en parte | El presupuesto lo creó `0-bootstrap` el 2026-12-02, con `EXCLUDE_ALL_CREDITS`. Que lleguen los correos no está comprobado |
| IAM por grupos, sin usuarios, mínimo privilegio y WIF (Componentes: identidad) | Demostrado en parte | `0-bootstrap` creó las nueve cuentas, sus roles y WIF el 2026-12-02. Los trabajos `apply` de `common`, `dev`, `qa` y `prod` obtuvieron la cuenta de su raíz por `attribute.deploy` (46933340320 y 46941537473, lanzados con `workflow_dispatch`), y los `plan` y `drift.yml`, `tf-read`. Que un trabajo sin entorno o de otra rama no pueda tomar una cuenta de escritura no se probó (punto 124). `groups = {}` (§2.2); `user:` lo rechaza Conftest |
| Hub-and-spoke con Shared VPC, subredes privadas, Private Google Access, Cloud NAT y flow logs (Componentes: red núcleo) | Demostrado en parte; Shared VPC imposible | VPC por entorno con peering al hub (ADR 0003 y 0029 §6), NAT por spoke (ADR 0004), flow logs al 50 % en dev y qa y al 100 % en prod y el hub (ADR 0027). Hub (36 recursos) y spoke de dev (43) en 46933340320; spokes de qa y prod (43 cada uno) en 46941537473, con los tres peerings del hub. La Connectivity Test de dev a Cloud SQL dio `REACHABLE`. Los flow logs no se revisaron en GCP |
| Firewall jerárquico que niega por defecto, reglas por etiqueta segura (Componentes: seguridad perimetral) | Demostrado en parte; jerárquico imposible | Política de firewall de red por VPC (ADR 0029 §6). Los tres spokes crearon sus llaves de etiqueta segura (`lb_backend`, `iap_ssh`) con padre el proyecto, sus valores y las reglas de su política que las usan (46933340320 y 46941537473; punto 110). Sin VM, que las reglas filtren tráfico por etiqueta no se probó |
| Cloud Armor con OWASP y balanceador HTTPS global con certificado administrado (Componentes: seguridad perimetral y balanceo) | Demostrado en dev y prod | `modules/cloud-armor`, `modules/load-balancer`; cuota de §1.2. Creados en 46958993442 (parte de dev) y 46965091280. Con `domain_names` de sslip.io (46971274044), los dos certificados quedaron `ACTIVE` (§6), `curl https://<nombre>/` dio 200 con TLS válido y `curl http://<IP>/`, un 301 a HTTPS. Que Cloud Armor bloquee una petición OWASP no se probó |
| Balanceador interno para servicios internos (Componentes: balanceo) | Diseñado y probado sin GCP | Apagado por costo (§2.4); ADR 0005 y 0022 |
| Cloud IDS (Componentes: seguridad perimetral) | No construido | Pendientes, §5; backlog M18 |
| Zonas privadas por entorno y reenvío condicional a on-premises (Componentes: DNS) | Demostrado en parte | `stages/2-networks/dns.tf`, zonas de cada spoke; punto 7. El hub y los spokes crearon sus zonas (19, registros de 46933340320 y 46941537473), sus políticas de DNS y el reenvío. Sin VM, ninguna consulta se probó (puntos 7 y 36). Con la VM DNS (2026-12-03), la resolución desde prod falló con el reenvío del hub por la VPN (la VM es un destino de tipo 1 en otra VPC). Con la zona de peering del hub hacia `onprem-sim` y la de reenvío en `onprem-sim` (PR #19), en el proyecto nuevo `dig dns.onprem.eq2.internal` desde una VM del MIG de prod dio `192.168.0.10` con `NOERROR` (§4.1; verificado el 2026-12-03, punto 160). Las zonas privadas de cada entorno no se consultaron |
| HA VPN con dos túneles y BGP; Interconnect opcional (Componentes: conectividad híbrida) | Demostrado en parte, con on-premises simulado | `onprem-sim` y HA VPN entre VPC (ADR 0006); Interconnect solo como interruptor del módulo. En el proyecto nuevo, con la VPN de DR encendida (2026-12-03): 8 túneles en `ESTABLISHED`, 4 en `us-central1` y 4 en `us-east4`, y las sesiones BGP de los 4 routers con VPN en `UP` (`gcloud compute vpn-tunnels list` y `gcloud compute routers get-status`). El hub creó dos gateways de HA VPN (hub y `onprem-sim`), cuatro túneles y cuatro sesiones BGP en `us-central1` (46933340320). La traza de dev a on-premises pasa por un túnel, y como no hay ruta estática hacia on-premises (las únicas son la del VIP restringido y la de salida a Internet), la ruta salió de BGP: inferencia. Comprobado el 2026-12-02: los cuatro túneles en `ESTABLISHED` y las cuatro sesiones BGP en `UP` / `Established` (`gcloud compute vpn-tunnels list` y `gcloud compute routers get-status`; punto 112) |
| MIG con imagen endurecida, Shielded VM, autoescalado y autocuración (Componentes: cómputo virtual) | Demostrado en parte (2026-12-03); la imagen no está endurecida | `modules/compute-mig`; Conftest `shielded_vm`. En el proyecto nuevo, `bnt-prod-app-mig-usc1` y, con la DR activa, `bnt-prod-app-mig-use4`: 2 VM cada uno, con autoescalado (`gcloud compute instance-groups managed list`); el de `us-central1`, estable y con autocuración por verificación de salud con retraso de 300 s (`describe`); una VM del de `us-east4` con Secure Boot, vTPM e integridad en `True`; el backend `mig` del balanceador de prod con 2 VM `HEALTHY` (`get-health`). La imagen `bnt-prod-app-base-v1` es una copia de Debian 12 creada a mano dentro del reloj (§4.1, criterio de los 90 minutos), sin endurecimiento propio |
| GKE privado y regional en prod, Workload Identity y Binary Authorization (Componentes: contenedores) | Demostrado en parte (2026-12-03): el clúster, sin carga | `modules/gke`, ADR 0012 y 0024. Al desplegar exigía `gke-security-groups@<dominio>` (§1.3); desde el PR #18 (`2da03a1`) el grupo es opcional. En el proyecto nuevo, `apply.yml` 47083422965 creó el clúster de prod en `us-central1` y el de DR en `us-east4`, privados, regionales y `RUNNING` con 3 nodos `e2-standard-2` cada uno, sin Google Groups for RBAC y con el grupo de identidades de Workload Identity del proyecto; `drift.yml` 47092799901 sin cambios (punto 161). Sin carga desplegada; el enlace de Workload Identity a la cuenta `workload` sigue apagado (punto 158) y Binary Authorization no se probó con una imagen |
| Cloud Run (Componentes: contenedores) | Demostrado en dev y prod | Detrás del balanceador (ADR 0020). Servicios con `Ready=True` (`gcloud run services list`, 2026-12-02 ~14:52) y la página del servicio por `https://<nombre>/` con 200 (46971274044). La URL `run.app` da 404: entrada solo interna y del balanceador (punto 16). La imagen del repositorio del entorno pasó Binary Authorization (punto 42) |
| Cloud Storage con CMEK, versionado y ciclo de vida; Filestore (Componentes: almacenamiento) | Demostrado en parte; Filestore diseñado y probado sin GCP | Bucket de estado creado por `0-bootstrap` el 2026-12-02; bucket de logs de `1-base` (46929070967) y bucket de la aplicación de cada entorno (46933340320 y 46941537473). Filestore apagado |
| Cloud SQL con HA regional en prod, IP privada y réplica en DR; Memorystore (Componentes: bases de datos) | Demostrado, con la réplica de DR (2026-12-03); Memorystore diseñado y probado sin GCP | `modules/cloud-sql`, Conftest `sql_public_ip`. Tres instancias (dev en 46933340320, qa y prod en 46941537473), prod `REGIONAL`, con `ipv4_enabled = false` en el plan; la Connectivity Test de dev llega a la suya (`REACHABLE`). En el proyecto nuevo, la réplica de prod en `us-east4` se creó con `apply.yml` 47076977363 y se promovió en el simulacro de DR (§4.1, punto 24) |
| KMS con rotación de 90 días; secretos sin texto plano en Terraform (Componentes: llaves y secretos) | Demostrado en parte | Llave del estado creada por `0-bootstrap` el 2026-12-02; llaveros, llaves de entorno y contenedores de secretos de `1-base` en 46929070967 y 46933340320, y los recursos con CMEK que las usan (punto 103); ADR 0015. La rotación está en el código; no se revisó en GCP |
| Perímetro de VPC-SC para prod (Componentes: perímetro de datos) | Imposible en este proyecto | Pide organización y política de acceso; código opcional en `0-bootstrap` (ADR 0029 §1) |
| Sink de auditoría a bucket con retención bloqueada; alertas y dashboards (Componentes: monitoreo y auditoría) | Demostrado en parte | `1-base` creó el sink, el bucket de logs, nueve métricas de log y sus nueve alertas (46929070967 y 46933340320); cada entorno, sus alertas, SLO y tablero. `log_retention_locked` es irreversible y queda a decisión del equipo. Que lleguen los registros al bucket y los correos de las alertas no se revisó |
| Backup and DR con políticas diarias, retención de 30 días y región secundaria (Componentes: respaldo y DR) | Diseñado y probado sin GCP | `modules/backup-dr`; apagado por el gravamen (punto 86) |

### 4.3 Entregable, pipeline, pruebas y documentación

| Requisito (sección de la especificación) | Estado | Dónde |
|---|---|---|
| Módulos reutilizables y raíces por etapa y entorno (Estructura del repositorio) | Demostrado, con desviación | 24 módulos y 9 raíces en cuatro etapas, no seis (ADR 0029) |
| Cada etapa lee la anterior; la etapa 0 una vez a mano, las demás solo desde el pipeline (Orden de despliegue) | Demostrado | `remote_state.tf` de cada raíz; `apply.yml`. `0-bootstrap` a mano; las etapas 1 a 3, solo por `apply.yml` (§3) |
| Backend `gcs` con prefijo por etapa y entorno, versionado, CMEK, acceso uniforme y bloqueo nativo; cada cuenta solo su prefijo (Estado remoto) | Demostrado en parte | Estado de `0-bootstrap` migrado al bucket el 2026-12-02 (§6). Cada cuenta de raíz inicializó, leyó lo que necesita y escribió su prefijo (46933340320 y 46941537473). Que una cuenta no pueda escribir el prefijo de otra no se probó (punto 1, HYPOTHESIS) |
| Versiones fijadas con `.terraform.lock.hcl`, nombres, etiquetas obligatorias, README con terraform-docs, sin secretos, WIF sin llaves JSON (Convenciones obligatorias) | Demostrado en el repositorio | `versions.tf` y lock de cada raíz; Conftest `required_labels`; `bash scripts/docs.sh --check` → `PASS (33)` (2026-12-02); ADR 0001 y 0023 |
| `fmt`, `validate`, `tflint` y checkov en cada PR; Conftest sobre el plan (Flujo del pipeline, pasos 1 y 2) | Demostrado | `pr.yml` en los PR #8 y #10 a #15. Con planes reales, Conftest rechazó el plan de dev de 46965605317 (`resource_locations`, punto 147) y `plan-gate` salió en rojo; en el commit siguiente, 46967947160 en verde. `policy-check.sh` → 138 pruebas y 43 planes de ejemplo con el resultado esperado (README, 24 nov 2026) |
| Plan por etapa y entorno con resumen en el PR y costo con Infracost (paso 3) | Demostrado; Infracost es hueco (§5) | `pr.yml` con `GCP_ENABLED`: un plan por raíz, el trabajo `comentario del plan` y `plan-gate` (46965605317) |
| Merge a `main` aplica dev; qa después de dev; prod con dos revisores (pasos 4 y 5) | Demostrado en parte; los revisores son hueco (§5) | `apply.yml`: dev, prueba de humo de dev, qa y prod en cadena (46941537473); con la prueba de humo en rojo, qa y prod se saltaron (46933340320). Las ejecuciones se lanzaron con `workflow_dispatch`; en las de `push` de los merges del día solo corrió `GCP habilitado` y las raíces se saltaron, con `GCP_ENABLED` en `false` (por ejemplo, 46940917549; §6) |
| Drift diario (paso 6) | Demostrado | `drift.yml` 46974125950, lanzado a mano el 2026-12-02: ocho raíces sin cambios, sin incidencias y 0 recursos no administrados. La corrida programada no se revisó |
| Ramas protegidas y CODEOWNERS por etapa (Gobierno) | Hueco (§5) | `.github/CODEOWNERS` con marcadores |
| Una cuenta por etapa con mínimo privilegio, por WIF (Gobierno) | Demostrado en parte | Nueve cuentas creadas por `0-bootstrap`; cada raíz aplicó con la suya (fila de IAM de §4.2). El mínimo privilegio solo se probó en lo que despliega el escenario B (punto 97) |
| Versionado semántico de módulos con etiquetas Git (Gobierno) | Hueco (§5) | Módulos por ruta relativa (ADR 0013) |
| ADR en `docs/adr/` (Gobierno) | Demostrado | 29 ADR con su índice ([`adr/README.md`](adr/README.md)) |
| Integración nocturna y extremo a extremo con Terratest (Estrategia de pruebas) | Hueco (§5); la organización de prueba es imposible | `tests/`; la prueba de humo de dev corre en `apply.yml` y pasó en 46941537473, 46965091280 y 46971274044 |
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
- **`0-bootstrap`:** plan de ensayo el 2026-12-01 a las 23:13 (193 por crear, 0 cambios, 0
  destrucciones); aplicado a mano el 2026-12-02, de 00:05 a 00:11 aproximadamente (hora local),
  y grabado. Su estado quedó en
  `gs://bnt-bootstrap-ops-tfstate-eq2/0-bootstrap/default.tfstate`, y después de migrarlo
  `terraform plan -detailed-exitcode` salió con 0.
- **APIs:** el 2026-12-02, después del apply, `gcloud services list --enabled` lista 61 APIs,
  todas declaradas en `0-bootstrap` o permitidas con motivo en `scripts/unmanaged-allowlist.txt`
  (commit `262ee5c`, PR #7).
- **Primera ejecución de `apply.yml`** (46824239644, 2026-12-02, 00:23): falló en `terraform
  init` del trabajo `plan` de `1-base`. Con una raíz que todavía no tiene estado, el backend `gcs`
  toma el candado y escribe un estado vacío al inicializarse aunque el plan lleve `-lock=false`
  (código de Terraform 1.16.5, `internal/backend/remote-state/gcs/backend_state.go:113-121`), y
  la cuenta de lectura `tf-read` no puede escribir en el bucket. El arreglo es el PR #8
  (`6ae3c78`): en la ejecución siguiente, 46929070967, el plan de `1-base` pasó en 26 s con el
  aviso de que planeaba contra un estado vacío local.
- **`1-base`:** en 46929070967 la huella del plan de `tf-read` y la del apply con `tf-base`
  coincidieron (`Plan: 203 to add`, Conftest con 29 de 29 pruebas); el apply falló con el 400 de
  la auditoría de `sqladmin.googleapis.com` y el 429 de cuentas de servicio por minuto, y dejó en
  el estado lo creado. Con el PR #10, 46933340320 agregó los 85 recursos que faltaban
  (`Apply complete! Resources: 85 added`).
- **Hub, spokes y cargas sin cómputo:** 46933340320 aplicó el hub (36 recursos), el spoke de dev
  (43) y las cargas de dev (12), cada uno con "Huella igual a la revisada"; 46941537473 (22.8
  min, la primera cadena completa en verde) aplicó los spokes de qa y prod (43 cada uno) y sus
  cargas (12 cada una). Las tres instancias de Cloud SQL tardaron unos 5 min cada una
  (`Creation complete after 4m57s` y `4m58s`).
- **Prueba de humo de dev:** falló en 46933340320 por tres causas en el código de la prueba
  (punto 50) y pasó en 46941537473, 46965091280 y 46971274044, con `tf-read`: dev → Cloud SQL
  `REACHABLE` y dev → on-premises con un túnel de VPN en la traza.
- **Cloud Run, balanceador y Cloud Armor:** 46958993442 falló con un 403 al leer la imagen
  (punto 42); con el PR #13, 46965091280 (14.2 min) creó en dev lo que faltaba (6 recursos) y en
  prod todo (16). A las ~14:52, `gcloud run services list` dio `Ready=True` en los dos
  servicios, la URL `run.app` respondió 404 y `curl http://<IP>/` un 301 a HTTPS.
- **Certificados:** con `domain_names` de sslip.io (46971274044, 8.8 min; la verificación de
  disponibilidad nueva se creó antes de borrar la anterior, punto 153), `gcloud compute
  ssl-certificates list` dio `ACTIVE` en dev a las 15:20 y en los dos a las ~15:27; `curl
  https://<nombre>/` dio 200 con `ssl_verify_result` 0 y la página del servicio de Cloud Run.
- **Deriva y recursos no administrados:** `drift.yml` 46974125950 (2026-12-02, 15:25, 51 s), con
  `tf-read`: las ocho raíces de las etapas 1 a 3 con `No changes. Your infrastructure matches the
  configuration.`, ninguna incidencia de deriva abierta, y en Cloud Asset 438 recursos, 266
  administrados, 91 hijos, 80 permitidos y `NO ADMINISTRADOS: 0`; el listado trae el proyecto
  mismo (punto 118).
- **Ejecuciones de `push`:** los merges de los PR #8 a #15 dispararon `apply.yml` por `push`
  (por ejemplo 46933239651, 46940917549 y 46973889411), con las raíces saltadas: solo corrió el
  trabajo `GCP habilitado`, porque `GCP_ENABLED` valía `false` al integrar (aviso `GCP_ENABLED no
  es "true"` en las ocho, de 46827523037 a 46973889411; `gh run view <id> --log`).
- **Destroy de dev:** `destroy.yml` 46981969680 (2026-12-02, 16:09 hora local; `entorno=dev`,
  `incluir_red=false`), después de `GCP_DISABLED_ENVS=dev`. `plan -destroy` con `Plan: 0 to add, 0
  to change, 28 to destroy.` y sin bloqueos de `destroy-plan-check.py` (`deletion_protection` ya
  estaba en `false` en el estado de dev); `Apply complete! Resources: 0 added, 0 changed, 28
  destroyed.` de 22:10:00 a 22:13:44 UTC (la instancia de Cloud SQL tardó 1m53s; el bucket, sin
  objetos, se borró sin `force_destroy`, punto 89). La búsqueda de huérfanos listó tres veces
  (300 s entre una y otra): 46 esperados (el spoke de dev, sus zonas de DNS, las cuentas de
  ejecución y el contenedor del secreto, que conservan `2-networks` y `1-base`) y 1 huérfano, el
  `BackupRun` de la instancia de dev. `gcloud sql backups list` mostró por qué: un respaldo
  `AUTOMATED` de dev con `INSTANCE_DELETION_TIME` 22:11:47 UTC, retenido por
  `retain_backups_on_delete = true` (`modules/cloud-sql/main.tf:83` en el código de ese día; el
  PR #18 lo deja solo en prod, punto 85). Con el sí del dueño se borró
  (`gcloud sql backups delete`, 01:13 UTC del 3 dic); la entrada `Backup` de Cloud Asset
  desapareció en menos de un minuto, pero la de `BackupRun` siguió (sin `updateTime`; las de qa y
  prod tampoco se actualizan), y el segundo intento de la búsqueda (`gh run rerun --failed`, de
  01:37 a 01:48 UTC) volvió a salir en rojo solo por ella. Cuándo la quita Cloud Asset es
  HYPOTHESIS; el trabajo se puede volver a correr solo.
