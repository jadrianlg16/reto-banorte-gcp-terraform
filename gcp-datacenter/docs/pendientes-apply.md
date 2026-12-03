# Pendientes del primer apply

Todo lo que este repositorio no puede comprobar sin GCP. Desde el 2026-12-02 la landing zone está
aplicada en el proyecto real, sin organización y en prueba gratuita: `0-bootstrap` a mano (00:05
a 00:11) y las etapas 1 a 3 con `apply.yml` (primera cadena completa en verde: ejecución
46941537473; Cloud Run y balanceadores en dev y prod: 46965091280 y 46971274044; `drift.yml` sin
cambios: 46974125950). El resumen, con los intentos y los arreglos, está en
[`despliegue-prueba-gratuita.md`](despliegue-prueba-gratuita.md). Una entrada sigue siendo una
expectativa de diseño hasta que tenga su registro. Cuando una entrada
se verifique, se marca con la fecha, el comando y el resultado ("Verificado el AAAA-MM-DD con
`<comando>`: <resultado>" o "Falló el ..."); cuando falle, se corrige el código y se actualiza el
ADR que corresponda. "Verificado en parte" dice qué quedó comprobado y qué no.

Diseño que describe esta lista: un solo proyecto de GCP (ADR 0029), con las etapas
`0-bootstrap` (manual), `1-base`, `2-networks` (hub y spokes `envs/<env>`) y
`3-workloads/envs/<env>`. El diseño anterior, de varios proyectos, vive en la rama
`archivo/multiproyecto`, con el texto anterior de los puntos marcados como obsoletos.

Formato de cada entrada: **qué** se verifica, **dónde** está en el código y **si falla**, qué
hacer (lo que dice el código o su README; lo que es propuesta de esta lista se marca así).

Contenido:

1. [Lista inicial del contrato (§12)](#1-lista-inicial-del-contrato-12), puntos 1 a 12.
2. [Agregados por los ADR](#2-agregados-por-los-adr), puntos 13 a 18.
3. [Otros pendientes detectados al documentar](#3-otros-pendientes-detectados-al-documentar),
   puntos 19 a 30; y
   [3.5 Agregados por la ronda de correcciones del 21 nov 2026](#35-agregados-por-la-ronda-de-correcciones-del-21-nov-2026),
   puntos 31 a 54; y
   [3.6 Agregados por la revisión del 23 nov 2026](#36-agregados-por-la-revisión-del-23-nov-2026),
   punto 55; y
   [3.7 Agregados por los controles del CIS del 23 nov 2026](#37-agregados-por-los-controles-del-cis-del-23-nov-2026),
   puntos 56 a 62; y
   [3.8 Apagado fuera de horario (ADR 0028)](#38-apagado-fuera-de-horario-adr-0028),
   puntos 70 a 81; y
   [3.9 Agregados por el flujo de destroy](#39-agregados-por-el-flujo-de-destroy),
   puntos 85 a 89; y
   [3.10 Agregados por el rediseño a un solo proyecto (24 nov 2026)](#310-agregados-por-el-rediseño-a-un-solo-proyecto-24-nov-2026),
   puntos 90 a 122; y
   [3.11 Agregados por los arreglos de R2 (24 nov 2026)](#311-agregados-por-los-arreglos-de-r2-24-nov-2026),
   puntos 123 a 151; y
   [3.12 Agregados por la re-revisión de seguridad (24 nov 2026)](#312-agregados-por-la-re-revisión-de-seguridad-24-nov-2026),
   puntos 152 a 159; y
   [3.13 Agregados el 3 dic 2026 (PR #18, prueba de DNS y PR #20)](#313-agregados-el-3-dic-2026-pr-18-prueba-de-dns-y-pr-20),
   puntos 160 a 162.
4. [Marcadores `VERIFICAR-EN-APPLY` del código](#4-marcadores-verificar-en-apply-del-código),
   por etapa y módulo.
5. [Alcance no cubierto y limitaciones conocidas](#5-alcance-no-cubierto-y-limitaciones-conocidas).

Los ADR, runbooks y README citan estos puntos por número ("punto 11"): no se renumeran. Un
punto que se corrige en el código sin necesitar GCP no se borra: queda con la marca
**Resuelto en el código** y la fecha, para que las referencias sigan apuntando a algo. Resuelto
en el código no es verificado: lo que el cambio deja por comprobar en GCP pasa a un punto
nuevo. Un punto que el rediseño a un solo proyecto deja sin objeto tampoco se borra: queda con
la marca **Obsoleto por el ADR 0029 (un solo proyecto)** y el motivo, y lo que todavía haya que
comprobar pasa a otro punto.

Conteo al 24 nov 2026 (código de `a3d1f62`, rama `r3/cierre`), desde `gcp-datacenter/` (cada
punto empieza con `**<número>. `):

```bash
grep -cE '^\*\*[0-9]+\. ' docs/pendientes-apply.md                                    # 149 puntos
grep -E '^\*\*[0-9]+\. ' docs/pendientes-apply.md | grep -c 'Obsoleto por el ADR 0029'  # 15 obsoletos
grep -E '^\*\*[0-9]+\. ' docs/pendientes-apply.md | grep -c 'Resuelto en el código'     # 10 resueltos en el código
grep -E '^\*\*[0-9]+\. ' docs/pendientes-apply.md \
  | grep -vc -e 'Obsoleto por el ADR 0029' -e 'Resuelto en el código'                   # 124 abiertos
```

Revisado el 2026-12-03 sobre `2da03a1` (PR #18) con los mismos `grep`, después de agregar la
§3.13: 151 puntos, 15 obsoletos, 10 resueltos en el código y 126 abiertos. Revisado otra vez el
2026-12-03 sobre `ae2a286` (PR #20), con los puntos 160, 163 y 164: 154 puntos, 15 obsoletos,
10 resueltos en el código y 129 abiertos.

Los marcadores del código se cuentan en la §4.

---

## 1. Lista inicial del contrato (§12)

**1. Listado del backend `gcs` con IAM condicionado por prefijo.**
Qué: que `terraform init`, `plan` y `apply` de cada raíz funcionen con `objectAdmin` sobre su
prefijo y `objectViewer` sobre los prefijos que lee, con la cláusula
`resource.type == "storage.googleapis.com/Bucket"` que permite listar. Las ocho cuentas de raíz
escriben un prefijo cada una (`1-base`, `2-networks/hub`, `2-networks/<env>` y
`3-workloads/<env>`); la de lectura `tf-read` lee todo el bucket sin condición (punto 122).
Dónde: `stages/0-bootstrap/service_accounts.tf:339` (`local.stage_roots` y las expresiones de
estado); ADR 0010; ADR 0029 §3; contrato §6.2.
Si falla: pasar a managed folders de Cloud Storage con IAM propio por prefijo; plan B, un bucket
por etapa (ADR 0010).
Verificado en parte el 2026-12-02 con `apply.yml` (46933340320 y 46941537473): las ocho cuentas
de raíz inicializaron el backend, leyeron los estados que necesitan (`remote_state.tf`) y
escribieron su prefijo; los ocho trabajos `apply` terminaron en verde. `tf-read` leyó todo el
bucket en los `plan` y en `drift.yml` (46974125950). Que una cuenta no pueda escribir el prefijo
de otra no se probó (HYPOTHESIS).

**2. Activación de Security Command Center.**
Qué: el proveedor 6.x no tiene recurso para activar SCC; se activa a mano en el proyecto. Que
se pueda activar en un proyecto sin organización es HYPOTHESIS (ADR 0029 §7). Verificar que,
activado y con `enable_scc_notification = true` (por defecto `false`), `1-base` cree la
notificación de proyecto `<prefix>-common-ops-scc-findings` y que la cuenta de SCC pueda
publicar en el tema.
Dónde: `stages/1-base/main.tf:203` (notificación) y `:194` (tema con `enforce_in_transit`,
punto 34); runbook [01](runbooks/01-arranque-etapa-0.md), paso de SCC.
Si falla: con `enable_scc_notification = false`, `1-base` no crea el tema ni la notificación y
la activación queda como paso manual del runbook 01. Si la notificación falla con SCC activo,
revisar el IAM del tema `scc_findings` (propuesta).

**3. `gcp.resourceLocations` frente a la doble región y los recursos globales.**
Qué: solo con organización (`org_id` en `0-bootstrap`): que los grupos `in:<región>-locations`
más `additional_allowed_locations` admitan los llaveros de la multirregión `us`, el bucket de
doble región, el balanceador global, las zonas DNS y demás recursos globales. Sin organización
la política no existe y no hay nada que verificar. Desde el 24 nov 2026 la política la aplica la
persona de la etapa 0 (punto 125).
Dónde: `modules/org/main.tf:22`, `modules/storage/main.tf:89`, `stages/0-bootstrap/org.tf:12`
(variable `additional_allowed_locations` de `0-bootstrap`).
Si falla: agregar la ubicación que falte a `additional_allowed_locations` de `0-bootstrap`
(propuesta), que la persona vuelva a aplicar la etapa 0 y repetir el apply de la raíz que falló.

**4. CMEK de `security` desde prod con el perímetro forzado.** Obsoleto por el ADR 0029 (un solo proyecto).
Ya no hay proyecto de llaves aparte: las llaves de cada entorno están en el mismo proyecto que
sus recursos (`stages/1-base/kms.tf`) y el perímetro opcional rodea el proyecto entero y nunca
se fuerza en el código (punto 5).

**5. Regla de entrada del perímetro para las cuentas del pipeline.**
Qué: solo con organización y política de acceso (`access_policy_id`): que el perímetro opcional
de VPC-SC alrededor del proyecto, siempre en dry-run (`enforced = false` en el código), registre
violaciones sin bloquear y que la regla de entrada de las nueve cuentas del pipeline quede en
él. Desde el 24 nov 2026 lo crea la persona de la etapa 0, no una cuenta del pipeline (punto
126; el 101 quedó resuelto en el código).
Dónde: `modules/vpc-sc/main.tf:140`; `stages/0-bootstrap/org.tf:34`; ADR 0029 §1.
Si falla: el perímetro en dry-run no bloquea nada; leer las violaciones registradas y ajustar la
regla. Forzarlo no está construido.

**6. Propagación de rutas.**
Qué: que las rutas aprendidas por BGP en el hub lleguen a los spokes por el peering (el hub
exporta rutas personalizadas, el spoke las importa) y que on-premises reciba y alcance los /16
de los spokes.
Dónde: `modules/network-spoke/main.tf:186`; anuncios en `stages/2-networks/vpn.tf` (las dos
VPN: punto 37); ADR 0003.
Si falla: revisar `bgp_advertised_ranges` (salida del hub) y la exportación del peering
`hub_to_spoke` (propuesta).
Verificado en parte el 2026-12-02 con la prueba de humo de `apply.yml` (46933340320 y
46941537473): la Connectivity Test de dev a `onprem-sim` llega a un túnel de la VPN del hub
(`ARRIVE_AT_VPN_TUNNEL`, y después `UNKNOWN_IP` porque no hay VM en el destino; punto 50). Las
únicas rutas estáticas que crearon el hub y los spokes son la del VIP restringido y la de salida
a Internet (`google_compute_route` en los registros de los apply), así que la ruta hacia
on-premises que vio la traza llegó por BGP y por el peering: inferencia, no se leyeron las rutas.
Que on-premises reciba y alcance los /16 de los spokes no se probó.

**7. Reenvío de DNS.**
Qué: que on-premises reciba el anuncio de `35.199.192.0/19` y responda a las consultas que el
hub le reenvía para `onprem_dns_domain`; y que on-premises resuelva las zonas de GCP por las IP
de `dns_inbound_forwarder_ips`.
Dónde: `stages/2-networks/dns.tf:22`, `modules/dns/main.tf:92`.
Si falla: en modo simulado ya hay camino: la política de firewall de red de `onprem-sim` admite
el DNS que llega desde `35.199.192.0/19` (`stages/2-networks/firewall.tf:42`), y desde el 24 nov
2026 la VM DNS con la IP de `onprem_dns_servers` es código opcional (`onprem_dns_vm = true`,
`stages/2-networks/onprem_dns.tf`; puntos 36 y 129). Con la VM DNS, el hub ya no reenvía por
la VPN: usa una zona de peering hacia `onprem-sim` (punto 160). Con on-premises real, revisar el
anuncio y el firewall del lado on-premises (propuesta). El DNS entrante en la VPC hub es el
punto 112.

**8. Rango del plano de control de GKE.**
Qué: si el clúster se crea con Private Service Connect, `gke_master` (`10.X.38.0/28`) queda
reservado sin uso.
Dónde: `modules/gke/main.tf:47`.
Si falla: no es una falla; anotar que el rango queda libre y quitar la regla
`allow-gke-control-plane` del spoke si sobra (propuesta).

**9. Cuotas.**
Qué: CPU, direcciones IP, redes, peerings por red, routers, clústeres, instancias de Cloud SQL y
demás cuotas de las dos regiones, que ahora comparten en el mismo proyecto los tres entornos, el
hub y `onprem-sim` (ADR 0029 §10), frente a todo desplegado (prod completo más dev y qa). La
documentación no da los valores por defecto. Las pruebas de integración de Terratest corren en
otro proyecto (punto 119).
Dónde: `stages/3-workloads/envs/*/terraform.tfvars.example`; ADR 0029 §10; la guía del
colaborador pide revisarlas antes de `0-bootstrap`.
Si falla: pedir aumento de cuota antes del apply de prod; mientras tanto, dev y qa en modo
mínimo (propuesta).

Verificado el 2026-12-01 con `gcloud compute project-info describe` y `gcloud compute regions describe us-central1` / `us-east4` (`--flatten=quotas`), recién habilitada Compute Engine en un proyecto nuevo sin organización: `NETWORKS` 5 (en uso 1, la red `default`); `CPUS_ALL_REGIONS` 32; `IN_USE_ADDRESSES` y `STATIC_ADDRESSES` 8 globales y 8 por región; `FORWARDING_RULES` 15; `URL_MAPS`, `TARGET_HTTPS_PROXIES`, `SSL_CERTIFICATES` y `SECURITY_POLICIES` 10; `BACKEND_SERVICES` 50; `GPUS_ALL_REGIONS` 0; en cada región, `CPUS` 200, `E2_CPUS` 24, `INSTANCES` 24 y `SSD_TOTAL_GB` 500. Las cinco VPC del diseño solo caben si se borra `default` (5 de 5, sin margen). Esa salida no trae peerings por red, routers, túneles de VPN ni instancias de Cloud SQL: falta revisarlos en la consola y decidir si se pide aumento de `NETWORKS` e `IN_USE_ADDRESSES`.

Verificado el 2026-12-01 con `gcloud compute networks list`, `firewall-rules list`, `routes list` y `project-info describe` después del runbook 01, paso 3: la red `default` apareció al habilitar Compute Engine (se cierra el HYPOTHESIS del paso) con cuatro reglas (`default-allow-icmp`, `-ssh` y `-rdp` desde `0.0.0.0/0`, e `-internal`); borradas las reglas y la red, quedan 0 redes, 0 reglas y 0 rutas, y `NETWORKS` en uso 0 de 5. Con la cuenta de facturación en prueba gratuita no se pueden pedir aumentos de cuota, así que las cinco VPC del diseño (hub, `onprem-sim` y tres spokes) usan el límite entero.

Verificado el 2026-12-01 con `gcloud compute project-info describe --flatten=quotas`: `ROUTERS` 10, `VPN_TUNNELS` 10, `VPN_GATEWAYS` 5, `EXTERNAL_VPN_GATEWAYS` 5, `NETWORK_FIREWALL_POLICIES` 10, `SUBNETWORKS` 100, `TARGET_HTTP_PROXIES` 10, `SECURITY_POLICY_RULES` 100 y **`SECURITY_POLICY_CEVAL_RULES` 20**. Cada política de Cloud Armor lleva 10 reglas con expresión (9 OWASP de `modules/cloud-armor/variables.tf:57-65` más `cve-canary`, `main.tf:44-52`), así que en prueba gratuita caben dos entornos con balanceador, no tres (`docs/plan-cierre.md`, sección 1.1). Sin leer todavía: instancias de Cloud SQL y peerings por red.

Verificado el 2026-12-02 con `apply.yml` (46929070967 a 46971274044): el escenario B cupo en las cuotas por defecto. Se crearon sin error de cuota ni de la prueba gratuita las tres instancias de Cloud SQL (prod `REGIONAL`, dev y qa `ZONAL`, según el plan; 46933340320 y 46941537473), los tres peerings del hub (dos lados por spoke), dos gateways de HA VPN con cuatro túneles, y las dos políticas de Cloud Armor con 10 reglas con expresión cada una, 20 de 20 (dev en 46958993442, prod en 46965091280). El cambio de dominio (46971274044) tuvo dos certificados por balanceador mientras se reemplazaban. La única cuota que se alcanzó no estaba en la lista: `Error 429 ... Service accounts created per minute per project` al crear 12 cuentas de ejecución en el mismo apply de `1-base` (46929070967, punto 28); bastó volver a correr el flujo. El uso de cada cuota después del despliegue no se leyó.

**10. Tiempo del despliegue 0 → 3.**
Qué: duración total frente al objetivo de 90 minutos.
Dónde: `apply.yml` (`1-base`, el hub y, por entorno, el spoke y `3-workloads`) más la etapa 0
manual; la prueba de extremo a extremo lo mide (`tests/README.md`, `TEST_E2E_ENFORCE_DURATION`).
Si falla: medir por raíz y documentar cuál domina (propuesta).
Medido el 2026-12-02, sin una corrida única de 0 a 3 (`createdAt` y `updatedAt` de `gh run
view`): `0-bootstrap` unos 6 min (a mano); `apply.yml` 46824239644 25 s (falla), 46929070967 3.6
min (falla), 46933340320 17.7 min (falla en la prueba de humo) y 46941537473 22.8 min, la
primera cadena completa en verde, con `1-base`, el hub y dev ya aplicados. Cloud Run y
balanceadores: 46958993442 4.0 min (falla), 46965091280 14.2 min y 46971274044 8.8 min. Los
trabajos que crearon cada raíz por primera vez (plan y apply de 46933340320 y 46941537473, con
la prueba de humo en verde) suman 34.1 min, sin la corrida parcial de `1-base` ni las esperas
entre trabajos. Dominan los apply de `3-workloads`: 322 a 325 s cada uno, casi todo Cloud SQL
(`Creation complete after 4m57s` y `4m58s`). Que una corrida desde cero quepa en 90 min era
HYPOTHESIS hasta la corrida del 3 dic.
Verificado el 2026-12-03 con una corrida grabada en un proyecto nuevo y vacío (código de `main`
en `0d83f05`): T0 = 01:18:38, el primer `terraform plan` de `0-bootstrap` (a mano); dentro del
reloj, la migración del estado, las 5 variables del repositorio, la imagen de VM del MIG y
`hello:1.0.0` en los repositorios de dev y prod; una sola ejecución de `apply.yml` (1-base, hub,
dev, qa y prod, con las pruebas de humo), en verde a la primera, terminó a las 02:12:01:
**53:23** desde T0. Con la segunda ejecución, la de los dominios, 1:05:03. Detalle y
ejecuciones en [`despliegue-prueba-gratuita.md`](despliegue-prueba-gratuita.md) §4.1. Los
tiempos por raíz de esa corrida no están registrados.

**11. Segundo `plan` sin cambios y `destroy` de dev sin huérfanos.**
Qué: `terraform plan -detailed-exitcode` sale con 0 en todas las raíces después del primer
apply; el destroy de dev borra `3-workloads/envs/dev` y, con la entrada `incluir_red`, después
`2-networks/envs/dev`, sin dejar recursos del entorno. En el proyecto único no se borra ningún
proyecto, y lo del entorno que vive en `1-base` (llaves, repositorios y contenedores de
secretos) se queda a propósito (ADR 0029 §8).
**Destroy construido en el código** (sin correr): `.github/workflows/destroy.yml` lo hace con la
cuenta de cada raíz, el mismo plan, huella y aprobación que `apply.yml`, y termina buscando
huérfanos en el proyecto con Cloud Asset Inventory (`--scope=projects/<ID>`, por la etiqueta
`env` o el prefijo `<prefix>-<env>-`; [`pipeline.md`](pipeline.md) §1.5). Lo que queda por
comprobar en GCP está en los puntos 85, 86, 87, 89 y 118.
Dónde: todas las raíces; marcadores de `modules/gke/main.tf:161`, `modules/backup-dr/main.tf:21`,
`modules/network-spoke/main.tf:160`; `.github/workflows/destroy.yml`,
`scripts/destroy-guard.sh`, `scripts/destroy-plan-check.py`, `scripts/destroy-orphans.py`.
Si falla: cada diferencia perpetua se corrige en el módulo (no con `ignore_changes` a ciegas);
para el destroy, antes de lanzarlo, `deletion_protection = false` en `3-workloads/envs/<env>`
(en `GCP_TFVARS_JSON`) y un `apply.yml` para que llegue al estado (si no,
`destroy-plan-check.py` detiene la raíz antes de borrar); para lo que bloquea GCP, puntos 86, 87
y 89.
Verificado en parte el 2026-12-02: el segundo plan sin cambios, con `drift.yml` (46974125950,
`tf-read`), que dio `No changes. Your infrastructure matches the configuration.` en las ocho
raíces de las etapas 1 a 3 y no abrió incidencias de deriva; y en `0-bootstrap`, con `terraform
plan -detailed-exitcode` = 0 después de migrar el estado. Hicieron falta dos arreglos de cambios
perpetuos (punto 48).
Falló el 2026-12-02 con `destroy.yml` (46981969680, `incluir_red = false`) en lo de "sin
huérfanos": `3-workloads/envs/dev` se destruyó entero (`Apply complete! Resources: 0 added, 0
changed, 28 destroyed.`), pero la búsqueda de huérfanos encontró un respaldo de Cloud SQL que la
instancia conservó al borrarse (`retain_backups_on_delete = true`, punto 85). Borrado a mano el
respaldo, el segundo intento siguió en rojo por la entrada que Cloud Asset no quita. El spoke
(`incluir_red`) no se destruyó: punto 87.
Arreglo integrado a `main` con el PR #18 (`2da03a1`), sin aplicar: solo prod conserva respaldos
al borrar la instancia, y `destroy-orphans.py` contrasta los respaldos de Cloud SQL con la API
antes de llamarlos huérfanos (punto 85).
Verificado el 2026-12-03 con `destroy.yml` (ejecución 47052353779, dev recreado con el código del PR #18 en la 47047810616): todos los trabajos en verde, también la búsqueda de huérfanos. En el intento 1 Cloud Asset todavía listaba la instancia de Cloud SQL de dev; en el intento 2 solo quedaban dos `BackupRun` que la API de Cloud SQL ya no lista, marcados `ATRASADO` sin hacer fallar el trabajo. `gcloud sql backups list` después del destroy: ningún respaldo de dev (solo qa y prod).

**12. Protección de rama, comprobaciones obligatorias y revisores de `common` y `prod`.**
Qué: que el plan de GitHub del equipo permita proteger `main` con las comprobaciones
obligatorias de `pr.yml` (incluida `plan-gate`) y revisores obligatorios en los entornos
`common` y `prod`; que la configuración se haga de verdad; y que existan los cuatro entornos de
GitHub con esos nombres exactos (`common`, `dev`, `qa` y `prod`): las cuentas de `1-base` y del
hub solo aceptan tokens del entorno `common`, y las de cada entorno solo del suyo
(`attribute.deploy`, que además exige `main` y un flujo de `.github/workflows/` de este
repositorio; ADR 0029 §3, punto 123), así que sin el entorno el trabajo `apply` no obtiene
credenciales. Nada de esto está en el repositorio: hasta que una persona lo configure, ni
`plan-gate` ni los entornos bloquean nada. Las ramas de despliegue de los entornos son el punto
121.
Dónde: lista de lo que se configura en GitHub en [`pipeline.md`](pipeline.md) (variables,
entornos, protección de rama, nombres exactos de las comprobaciones, revisores y plan de
GitHub); ADR 0025; ADR 0029 §3.
Si falla: sin revisores obligatorios, `common` y `prod` se aplicarían sin aprobación; no encender
`GCP_ENABLED` hasta resolverlo (propuesta).

---

## 2. Agregados por los ADR

Los ADR proponen estas entradas porque no tenían una propia en §12.

**13. Migración del estado local de la etapa 0 (ADR 0008).**
Qué: que `terraform init -migrate-state` copie el estado local al bucket y que el agente de Cloud
Storage del proyecto tenga `cryptoKeyEncrypterDecrypter` sobre la llave `state` antes de crear
el bucket. El agente se consulta con el ID del proyecto, que ya existe
(`stages/0-bootstrap/main.tf:190`).
Dónde: `stages/0-bootstrap/main.tf:266`; runbook [01](runbooks/01-arranque-etapa-0.md).
Si falla: el permiso puede tardar en propagarse: repetir el apply (lo dice el código). La
migración se repite mientras exista el `terraform.tfstate` local.
Verificado el 2026-12-02 con `gcloud storage ls gs://<bucket>/0-bootstrap/` y `terraform plan
-detailed-exitcode` contra el backend `gcs` (~00:13 hora local): el estado migrado está en
`0-bootstrap/default.tfstate` (264792 bytes) y el plan salió con 0. El bucket, con su llave, lo
creó el apply de 00:05 a 00:11.

**14. Banderas y roles condicionados de Cloud SQL (ADR 0015).**
Qué: que la API acepte `cloudsql.iam_authentication`, `pgaudit.log` con varias clases y los
roles `cloudsql.client`/`cloudsql.instanceUser` condicionados, y que se entre con un token de
IAM. Desde el 24 nov 2026 esos roles los da `1-base` a `workload`, `run` y `mig`, limitados a
las instancias del entorno (punto 133); `3-workloads` pasa `grant_iam_login_roles = false` al
módulo y `tf-wl-<env>` ya no tiene `projectIamAdmin`. Ver también punto 132.
Dónde: `modules/cloud-sql/main.tf:19` y `:429` (la condición por instancia del módulo, que ya no
se usa desde las raíces); `stages/1-base/runtime_accounts.tf:133`;
`stages/3-workloads/envs/*/data.tf:36`.
Si falla: separar las clases de `pgaudit.log` o quitar la condición de los roles (propuesta).
Verificado en parte el 2026-12-02 con `apply.yml`: las tres instancias se crearon con las
banderas del módulo, `cloudsql.iam_authentication` y `pgaudit.log` incluidas (dev en
46933340320, qa y prod en 46941537473), y `tf-wl-dev` y `tf-wl-prod` crearon el usuario IAM de la
cuenta `run` (46958993442 y 46965091280). Entrar con un token de IAM no se probó.

**15. CMEK y bloqueo del bucket de logs (ADR 0018).**
Qué: permiso del agente de Cloud Storage del proyecto sobre la llave `logs` (llavero común de
`1-base`) antes de crear el bucket, y que `log_retention_locked = true` se aplique sobre un
bucket ya creado sin que un plan posterior intente desbloquearlo.
Dónde: `modules/log-export/main.tf:54` y `:86`; `stages/1-base/main.tf:113`.
Si falla: repetir el apply (propagación de IAM). El bloqueo es irreversible: probarlo primero
con `log_retention_locked = false`.

**16. Cloud Run público detrás del balanceador (ADR 0020).**
Qué: que la URL `run.app` no sea alcanzable desde internet con `invoker_iam_disabled = true`; con
organización y `directory_customer_id`, además, que `invoker_iam_disabled` no choque con
`iam.allowedPolicyMemberDomains`.
Dónde: `modules/cloud-run/main.tf:34`.
Si falla: dejar `public_via_load_balancer = false` y servir por IAP o con tokens de identidad
(alternativas del ADR 0020).
Verificado el 2026-12-02 con `curl` después de `apply.yml` 46965091280 (~14:52 hora local): las
URL `run.app` de dev y prod responden 404, y por el balanceador `curl https://<nombre>/` da 200
con la página del servicio (después de 46971274044, ~15:27). El servicio tiene
`ingress = "INGRESS_TRAFFIC_INTERNAL_LOAD_BALANCER"` (`modules/cloud-run/main.tf:30`) e
`invoker_iam_disabled = true`: el balanceador llega sin IAM de invocador y la URL directa no. Sin
organización no hay `iam.allowedPolicyMemberDomains` con que chocar.

**17. dev y qa siguen usando sus llaves con el perímetro forzado (ADR 0019).** Obsoleto por el ADR 0029 (un solo proyecto).
Era la comprobación inversa del punto 4: con el proyecto único no hay llaves en otro proyecto ni
entornos fuera del perímetro, y el perímetro opcional nunca se fuerza en el código (punto 5).

**18. Proyecto de red de prod dentro del perímetro (ADR 0009).** Obsoleto por el ADR 0029 (un solo proyecto).
No hay proyecto de red aparte: el perímetro opcional tiene un solo recurso, el proyecto.

---

## 3. Otros pendientes detectados al documentar

**19. Permisos de la cuenta de la etapa de proyectos.** Obsoleto por el ADR 0029 (un solo proyecto).
La etapa que creaba los proyectos de aplicación y su cuenta ya no existen; los permisos de
proyecto de cada cuenta los da `0-bootstrap` (`stages/0-bootstrap/service_accounts.tf:11`,
punto 97). Estaba resuelto en el código desde el 21 nov 2026.

**20. `roles/certificatemanager.editor` para la cuenta de cargas.** Obsoleto por el ADR 0029 (un solo proyecto).
El punto trataba qué etapa asignaba el rol en qué proyecto. Ahora está en la lista de
`tf-wl-<env>` de `0-bootstrap` (`workloads_roles`, `stages/0-bootstrap/service_accounts.tf:282`);
que la lista alcance es el punto 97. Estaba resuelto en el código desde el 21 nov 2026.

**21. Comando de migración del README de la etapa 0. Resuelto en el código (21 nov 2026).**
Era: el README de `stages/0-bootstrap` borraba `backend_override.tf` y después llamaba a
`terraform output -raw state_bucket` dentro de `init -migrate-state`. Comprobado sin GCP
(Terraform 1.16.5, configuración mínima con backend `gcs` y override local, 21 nov 2026): con el
override borrado, `terraform output` termina con `Error: Backend initialization required` y el
bucket llega vacío.
Ahora: el README de la etapa toma `STATE_BUCKET` antes de borrar el override, en el mismo orden
que el runbook [01](runbooks/01-arranque-etapa-0.md) y el README del repositorio. La migración
en sí sigue pendiente (punto 13).

**22. Proyecto de cuota de la etapa 0 (HYPOTHESIS).**
Qué: la etapa 0 usa las credenciales de aplicación de una persona con el proyecto mismo como
proyecto de cuota (`billing_project = project_id`). Para el primer plan, `cloudresourcemanager`,
`serviceusage` y `storage` tienen que estar habilitadas en el proyecto; las demás las habilita la
etapa.
Dónde: `stages/0-bootstrap/providers.tf:5`.
Si falla: `gcloud services enable` de la API que falte antes del primer plan (lo dice el
código). Si una API rechaza las credenciales de usuario por el proyecto de cuota,
`gcloud auth application-default set-quota-project <proyecto>` (propuesta; runbook 01).

Verificado el 2026-12-01 con `gcloud services enable cloudresourcemanager.googleapis.com serviceusage.googleapis.com storage.googleapis.com`: en un proyecto nuevo `serviceusage` y `storage` ya venían habilitadas y `cloudresourcemanager` no; quedaron las tres. Con `core/project` ya en el proyecto, `gcloud auth application-default login` lo dejó solo como proyecto de cuota de las credenciales de aplicación ("Quota project ... was added to ADC"). Falta el primer plan de la etapa 0 para cerrar el punto.

Verificado el 2026-12-01 con `terraform plan` de ensayo de `0-bootstrap` (23:13 hora local, código de `main` en `7c020ae`), con las credenciales de aplicación del dueño: 193 por crear, 0 cambios y 0 destrucciones. El apply del 2026-12-02 (00:05 a 00:11) habilitó las demás APIs.

**23. SCC activo antes de la notificación de `1-base` (HYPOTHESIS).**
Qué: `google_scc_v2_project_notification_config` probablemente falla si SCC no está activado en
el proyecto. Solo se crea con `enable_scc_notification = true`.
Dónde: `stages/1-base/main.tf:203`.
Si falla: activar SCC (runbook 01) y repetir el apply de `1-base`, o dejar
`enable_scc_notification = false`.

**24. Reconciliar la réplica de Cloud SQL después de promoverla.**
Qué: después de `gcloud sql instances promote-replica`, el recurso
`module.cloud_sql.google_sql_database_instance.replica["dr"]` ya no es réplica; el plan
siguiente probablemente propone reemplazarlo (y `deletion_protection` lo impide en prod).
Dónde: `modules/cloud-sql/main.tf` (recurso `replica`, sin `lifecycle`);
`stages/3-workloads/envs/prod/README.md`, "DR".
Si falla: seguir el runbook [04](runbooks/04-conmutacion-a-dr.md) (apply con `-target` de
cómputo y balanceadores durante el incidente) y diseñar la reconciliación en el primer
simulacro.
Arreglo integrado a `main` con el PR #18 (`2da03a1`), sin aplicar: con `dr_active` las tres
raíces de `3-workloads` pasan `promote_replica = true` al módulo
(`stages/3-workloads/envs/*/data.tf:20`), que declara la instancia de DR como
`CLOUD_SQL_INSTANCE` sin `master_instance_name` (la forma de promover del proveedor) y con
respaldos y PITR; runbook 04, paso 5, con el camino por el pipeline. Marcadores:
`modules/cloud-sql/main.tf:258` (después de promover con gcloud, el plan con
`promote_replica = true` no reemplaza `replica["dr"]`, y sin la promoción previa el apply la
promueve) y `:291` (qué respaldos y PITR deja la promoción, y que el módulo los ajuste en sitio
sin reiniciar la instancia).
Verificado el 2026-12-03 con `gcloud sql instances promote-replica` y `apply.yml` 47080585140
(`dr_active = true`, proyecto nuevo): la promoción duró 46 s (`PROMOTE_REPLICA` de 09:52:33Z a
09:53:19Z, `gcloud sql operations list`); el plan de prod dio `Plan: 7 to add, 3 to change, 0 to
destroy` con `replica["dr"] will be updated in-place` y el apply `7 added, 3 changed, 0
destroyed`. Después, `gcloud sql instances list` da la instancia de `us-east4` como
`CLOUD_SQL_INSTANCE` sin `MASTER_INSTANCE_NAME`. El ajuste en sitio fue una operación `UPDATE` de
4 min (10:01:47Z a 10:05:45Z); si reinició la instancia no se midió (HYPOTHESIS que no).

**25. Imagen de Cloud Run en un registro regional. Resuelto en el código (21 nov 2026).**
Era: el ejemplo de prod usaba `us-central1-docker.pkg.dev/...`; con la región primaria caída, el
servicio de DR no podría descargarla.
Ahora (ADR 0029 §4): `1-base` crea un repositorio por entorno y aplicación
(`<prefix>-<env>-<app>`) en `artifact_registry_location` (`stages/1-base/artifacts.tf`), y el
ejemplo de prod usa la multirregión `us-docker.pkg.dev/<proyecto>/<prefix>-prod-<app>/...`
(`cloud_run_image`). Lo que queda por verificar en GCP: puntos 41 y 42.

**26. Llave de aplicación con guion. Resuelto en el código (21 nov 2026).**
Era: una aplicación con guion tenía proyecto pero no podía tener cargas.
Ahora: `application` de `3-workloads` valida `^[a-z][a-z0-9]{1,7}$` (2 a 8 caracteres, sin
guion; `stages/3-workloads/envs/*/variables.tf`). Con el rediseño, la lista `applications` pasó a
`1-base`, que validaba `^[a-z][a-z0-9]{0,7}$` (1 a 8 caracteres). Resuelto en el código el
2026-11-24 (r2/identidad, commit `90b7163`): `applications` de `1-base` valida la misma
expresión que `3-workloads` (`stages/1-base/variables.tf:114`), así que no queda aplicación con
cuentas en `1-base` que `3-workloads` rechace. Regla de nombres en el runbook
[02](runbooks/02-alta-proyecto-aplicacion.md).

**27. Agente de Cloud Storage consultado por número de proyecto.** Obsoleto por el ADR 0029 (un solo proyecto).
Ninguna raíz crea el proyecto en el mismo plan: `0-bootstrap` consulta el agente con el ID del
proyecto, que ya existe (`stages/0-bootstrap/main.tf:190`). Queda el marcador de
`modules/log-export/main.tf:18`, que solo importa si una raíz pasa la variable opcional
`project_number` (ninguna lo hace).

**28. Concesiones delegadas de `projectIamAdmin` (HYPOTHESIS).**
Qué: dos concesiones de `0-bootstrap` en el proyecto, las dos a `<prefix>-tf-base`, con la
condición `api.getAttribute('iam.googleapis.com/modifiedGrantsByRole', []).hasOnly([...])`:
- limitada a `base_grantable_roles` (roles de lectura de personas, sin `tagUser`); con ella
  `1-base` escribe también la configuración de auditoría del proyecto, que según el código pasa
  la condición porque no cambia bindings;
- limitada a `runtime_grantable_roles` (roles de las cuentas de ejecución,
  `roles/cloudsql.client`, `roles/cloudsql.instanceUser` y el rol del apagado), que `1-base` da
  a las cuentas de ejecución que crea (puntos 131 a 134).
Desde el 24 nov 2026 (r2/identidad) `tf-wl-<env>` ya no tiene `projectIamAdmin`. Verificar que
la condición se acepte en el proyecto, que deje escribir la configuración de auditoría y que
`tf-base` no pueda asignar otros roles.
Dónde: `stages/0-bootstrap/service_accounts.tf:145` (`delegated_iam`; la lista de personas debe
coincidir con `stages/1-base/iam.tf` y la de ejecución con
`stages/1-base/runtime_accounts.tf`); `stages/1-base/main.tf:56`.
Si falla: sin indicación en el código. Propuesta: la configuración de auditoría pasa a
`0-bootstrap` (la aplica la persona).
Verificado el 2026-12-02 con `apply.yml` (46929070967, trabajo `1-base / apply`): `tf-base` creó
con la concesión condicionada la configuración de `allServices` y la de acceso a datos de
`cloudkms`, `iam`, `secretmanager` y `storage`. Que `tf-base` no pueda asignar otros roles
sigue sin probarse.
Falló el 2026-12-02 en la misma ejecución la de `sqladmin.googleapis.com`: `Error 400: Service
sqladmin.googleapis.com does not exist or does not support service level configuration of
Google Cloud audit logging`. La documentación de Cloud SQL
(https://docs.cloud.google.com/sql/docs/mysql/audit-logging) da como nombre del servicio
`cloudsql.googleapis.com`. Corregido en `stages/1-base/main.tf` (`data_access_services`).
En la misma ejecución dos `google_service_account.runtime` fallaron con `Error 429: A quota has
been reached ...: Service accounts created per minute per project` (`retryDelay` 60 s); las
demás cuentas se crearon tras reintentos de unos 2 minutos. Las que faltan se crean al volver a
correr el flujo, porque el estado guarda lo ya creado; no se cambió el código.
Verificado el 2026-12-02 con `apply.yml` (46933340320, trabajo `1-base / apply`), con el arreglo
del PR #10: `tf-base` creó la configuración de acceso a datos de `cloudsql.googleapis.com`
(`audit_config/cloudsql.googleapis.com: Creation complete`) y las dos cuentas del 429 (`Apply
complete! Resources: 85 added`). Que `tf-base` no pueda asignar otros roles sigue sin probarse.
Arreglo del 429 integrado a `main` con el PR #18 (`2da03a1`), sin aplicar: `1-base` crea las
cuentas de ejecución en cinco tandas, una por uso, con `time_sleep` de 60 s antes de cada tanda
después de la primera (proveedor `hashicorp/time`; `stages/1-base/runtime_accounts.tf:93-110`).
Los bloques `moved` del final del archivo llevan a su tanda las cuentas que ya existen: se espera,
sin un plan real todavía, que el siguiente plan de `1-base` las mueva sin crearlas ni
destruirlas y solo agregue los cuatro `time_sleep`. Marcador: `runtime_accounts.tf:259` (que el
primer apply en un proyecto nuevo cree las cuentas sin el 429, con el límite de ese proyecto).

**29. Permisos heredados de la cuenta de la etapa de proyectos (HYPOTHESIS).** Obsoleto por el ADR 0029 (un solo proyecto).
No hay jerarquía ni proyecto de red aparte de donde heredar: las cuentas de spoke tienen
`TfNetworkTagManager` en el proyecto y las de cargas `tagUser` solo sobre los valores de su spoke
(puntos 100 y 136).

**30. La cuenta de red quedaba dueña del proyecto del spoke (HYPOTHESIS).** Obsoleto por el ADR 0029 (un solo proyecto).
Ninguna raíz crea proyectos: las cuentas de spoke reciben sus roles de proyecto de
`0-bootstrap` (punto 100).

---

## 3.5 Agregados por la ronda de correcciones del 21 nov 2026

Lo que dejaron por comprobar en GCP las correcciones de la revisión independiente (ADR 0021 a
0026).

**31. Bucket de estado en doble región (ADR 0022).**
Qué: si se usa `state_bucket_dual_regions`, que las dos regiones formen una doble región
configurable válida dentro de `state_bucket_location`, con `rpo = "ASYNC_TURBO"` y la llave del
llavero `us`. Con el valor por defecto (`US`, multirregión) no aplica.
Dónde: `stages/0-bootstrap/main.tf:263`.
Si falla: la API lo valida al crear; dejar `state_bucket_dual_regions = []` (multirregión). La
ubicación no se cambia después de crear el bucket.

**32. Política de denegación de la etapa 0 (ADR 0023).** Obsoleto por el ADR 0029 (un solo proyecto).
Protegía la jerarquía que ya no existe. La reemplazan la etiqueta de protección y la política de
denegación del proyecto (puntos 90 a 93).

**33. Permisos de los roles personalizados de la etapa 0 (ADR 0015 y 0023).**
Qué: que todos los permisos de los cuatro roles personalizados de proyecto
(`<prefix>TfSecretContainerAdmin`, `<prefix>TfServiceAccountManager`,
`<prefix>TfNetworkTagManager` y `<prefix>OffHoursScheduler`) se admitan en roles personalizados
de proyecto y basten a quien los usa (`tf-base`, `tf-net-<env>` y la cuenta `sched` que crea
`1-base`). Desde el 24 nov 2026 (r2/identidad) ya no existen `TfKmsSecretIamGranter` ni
`TfRepositoryIamGranter`.
Dónde: `stages/0-bootstrap/custom_roles.tf:6`; el del apagado, puntos 73 y 134.
Si falla: sin indicación en el código; quitar el permiso rechazado y revisar si la raíz lo
necesita (propuesta).
Verificado en parte el 2026-12-02: el apply de `0-bootstrap` creó los cuatro roles (el plan
siguiente salió con 0), y con ellos aplicaron `tf-base` (cuentas de ejecución y contenedores de
secretos de `1-base`, 46929070967 y 46933340320) y las tres `tf-net-<env>` (IAM de los valores
de etiqueta de cada spoke, 46933340320 y 46941537473). `<prefix>OffHoursScheduler` no se usó: el
apagado fuera de horario está apagado (puntos 73 y 134).

**34. Tema de hallazgos de SCC con `enforce_in_transit` (ADR 0018).**
Qué: con `enable_scc_notification = true`, que SCC siga publicando en
`<prefix>-common-ops-scc-findings` con `allowed_persistence_regions = [primary_region]` y
`enforce_in_transit = true` (publica por el extremo global de Pub/Sub).
Dónde: `stages/1-base/main.tf:194`.
Si falla: sin indicación en el código. Propuesta: quitar `enforce_in_transit` y documentar que
un mensaje podría procesarse fuera de la región de su llave.

**35. Rol personalizado de organización asignado en un proyecto (HYPOTHESIS).** Obsoleto por el ADR 0029 (un solo proyecto).
Los roles personalizados ahora son de proyecto (`stages/0-bootstrap/custom_roles.tf`) y se
asignan en el mismo proyecto (punto 33).

**36. Reenvío DNS en modo simulado con una VM DNS (ADR 0006).**
Qué: con una VM DNS en `onprem-sim` en la IP de `onprem_dns_servers`, que una consulta de un
spoke para `onprem_dns_domain` siga zona de peering → zona de reenvío del hub → VPN →
`onprem-sim` y que la respuesta vuelva a `35.199.192.0/19` por la ruta anunciada por BGP; y que
la política de firewall de red de `onprem-sim` lo deje pasar. Desde el 24 nov 2026 la VM ya no se
crea a mano: es código opcional del hub (`onprem_dns_vm = true`). Ver también puntos 129 y 130.
Desde el PR #18 (`2da03a1`, sin aplicar), con `onprem_dns_vm` la política de `onprem-sim` deja
entrar además DNS (TCP y UDP 53) e ICMP desde los /16 de `spoke_supernets`, los mismos que el
hub anuncia por BGP (regla `allow-spokes-dns-icmp`, `stages/2-networks/firewall.tf:83`), y el
marcador de `firewall.tf:42` pide también que una VM de un spoke llegue a la VM DNS por IP
privada (ping, TCP y UDP 53) y que las Connectivity Tests hacia ella den `REACHABLE` (punto 50).
Dónde: `stages/2-networks/firewall.tf:42`, `stages/2-networks/dns.tf:22`,
`stages/2-networks/onprem_dns.tf:26`; punto 7.
Si falla: revisar la regla de DNS de la política de `onprem-sim` y los anuncios de BGP.
Falló el 2026-12-03 con `dig dns.onprem.eq2.internal` desde la VM del MIG de prod: SERVFAIL;
`dig @192.168.0.10` sí respondía. Detalle, causa y arreglo en el punto 160: el camino de este
punto (zona de reenvío del hub → VPN → VM) no lo admite Cloud DNS, y con la VM DNS el código
ya no lo usa.
Verificado el 2026-12-03 con dos Connectivity Tests de la VM del MIG de prod a la VM DNS (`gcloud network-management connectivity-tests create ... --protocol=UDP|TCP --destination-port=53`): `REACHABLE` en las dos, por túnel y gateway de VPN hasta "packet delivered to instance"; y con `dig @192.168.0.10 dns.<onprem_dns_domain>` desde esa VM por IAP: `NOERROR` con la IP de la VM. El camino de red y la regla `allow-spokes-dns-icmp` funcionan. La resolución por Cloud DNS (zona de peering → zona de reenvío del hub) se registra aparte.

**37. Dos VPN y su preferencia (ADR 0022).**
Qué: que on-premises reciba los anuncios de las dos VPN y prefiera la primaria (prioridad 100
frente a `vpn_dr_route_priority`, 200), que al caer la primaria el tráfico pase a la de DR, y
que las cuatro sesiones BGP del hub queden activas (con on-premises simulado, también las del
router de `onprem-sim` en `dr_region`).
Dónde: `stages/2-networks/vpn.tf:140`.
Si falla: sin indicación en el código; revisar `vpn_dr_bgp_ranges` y la prioridad anunciada.

**38. Regreso asimétrico entre las dos VPN.**
Qué: con enrutamiento global, un flujo hacia la región de DR puede entrar por la VPN primaria y
volver por la de DR; un firewall con estado en on-premises debe admitirlo.
Dónde: `stages/2-networks/README.md`, "Enrutamiento con dos VPN" (el marcador está en el
README, no en un `.tf`).
Si falla: ajustar el firewall de on-premises (fuera del repositorio).

**39. URL de `target_resources` sin diferencia perpetua (HYPOTHESIS).** Obsoleto por el ADR 0029 (un solo proyecto).
La regla que usaba esa URL era de la política de firewall jerárquica, que sin organización no
existe; `onprem-sim` tiene su propia política de firewall de red asociada a su VPC (ADR 0029 §6).

**40. Zonas `gcr.io`, `pkg.dev` y `run.app` por el VIP (ADR 0026).**
Qué: que un nodo de GKE descargue imágenes de `pkg.dev` y que una llamada a un servicio
`*.run.app` desde el spoke llegue por el VIP de `google_apis_vip` (con organización, dentro del
perímetro opcional de VPC-SC).
Dónde: `stages/2-networks/envs/*/dns.tf:27`.
Si falla: sin indicación en el código; en dev y qa se puede probar `google_apis_vip = "private"`.

**41. CMEK del repositorio de Artifact Registry (ADR 0024).**
Qué: que el agente de Artifact Registry (lo crea `0-bootstrap`, punto 94) tenga
`cryptoKeyEncrypterDecrypter` sobre la llave `artifacts` del entorno antes de crear el
repositorio y que una llave de la multirregión `us` se acepte para un repositorio de esa
multirregión.
Dónde: `stages/1-base/artifacts.tf:89`.
Si falla: repetir el apply si es propagación de IAM (propuesta).
Verificado el 2026-12-02 con `apply.yml` (46929070967, trabajo `1-base / apply`): se crearon los
repositorios `bnt-dev-app`, `bnt-qa-app` y `bnt-prod-app` en `locations/us`, con
`kms_key_name` en la llave `artifacts` de la multirregión `us` de cada entorno
(`stages/1-base/artifacts.tf:100`), al primer intento.

**42. Binary Authorization con la imagen de la aplicación (ADR 0024).**
Qué: que un despliegue de Cloud Run y un pod de GKE con una imagen de un repositorio del
proyecto pasen, y que una imagen de otro registro se rechace con `ENFORCED_BLOCK_AND_AUDIT_LOG`.
La política es una sola para el proyecto (`1-base`). Sin atestadores por entorno (el valor por
defecto), su lista de permitidos tiene los repositorios de los tres entornos: como la lista es
global y una imagen que coincide se admite sin mirar las reglas, una imagen del repositorio de
dev también pasa en los clústeres de prod (desviación del ADR 0029 §4, documentada en el código;
§5). Desde el 24 nov 2026 (r2/identidad) hay un modo opcional con un atestador por entorno
(`binary_authorization_env_attestors`) que lo separa en GKE: punto 139. Las pruebas usan la
imagen pública `us-docker.pkg.dev/cloudrun/container/hello`, que solo pasa si
`binary_authorization_allowlist_patterns` la incluye (punto 120).
Dónde: `stages/1-base/artifacts.tf:178`.
Si falla: revisar `binary_authorization_allowlist_patterns`. Para separar prod: atestadores por
entorno (punto 139); los atestadores no los crea el repositorio.
Falló el 2026-12-02 en `apply.yml` (46958993442), antes de llegar a Binary Authorization:
`dev / 3-workloads` no pudo crear el servicio de Cloud Run con `hello:1.0.0` de `bnt-dev-app`
(`Error 403: Permission 'artifactregistry.repositories.downloadArtifacts' denied on resource
'//artifactregistry.googleapis.com/projects/<ID>/locations/us/repositories/bnt-dev-app'`). El
registro de auditoría (`gcloud logging read` de `run.googleapis.com` y `CreateService`) muestra a
`bnt-tf-wl-dev` con `run.services.create` concedido y el 403 en la lectura del repositorio. La
página "Deploying to Cloud Run" (sección "Required roles") pide Artifact Registry Reader sobre el
repositorio de la imagen a quien despliega, no solo al agente de servicio. El apply dejó en el
estado lo que sí creó (piezas del balanceador, usuario IAM de Cloud SQL, verificación de tiempo
de actividad y su alerta). Corregido en `stages/1-base/artifacts.tf`
(`workloads_reader`: `tf-wl-<env>` lee solo los repositorios de su entorno).
Verificado en parte el 2026-12-02 con `apply.yml` (46965091280), con el arreglo del PR #13: `dev /
3-workloads` y `prod / 3-workloads` crearon el servicio de Cloud Run con `hello:1.0.0` del
repositorio de su entorno, con `binary_authorization { use_default = true }`
(`modules/cloud-run/main.tf:41-44`) y la política del proyecto en `ENFORCED_BLOCK_AND_AUDIT_LOG`
(`stages/1-base/artifacts.tf:199`): la imagen se admitió. Los dos servicios quedaron con
`Ready=True` (`gcloud run services list`, ~14:52 hora local). Que una imagen de otro registro se
rechace y el caso de GKE siguen sin probarse.

**43. `networkViewer` en la red compartida basta a la cuenta de cargas (ADR 0023).** Obsoleto por el ADR 0029 (un solo proyecto).
No hay proyecto de red aparte: `tf-wl-<env>` tiene `compute.networkUser` en el proyecto
(`stages/0-bootstrap/service_accounts.tf:287`) y crea los servicios con PSA sobre la VPC del
spoke del mismo proyecto (punto 111).

**44. On-premises llega al balanceador interno de DR (ADR 0005 y 0022).**
Qué: con `allow_global_access = true`, que on-premises alcance la IP del balanceador interno de
`dr_region` por la VPN de la región primaria y por la de DR.
Dónde: `modules/load-balancer/main.tf:463`.
Si falla: sin indicación en el código.

**45. Backup and DR frente a la configuración de respaldos de Cloud SQL.**
Qué: con `backup_plan_managed = true` (`3-workloads` con `enable_backup`), que después de
asociar el plan un segundo plan no muestre cambios en `settings.backup_configuration`; y que la
API acepte `log_retention_days` (`sql_log_retention_days`, 7 por defecto) y la recuperación a un
punto en el tiempo cubra esos días.
Dónde: `modules/cloud-sql/main.tf:112`, `modules/backup-dr/main.tf:64`.
Si falla: el código indica agregar `ignore_changes` sobre ese bloque.

**46. Enlace de Workload Identity (ADR 0012).**
Qué: que `google_service_account_iam_member.workload_identity` se cree con el pool
`<proyecto>.svc.id.goog` y que un pod del clúster `<prefix>-<env>-<app>-gke`, con una cuenta de
Kubernetes anotada con `iam.gke.io/gcp-service-account`, obtenga la identidad de la cuenta
`workload` y entre a Cloud SQL por IAM. El pool es el mismo para los tres entornos (ADR 0029
§9). Desde el 24 nov 2026 el enlace lo crea `1-base` con `gke_workload_identity_bindings = true`
(r2/identidad) y es por clúster: el `principalSet` de todos los pods de
`<prefix>-<env>-<app>-gke[-dr]` (r2/seg2, hallazgo N1). `1-base` ya no tiene
`gke_workload_ksa_name` ni `3-workloads` `gke_workload_namespace`; la HYPOTHESIS de leer
`module.gke["primary"]` con la región primaria caída ya no aplica a esta raíz. Ver también
puntos 135 y 158.
Dónde: `stages/1-base/runtime_accounts.tf:420`; `stages/3-workloads/envs/*/service_accounts.tf:37`
(aviso `workload_identity_enlazada`).
Si falla: sin indicación en el código; revisar el orden del punto 135.

**47. Permisos de la etapa de proyectos para el repositorio y la política.** Obsoleto por el ADR 0029 (un solo proyecto).
El repositorio y la política de Binary Authorization los crea `1-base` con
`roles/artifactregistry.admin` y `roles/binaryauthorization.policyEditor` que le da
`0-bootstrap` (`stages/0-bootstrap/service_accounts.tf:201` y `:202`); que alcancen es el punto
97.

**48. Estabilidad de la huella del plan (ADR 0025).**
Qué: que un segundo plan sin cambios reales en el medio dé la misma huella
(`scripts/plan-fingerprint.py`) en cada raíz; un valor que el proveedor recalcule en cada plan
haría fallar el apply (nunca aplicar algo no revisado). Que el plan de `tf-read` y el del apply
con la cuenta de la raíz coincidan es el punto 117.
Dónde: [`pipeline.md`](pipeline.md) §1.2.
Si falla: excluir de la huella el atributo inestable, con revisión de seguridad (propuesta).
Falló el 2026-12-02 en la segunda pasada de `apply.yml` (46941537473): sin cambios en medio,
`dev / 3-workloads` planeó `Plan: 0 to add, 1 to change` en
`module.observability.google_monitoring_dashboard.baseline`. La API devuelve el tablero con
`targetAxis = "Y1"` en cada `dataSets` y sin `xPos`/`yPos` en 0, así que cada plan (y cada
corrida de `drift.yml`) vería un cambio. El hub planeó solo un cambio de salidas
(`dns_inbound_forwarder_ips` con sus dos IP), de una sola vez. Corregido en
`modules/observability/main.tf`: el JSON ya va en la forma de la API. Verificado el 2026-12-02
con `terraform plan -lock=false` de `stages/3-workloads/envs/dev` contra el estado real (cuenta
del dueño): `No changes. Your infrastructure matches the configuration.` El proveedor ya ignora
`etag` y `name` del tablero al comparar.
Falló otra vez el 2026-12-02 en el plan de `stages/3-workloads/envs/dev` de `pr.yml`
(46965605317), después del primer apply de Cloud Run (46965091280): `Plan: 0 to add, 1 to
change` en `module.cloud_run["primary"].google_cloud_run_v2_service.this`, que quería quitar el
bloque `scaling` del servicio (`manual_instance_count = 0`, `min_instance_count = 0`). El módulo
no lo declara (el escalado va en `template.scaling`), pero la API lo devuelve. Corregido en
`modules/cloud-run/main.tf` con `ignore_changes = [scaling]`. Verificado el 2026-12-02 con
`terraform plan -lock=false` de `stages/3-workloads/envs/dev` contra el estado real (cuenta del
dueño): `No changes. Your infrastructure matches the configuration.`
Verificado el 2026-12-02 con `drift.yml` (46974125950, con `tf-read`), después de los dos
arreglos: las ocho raíces de las etapas 1 a 3 dieron `No changes. Your infrastructure matches the
configuration.` (punto 11). En `apply.yml` 46971274044 las raíces sin cambios saltaron su apply y
las que cambiaron (cargas de dev y prod) dieron "Huella igual a la revisada".

**49. Recursos no administrados: formatos de Cloud Asset y lista de permitidos.**
Qué: el formato de `name` que devuelve Cloud Asset para cada tipo y que
`scripts/unmanaged-allowlist.txt` cubra lo que crean GKE, los MIG y los servicios
administrados. El trabajo está construido y probado con datos de ejemplo, pero no se ha corrido
contra el proyecto real. Que el listado traiga el proyecto mismo es el punto 118.
Dónde: [`pipeline.md`](pipeline.md) §1.3; `scripts/unmanaged-resources.py:61`;
`scripts/unmanaged-allowlist.txt:11`.
Si falla: agregar reglas con su motivo, nunca un tipo completo sin razón.
Falló el 2026-12-02, antes de correr `drift.yml`: el trabajo reproducido a mano con la cuenta
del dueño (`gcloud asset search-all-resources --scope=projects/<ID> --format=json`, los nueve
estados del bucket y `scripts/unmanaged-resources.py`), después del apply de Cloud Run
(46965091280), listó 439 recursos y 103 no administrados:
- 19 zonas de Cloud DNS y la política de Binary Authorization, que Cloud Asset nombra por el ID
  numérico de la zona y como `projects/<número>/policy`;
- 54 registros de esas zonas y 2 revisiones de Cloud Run (la revisión no cuelga de la ruta del
  servicio; su `parentFullResourceName` sí es el servicio);
- 18 rutas `default-route-r-<hex>`, 6 direcciones que reserva Google (`dns-forwarding-`,
  `nat-auto-ip-` y `serverless-ipv4-cloudrun-`) y 3 respaldos de Cloud SQL creados al activar
  PITR.
Corregido en `scripts/unmanaged-resources.py` (zona por `managed_zone_id`, política por
`projects/<p>/policy` e hijo por `parentFullResourceName`) y en `scripts/unmanaged-allowlist.txt`
(rutas, tres familias de direcciones y respaldos, con su motivo y el riesgo aceptado de los
respaldos bajo demanda). Verificado el 2026-12-02 con el mismo listado y los mismos estados:
`NO ADMINISTRADOS: 0` (266 administrados, 91 hijos, 81 permitidos). Falta la corrida de
`drift.yml` con `tf-read` (punto 118).
Verificado el 2026-12-02 con `drift.yml` (46974125950, trabajo `recursos no administrados
(proyecto)`, con `tf-read` y los nueve estados del bucket), con el código del PR #15: recursos en
Cloud Asset 438; administrados por Terraform 266; hijos 91; permitidos por regla 80; `NO
ADMINISTRADOS: 0`. Qué recurso permitido de la corrida a mano (439 y 81) ya no salió no se
revisó.

**50. Cuenta de lectura `tf-read` y prueba de humo de dev.**
Qué: `GCP_AUDIT_SERVICE_ACCOUNT` ya no es una cuenta creada a mano: es `<prefix>-tf-read`, la
salida `read_service_account` de `0-bootstrap`. Tiene en el proyecto `roles/viewer`,
`roles/iam.securityReviewer`, `roles/cloudasset.viewer`, `roles/networkmanagement.admin` y
`roles/serviceusage.serviceUsageConsumer`, y `objectViewer` sobre todo el bucket de estado
(punto 122). La usan el `plan` de `pr.yml` y de `apply.yml` (con `-lock=false`), `drift.yml`, la
prueba de humo y la búsqueda de huérfanos. Verificar que esos roles alcancen para refrescar
cada recurso de cada raíz (también secretos, llaves e IAM) y para las Connectivity Tests, y que
`TestDevSmoke` pase después del apply de dev.
Dónde: `stages/0-bootstrap/service_accounts.tf:314` (`read_roles`);
`.github/workflows/_terraform-root.yml:16`; `tests/e2e/smoke_test.go:37`;
[`pipeline.md`](pipeline.md).
Si falla: agregar a `read_roles` el rol de lectura más chico que falte y volver a aplicar la
etapa 0 a mano (un permiso que falte hace fallar el plan, no lo debilita); si la prueba falla, qa
no se aplica.
Falló el 2026-12-02 con la primera ejecución de `apply.yml` (46824239644, trabajo
`1-base / plan`): `terraform init` con la cuenta de lectura respondió `Error loading state:
writing "gs://<bucket>/1-base/default.tflock" failed: googleapi: Error 403 ...
storage.objects.create`. Causa, comprobada en la fuente de Terraform 1.16.5
(`internal/backend/remote-state/gcs/backend_state.go:113-121`): cuando el prefijo no tiene
estado, el backend gcs toma el candado y escribe un estado vacío al inicializarse, aunque el plan
lleve `-lock=false`. Corregido en `.github/workflows/_terraform-root.yml` (paso `terraform init`
del plan): si `<prefijo>/default.tfstate` no existe, el plan parte de un backend local vacío y el
trabajo apply, con la cuenta de la raíz, crea el estado en el bucket. `pr.yml` y `drift.yml`
siguen necesitando que el estado exista, lo que se cumple después del primer apply.
Detalle (todo HYPOTHESIS salvo lo que dice "comprobado"):
- Comprobado en el código: `networkmanagement.googleapis.com` la habilita `0-bootstrap`
  (`stages/0-bootstrap/main.tf:58`) y las Connectivity Tests se crean en el proyecto único.
- La comprobación dev → on-premises exige un túnel VPN en cada traza y, después de él, solo
  admite el descarte `FIREWALL_RULE` (`routedThroughVPN`, `tests/e2e/connectivity_test.go`).
  `onprem-sim` no tiene ninguna VM en `192.168.0.10` (§5): si la API termina la traza con otra
  causa (por ejemplo, una de dirección interna desconocida), la prueba falla aunque la ruta
  exista. Si pasa: revisar la traza, seguir con `omitir_prueba_de_humo = true` y ajustar la
  lista de causas admitidas con un PR revisado por seguridad (`tests/e2e/` es suyo).
- Desde el PR #18 (`2da03a1`) el destino depende de la salida `onprem_dns_vm` del hub
  (`onpremChecks`, `tests/e2e/connectivity_test.go:585`). Con la VM DNS de `onprem-sim`, dos
  pruebas a su IP en el puerto 53, `e2e-<id>-dev-dns-tcp` y `e2e-<id>-dev-dns-udp`, que exigen
  `REACHABLE`: un descarte después del túnel ya no se acepta, y si es `FIREWALL_RULE` el error
  nombra la regla. Las deja pasar `allow-spokes-dns-icmp` de `onprem-sim` (punto 36). Sin la VM
  DNS (`onprem_dns_vm` en null), la prueba de antes a `TEST_E2E_ONPREM_IP` en TCP 22, que solo
  exige la ruta. El caso con la VM no se ha corrido en GCP: el despliegue del 2026-12-02 tenía
  `onprem_dns_vm = false`.
- Un paso `VIEWER_PERMISSION_MISSING` falla la prueba. Con `roles/viewer` en el único proyecto
  se espera que no aparezca; si aparece, agregar el rol de lectura que nombre el paso
  (propuesta).
Falló el 2026-12-02 con `apply.yml` (46933340320, trabajo `dev / prueba de humo`), después de
aplicar `1-base`, el hub y dev. Fueron tres causas en el código de la prueba, ninguna en la
infraestructura:
1. `lb_ip_address` de `3-workloads/envs/dev` no está en el estado. Terraform no guarda las
   salidas con valor null y `optionalOutput` lo tomaba como error.
2. gcloud rechaza la URL completa de `network_self_link` en `--source-network`
   (`Invalid value for flag source_network ... Expected network in the following format:
   projects/my-project/global/networks/my-network`) antes de llamar a la API. En los registros
   de auditoría de 17:40 a 17:50 UTC no hay ninguna llamada de `tf-read` a
   `networkmanagement.googleapis.com`.
3. dev → on-premises termina en `UNDETERMINED`, con `ABORT` `UNKNOWN_IP` después de
   `ARRIVE_AT_VPN_TUNNEL`, porque no hay VM en `192.168.0.10`. Es el caso anticipado arriba.
Corregido en `tests/e2e/connectivity_test.go` (`optionalOutput` con `declaresOutput`,
`networkURI` y `unknownIPAfterVPN`), con fixtures nuevos en `tests/e2e/testdata/connectivity/`.
La excepción vale solo con resultado `UNDETERMINED` y con `UNKNOWN_IP` de la IP de destino de
la prueba. Un estado sin salidas sigue siendo un error (revisión independiente del PR #11).
Verificado el 2026-12-02 con `TEST_SMOKE=true TEST_E2E_STATE_BUCKET=<bucket> go test -run
'^TestDevSmoke$' ./e2e/`, desde la máquina del dueño (con su cuenta, no con `tf-read`): `PASS`
en 45 s.
- dev → Cloud SQL dio `REACHABLE`.
- dev → on-premises dio `UNDETERMINED`, con `UNKNOWN_IP` después del túnel (se acepta).
- La prueba del balanceador se omitió.
En la ejecución, `tf-read` leyó el estado de las tres raíces y `cloudsql.instances.get` respondió
OK (registros de auditoría, 17:44 UTC). Que `tf-read` pueda crear las Connectivity Tests se
comprueba en la siguiente ejecución.
Verificado el 2026-12-02 con `apply.yml` (46941537473, trabajo `dev / prueba de humo`, con
`tf-read`): `TestDevSmoke` en verde ("Pruebas: 1 pasaron, 0 fallaron, 0 omitidas"); `tf-read`
creó las Connectivity Tests, dev → Cloud SQL dio `REACHABLE` y dev → on-premises pasó con el
túnel en la traza. En verde también en 46965091280 y 46971274044, con el balanceador encendido:
con `lb_ip_address` distinto de null la prueba agrega Internet → balanceador
(`tests/e2e/connectivity_test.go:265`). `roles/viewer` alcanzó para refrescar las ocho raíces:
sus `plan` pasaron en cada ejecución y en `drift.yml` (46974125950). Ningún paso
`VIEWER_PERMISSION_MISSING` hizo fallar la prueba.

**51. Primera corrida de `pr.yml` (ADR 0021 y 0025).**
Qué: que la pata `estático (terraform 1.9.8)` pase con `--skip test` y que `plan-gate` dé verde
sin GCP y rojo cuando falle un `plan <raíz>`. Esta documentación no tiene evidencia de una
corrida de los flujos en GitHub (no comprobado); la corrida local del 21 nov 2026 citada en el
ADR 0021 es del diseño anterior.
Dónde: `.github/workflows/pr.yml`; [`pipeline.md`](pipeline.md) §1.1.
Si falla: corregir el flujo antes de marcar las comprobaciones como obligatorias (punto 12).
Verificado el 2026-12-02 con `pr.yml` en los PR #8 y #10 a #15 (`gh run view`): la pata
`estático (terraform 1.9.8)` pasó en todos; con `GCP_ENABLED`, `plan-gate` salió en rojo cuando
falló `plan stages/3-workloads/envs/dev` (46965605317, Conftest `resource_locations`, punto 147)
y en verde con todos los planes bien (46967947160, el commit siguiente del mismo PR). La
protección de `main` no existe (decisión D13 de `plan-cierre.md`), así que el rojo no impide el
merge.

**52. Vuelta de DR con `dr_teardown` (runbook 04).**
Qué: que el apply con `dr_active = true` y `dr_teardown = true` cambie en el lugar
`deletion_protection` a `false` en `module.gke["dr"]` y `module.cloud_run["dr"]` (y solo en
ellos; en Cloud Run es un PATCH del servicio vivo), y que el apply siguiente con
`dr_active = false` y `dr_teardown = false` juntos destruya el cómputo y el balanceador interno
de DR sin el error de protección del proveedor. Que el proveedor lea la protección del estado
al borrar está comprobado en su fuente, no en GCP: la revisión del 22 nov 2026 encontró
`d.Get("deletion_protection")` en el Delete del clúster y del servicio de la versión 6.50.0
(`resource_container_cluster.go:4859`, `resource_cloud_run_v2_service.go:1773`), y el binario
trae los mensajes "Cannot destroy cluster because deletion_protection is set to true" y "cannot
destroy service without setting deletion_protection=false and running `terraform apply`"
(`grep`, 21 nov 2026). Ningún apply lo ha ejercido: las pruebas solo planean los dos pasos con
proveedores simulados. `dr_teardown` solo se admite con `dr_active = true` (validación), así
que no puede quedar encendido después de la vuelta.
Dónde: `stages/3-workloads/envs/*/compute.tf:37` y `:127` (`teardown`),
`modules/gke/main.tf:16`, `modules/cloud-run/main.tf:18`; sin marcador en el código.
Si falla: sin indicación en el código; el clúster o el servicio de DR quedan en el estado y el
plan sigue proponiendo destruirlos hasta que se resuelva.

**53. Publicación de imágenes en el repositorio de la aplicación (ADR 0024).**
Qué: que una identidad de `artifact_registry_publishers` haga `docker push` al repositorio de su
entorno y aplicación (`roles/artifactregistry.writer` solo sobre ese repositorio, `1-base`) y
que un `group:` se acepte como miembro. Ya no hay regla de entrada del perímetro para los
publicadores: con organización, el perímetro opcional en dry-run solo registraría un push desde
fuera como violación (punto 5).
Dónde: `stages/1-base/artifacts.tf:139` (`writer`).
Si falla: sin indicación en el código; con un grupo rechazado, usar cuentas de servicio.

**54. Certificado interno de DR emitido antes de un incidente (ADR 0022).**
Qué: que con `enable_dr = true` y `dr_active = false` el certificado regional de Certificate
Manager de `dr_region` quede `ACTIVE` sin un balanceador que lo use, después de crear los
registros de `internal_lb_dns_authorization_records_by_region`; y si los registros
`PER_PROJECT_RECORD` de las dos regiones coinciden para el mismo dominio y proyecto
(HYPOTHESIS: no comprobado).
Dónde: `stages/3-workloads/envs/*/load_balancing.tf:234`.
Si falla: crear los registros que falten; si el certificado no se emite sin balanceador, el
paso 7 del runbook 04 vuelve a contar su emisión dentro del RTO.

---

## 3.6 Agregados por la revisión del 23 nov 2026

**55. Primera ejecución de `apply.yml` con los valores de ejemplo (HYPOTHESIS).**
Qué: lo que no trae `GCP_TFVARS_JSON` se toma de los `terraform.tfvars.example`, y varios
valores de ejemplo nombran cosas que no existen. Se espera, sin haberlo visto en GCP, que:
- `3-workloads` falle al crear el servicio de Cloud Run (`enable_cloud_run = true` en los tres
  ejemplos) porque `cloud_run_image` apunta a un proyecto de ejemplo y, aun con el nombre real,
  el repositorio que crea `1-base` está vacío; lo mismo la plantilla del MIG de qa y prod con
  `mig_image = projects/example-images/...`;
- `1-base` falle al asignar roles a los grupos `@example.com` de `groups`, y que los contactos
  esenciales de ejemplo no lleguen a nadie (`directory_customer_id` ya no pasa por `apply.yml`:
  es de `0-bootstrap`, que aplica la persona);
- el clúster de GKE de prod rechace un `gke_authenticator_security_group` que no existe.
El plan sin cómputo (`enable_gke`, `enable_mig` y `enable_cloud_run` en `false`, y
`enable_internal_lb = false` en prod) lo cubren las pruebas `primera_ejecucion_sin_computo` y
`prod_primera_ejecucion_sin_computo` de `3-workloads`, con proveedores simulados. Desde el 24 nov
2026 (r2/pipeline) `scripts/root-tfvars.py` sale con 2 antes del plan si un valor resuelto lleva
un marcador de los ejemplos (`example.com`, `example-images`, `REEMPLAZAR` y otros): esos casos
ya no llegan a GCP. Queda por ver qué falla con valores reales que no existan (por ejemplo, un
grupo mal escrito).
Dónde: [`pipeline.md`](pipeline.md), "Marcadores de los ejemplos" y "Primera ejecución"; runbook
[01](runbooks/01-arranque-etapa-0.md), "Primera ejecución de `apply.yml`";
`stages/*/terraform.tfvars.example` y `stages/*/envs/*/terraform.tfvars.example`.
Si falla: corregir el valor en `GCP_TFVARS_JSON` y lanzar `apply.yml` de nuevo (las raíces ya
aplicadas dan "sin cambios"). Un apply que falla a medias deja en el estado lo que sí creó.

---

## 3.7 Agregados por los controles del CIS del 23 nov 2026

Puntos que deja el cierre de los huecos del CIS que no dependen de GCP
([`cumplimiento-cis.md`](cumplimiento-cis.md), ADR 0027).

**56. Evaluación del CIS después del primer apply.**
Qué: el procedimiento de [`cumplimiento-cis.md`](cumplimiento-cis.md) §6. Con SCC activo
(punto 2): en Compliance, activar el marco "CIS GCP Foundations Benchmark v3.0" y revisar la
pestaña Monitor (HYPOTHESIS: que el marco esté disponible para un proyecto sin organización);
en Findings, filtrar `state="ACTIVE" AND (severity="HIGH" OR severity="CRITICAL")` y traducir
cada control a la 5.0 con la columna "3.0" del mapa. Para los controles que el marco no cubre,
juntar la evidencia que lista §6 (salidas de `gcloud` y capturas) y la de los controles
manuales del runbook [01](runbooks/01-arranque-etapa-0.md) ("Controles manuales del CIS"). El
resultado se anota en el mapa: cada fila "Código" o "Manual" que se confirme y cada hallazgo
nuevo.
Dónde: [`cumplimiento-cis.md`](cumplimiento-cis.md) §6; runbook 01; criterio "Sin hallazgos
críticos ni altos en Security Command Center" del README.
Si falla: un hallazgo de un control que el mapa da por cubierto se corrige en el código; uno de
una desviación del ADR 0027 se documenta ahí (con una regla de silencio acotada si se decide,
propuesta).
Con SCC no se puede hacer: no se activa en un proyecto sin organización ("Project requirements"
de la [activación por proyecto](https://docs.cloud.google.com/security-command-center/docs/activate-scc-for-a-project);
no se intentó activar). Verificado con el sustituto el 2026-12-03 con `prowler gcp --project-ids <ID> --compliance
cis_3.0_gcp --mutelist-file <mutelist>` (Prowler 5.53.0, escaneo 4, después de `apply.yml`): 253
hallazgos, 230 PASS y 23 FAIL, los 23 silenciados porque cada uno está clasificado (desviación
del ADR 0027, falso negativo con evidencia o no aplica); 0 críticos y 0 altos sin silenciar
([`escaneo-cis-prowler.md`](escaneo-cis-prowler.md)).

**57. Contactos esenciales del proyecto (CIS 1.17).**
Qué: que `1-base` cree un contacto por correo de `essential_contacts` en el proyecto con
`roles/essentialcontacts.admin` (lo da `0-bootstrap`); que la API acepte correos de grupo y el
idioma `essential_contacts_language`; y que el detector `ESSENTIAL_CONTACTS_NOT_CONFIGURED` no
marque el proyecto. El CIS 1.17 pide los contactos en la organización: sin ella el control
queda parcial ([`cumplimiento-cis.md`](cumplimiento-cis.md)).
Dónde: `stages/1-base/main.tf:167`; `stages/0-bootstrap/service_accounts.tf:206`.
Si falla: sin indicación en el código. Si la API rechaza un grupo, usar un buzón de rol por
categoría (propuesta); si rechaza el idioma, `essential_contacts_language = "en"`.
Verificado en parte el 2026-12-02 con `apply.yml` (46929070967, trabajo `1-base / apply`): la API
aceptó el contacto de `essential_contacts` en el proyecto, con su idioma
(`google_essential_contacts_contact.this[...]: Creation complete`). Era un correo personal, no
de grupo (§2.2 de `despliegue-prueba-gratuita.md`), y el detector
`ESSENTIAL_CONTACTS_NOT_CONFIGURED` no se revisó (sin SCC).

**58. Métricas de log y alertas de auditoría (CIS 2.5 a 2.12).**
Qué: en el proyecto único (el módulo se llama una sola vez, desde `1-base`):
- que los detectores `OWNER_NOT_MONITORED`, `AUDIT_CONFIG_NOT_MONITORED`,
  `CUSTOM_ROLE_NOT_MONITORED`, `FIREWALL_NOT_MONITORED`, `ROUTE_NOT_MONITORED`,
  `NETWORK_NOT_MONITORED`, `BUCKET_IAM_NOT_MONITORED` y `SQL_INSTANCE_NOT_MONITORED` no marquen
  el proyecto: los filtros reproducen el texto de la página de hallazgos de SHA, pero en una
  sola línea (la página los muestra en varias), y la coincidencia exacta es HYPOTHESIS;
- que cada serie llegue con el tipo de recurso de la condición (`global`, salvo `gcs_bucket` en
  `bucket_iam` y `cloudsql_database` en `sql_instance`), con un evento de prueba en dev (por
  ejemplo, crear y borrar con `gcloud` una política de firewall de red vacía y un rol
  personalizado de prueba) que dispare la alerta y llegue el correo;
- que la API acepte cada alerta justo después de crear su métrica;
- que el buzón de `security_alert_email` acepte correo de Cloud Monitoring;
- que los cambios a las políticas de firewall de red de las VPC lleguen a la métrica
  `firewall_policy` (HYPOTHESIS: ahora son del proyecto; la política jerárquica que el ADR 0027
  dejaba fuera ya no existe).
Dónde: `modules/audit-alerts/main.tf:12`, `:23`, `:151`, `:183`; `stages/1-base/main.tf:139`.
Si falla: filtro no reconocido: escribirlo con los saltos de línea de la página de SHA (el
módulo lo arma con `join(" ", …)`); tipo de recurso distinto: corregir `resource_type` en
`local.metrics`; alerta rechazada: repetir el apply (lo dice el código); correo rechazado:
permitir remitentes externos en el grupo (propuesta).
Verificado en parte el 2026-12-02 con `apply.yml` (46929070967 y 46933340320, `1-base`): la API
aceptó las nueve métricas de log de `audit-alerts` y sus nueve alertas, cada una justo después
de su métrica, sin errores (los únicos de esas ejecuciones son los del punto 28). Los detectores
de SHA, el tipo de recurso de cada serie, un evento de prueba y la llegada del correo no se
revisaron.
Verificado en parte el 2026-12-03 con `gcloud logging metrics list --project=<ID>` y `gcloud
alpha monitoring policies list --project=<ID>`: las nueve métricas existen y cada una tiene su
alerta habilitada con el filtro `metric.type="logging.googleapis.com/user/<métrica>"`. Prowler
reconoce cinco de las ocho métricas CIS; `owner`, `bucket_iam` y `firewall` salen como falsos
negativos porque Prowler compara el texto literal del filtro de CIS
([`escaneo-cis-prowler.md`](escaneo-cis-prowler.md) §4.1). SHA no se pudo usar (sin
organización); el tipo de recurso de cada serie, un evento de prueba y el correo siguen sin
revisar.

**59. OS Login en los metadatos del proyecto (CIS 4.4).**
Qué: que `OS_LOGIN_DISABLED` no marque el proyecto (el metadato `enable-oslogin = TRUE` lo pone
`0-bootstrap` en todo el proyecto); que SSH por IAP a una VM del MIG funcione con
`roles/compute.osLogin` (hoy nadie lo tiene: es un acceso de emergencia que se otorga y se
retira a mano); y que los nodos de GKE Standard hereden el metadato sin romper el clúster.
Dónde: `stages/0-bootstrap/main.tf:122`; `gcloud compute project-info describe
--project=<proyecto>` (metadato `enable-oslogin`).
Si falla: si el detector sigue marcando, la alternativa es la política
`compute.requireOsLogin`, que solo existe con organización (propuesta).

**60. Cloud Asset para `drift.yml` (CIS 2.14).**
Qué: el trabajo de recursos no administrados de `drift.yml` corre `gcloud asset
search-all-resources --scope=projects/<ID>` con `tf-read`. Para una cuenta de servicio, el
proyecto de cuota es el proyecto donde vive
([documentación de Google](https://docs.cloud.google.com/docs/quotas/quota-project)), que aquí
es el proyecto único; `0-bootstrap` habilita ahí `cloudasset.googleapis.com` y `tf-read` tiene
`serviceusage.serviceUsageConsumer`. Verificar en la primera ejecución diaria que el listado
termina sin "API not enabled" ni error de cuota, y que `scripts/unmanaged-resources.py` reconoce
como administradas las métricas de log de `audit-alerts` (HYPOTHESIS: el `id` de
`google_logging_metric` es solo el nombre y Cloud Asset la nombra
`projects/<proyecto>/metrics/<nombre>`; el script arma esa forma).
Dónde: `stages/0-bootstrap/main.tf:45`; `.github/workflows/drift.yml:270`, trabajo `unmanaged`;
[`pipeline.md`](pipeline.md).
Si falla: si el error nombra otro proyecto, pasar `--billing-project=<proyecto>` en `drift.yml`
(propuesta); si las métricas salen como no administradas, ajustar la forma construida en
`build_managed` del script.
Verificado el 2026-12-02 con `drift.yml` (46974125950, con `tf-read`): el listado de Cloud Asset
terminó sin "API not enabled" ni error de cuota, y ninguna métrica de log salió como no
administrada (`NO ADMINISTRADOS: 0`, punto 49).

**61. Registro de Cloud DNS en `onprem-sim` (CIS 2.13).**
Qué: que `google_dns_policy.onprem_sim` se adjunte a la VPC `onprem-sim` sin chocar con la
política del hub (cada red admite una sola), que `DNS_LOGGING_DISABLED` no marque ninguna red
(hub, spokes y `onprem-sim`) y que la VM DNS de `onprem-sim` siga resolviendo igual
(HYPOTHESIS: una política solo con registro no cambia la resolución).
Dónde: `stages/2-networks/dns.tf:100`.
Si falla: sin indicación en el código; con `simulate_onprem = false` la política no existe.

**62. Flow logs al 100 % en prod, hub y `onprem-sim` (CIS 3.10).**
Qué: que `VPC_FLOW_LOGS_SETTINGS_NOT_RECOMMENDED` (hay que activarlo, es Premium) no marque las
subredes de prod, del hub ni de `onprem-sim` (muestreo 1.0, intervalo de 5 s, todos los
metadatos) y que sí marque las de dev y qa (0.5, desviación aceptada en el ADR 0027); y medir
durante una semana el volumen de flow logs de prod contra el supuesto de
[`estimacion-de-costos.md`](estimacion-de-costos.md) §1.
Dónde: `modules/network-hub/variables.tf:104` y `modules/network-spoke/variables.tf:115`
(`flow_log_sampling = 1` por defecto); `stages/2-networks/envs/*/terraform.tfvars.example`
(0.5 en dev y qa, 1 en prod).
Si falla: si el costo de prod no se sostiene, bajar el muestreo y reabrir la decisión del ADR
0027.

## 3.8 Apagado fuera de horario (ADR 0028)

Todo lo de esta sección se probó solo con proveedores simulados (`terraform test` del módulo
`off-hours-shutdown`, de `cloud-sql`, `compute-mig` y `gke` y de las raíces que lo usan).

**70. Trabajos de Cloud SQL de punta a punta.**
Qué: que `gcloud scheduler jobs run` de `sql-primary-stop` y `sql-primary-start` termine en 2xx
con el token de la cuenta `<prefix>-<env>-<app>-sched` (el agente de servicio de Cloud Scheduler
queda listo al habilitar la API, según la documentación de autenticación de destinos HTTP), que
la operación de Cloud SQL termine en `DONE` y que la instancia quede en `NEVER` y luego en
`ALWAYS` (`gcloud sql instances describe ... --format="value(settings.activationPolicy,state)"`).
Dónde: `modules/off-hours-shutdown/main.tf:97`.
Si falla: sin indicación en el código. Con 403, revisar el rol personalizado (punto 73) y el
actAs del agente de servicio. El trabajo solo ve la respuesta inicial: una operación que falla
después no se nota en Cloud Scheduler.

**71. Pools de GKE: apagado y encendido en dos pasos.**
Qué: que `setAutoscaling` con `enabled=false` y luego `setSize` con `nodeCount=0` dejen el pool
en 0 nodos; que el encendido devuelva el mínimo y reactive el autoescalado con sus límites; que
`setSize` de un pool regional cuente `nodeCount` por zona (HYPOTHESIS); que los 10 minutos de
`gke_step_minutes` alcancen para que termine la operación del primer paso (si no, los reintentos
cubren unos 7.5 minutos más); y que el plan de `3-workloads` no tenga cambios en los pools ni en
el clúster, ni con el pool en 0 ni después del encendido.
Dónde: `modules/off-hours-shutdown/main.tf:101`, `modules/gke/main.tf:300`.
Si falla: subir `gke_step_minutes` (variable del módulo, hoy fija en la raíz) o ajustar el
`ignore_changes` del recurso `scheduled`.

**72. MIG con el programa de escalado como única señal.**
Qué: que la API acepte una política sin `cpuUtilization` y no le agregue la señal de CPU por
defecto (HYPOTHESIS); que el MIG baje a 0 VM fuera del horario y suba a `mig_min_replicas` al
encender; que el cambio entre señales (encender o apagar `off_hours_shutdown`) reemplace el
autoescalador (se borra y se crea) sin dejar el MIG en un tamaño inesperado; y que el segundo
plan no muestre cambios en el autoescalador.
Dónde: `modules/compute-mig/main.tf:208`.
Si falla: si la API agrega la señal de CPU, el grupo no baja a 0 (la página de escalar a cero
lo exige sin señales); la alternativa es la rechazada en el ADR (trabajos de Cloud Scheduler
con el autoescalador en `OFF` y `resize`).

**73. Rol personalizado `<prefix>OffHoursScheduler`.**
Qué: que `0-bootstrap` cree el rol (lo aplica la persona dueña del proyecto); que
`cloudsql.instances.get`, `cloudsql.instances.update` y `container.clusters.update` se admitan
en roles personalizados de proyecto (HYPOTHESIS) y basten para `instances.patch`,
`setAutoscaling` y `setSize`. Desde el 24 nov 2026 (r2/identidad) el rol lo asigna `1-base` a
la cuenta `-sched` que crea en los entornos de `off_hours_environments`, en el proyecto y sin
condición, así que la cuenta del apagado de dev también podría actuar sobre la instancia o los
pools de otro entorno (§5). Ver también punto 134.
Dónde: `stages/0-bootstrap/custom_roles.tf:92`; `stages/1-base/runtime_accounts.tf:194`.
Si falla: sin indicación en el código. Si un permiso no se admite en roles personalizados, se
cambia por el rol predefinido más chico que lo tenga y se anota en el ADR.

**74. Apagar y volver a encender `enable_off_hours_shutdown`.** Obsoleto por el ADR 0029 (un solo proyecto).
El rol ya no se crea ni se borra con el interruptor: lo crea `0-bootstrap` una vez para todo el
proyecto (punto 73). Desde el 24 nov 2026 la cuenta `-sched` y su rol también son de `1-base`
(`off_hours_environments`, punto 134): apagar el horario en `3-workloads` solo borra sus
trabajos.

**75. `postcondition` de Cloud SQL detenida sin apagado permitido.**
Qué: que con una instancia detenida a mano (`gcloud sql instances patch <instancia>
--activation-policy=NEVER`) y `allow_scheduled_stop = false` el plan falle con el mensaje del
módulo; y que con `allow_scheduled_stop = true` el plan no muestre cambios en
`activation_policy`.
Dónde: `modules/cloud-sql/main.tf:226`.
Si falla: si el plan no falla, la deriva de `activation_policy` en prod deja de detectarse
(ADR 0028, "Qué deja de detectarse"); revisar que `self.settings[0].activation_policy` lea el
valor de la API.

**76. Respaldos de Cloud SQL con la ventana movida al horario encendido.**
Qué: que el respaldo diario de Backup and DR se tome dentro de la ventana que empieza en la
primera hora en punto desde el encendido; qué pasa los días sin horario encendido (fin de
semana): HYPOTHESIS sin confirmar (la página oficial que se encontró es de MySQL) que el
respaldo de una instancia detenida no se toma; y que cambiar la ventana no reemplace el plan de
respaldo ni su asociación (HYPOTHESIS).
Dónde: `stages/3-workloads/envs/*/operations.tf:58`.
Si falla: si los días apagados dejan huecos que el RPO de dev o qa no admite, encender
también el fin de semana (por ejemplo `1-6`) o aceptar el hueco en el ADR.

**77. Apply de `3-workloads` con Cloud SQL detenida.**
Qué: que el plan muestre solo la advertencia de `check "cloud_sql_encendida"`; que un apply
sin cambios en bases ni usuarios pase; y que uno que crea una base o un usuario IAM falle hasta
el encendido (HYPOTHESIS) con un error que se entienda.
Dónde: `stages/3-workloads/envs/*/off_hours.tf:76` (`check "cloud_sql_encendida"`); sin marcador.
Si falla: lanzar el trabajo de encendido (README de la raíz, "Apagado fuera de horario") y
repetir el apply.

**78. Prueba de humo de dev con Cloud SQL detenida.**
Qué: que `gcloud sql instances describe` de una instancia detenida dé
`settings.activationPolicy = NEVER` y `state = RUNNABLE`, como dice la referencia de la API, y
que `TestDevSmoke` falle con el mensaje de `sqlStoppedError` y no por otra causa.
Dónde: `tests/e2e/connectivity_test.go:165` (`sqlStoppedError`); sin marcador.
Si falla: ajustar la detección al campo que devuelva la API y su prueba
`tests/e2e/sql_stopped_test.go`.

**79. Alertas de noche en dev y qa.**
Qué: si la verificación de disponibilidad, la alerta de 5xx y la de consumo del SLO del
balanceador se disparan de noche con Cloud SQL detenida y el MIG en 0 (HYPOTHESIS: sí, si el
backend por defecto es el MIG o la aplicación depende de la base).
Dónde: `modules/observability` (llamado desde `stages/3-workloads/envs/*/operations.tf`); sin
marcador. Los filtros por entorno de esas alertas son el punto 115.
Si falla: propuesta (no construida): silenciar esas alertas en dev y qa fuera del horario, o
apuntar la verificación de disponibilidad a una ruta que no use la base.

**80. Sin deriva de día ni de noche en dev y qa.**
Qué: que `drift.yml` (06:17 en Monterrey, con todo apagado) y un plan de día den código 0 en
`3-workloads/envs/dev` y `qa` con `off_hours_shutdown`; que la salida raíz `off_hours_shutdown`
no cambie; y que el trabajo de recursos no administrados no encuentre nada nuevo por el apagado.
Dónde: `.github/workflows/drift.yml`; `stages/3-workloads/envs/*/outputs.tf`
(`off_hours_shutdown`); sin marcador.
Si falla: agregar a `ignore_changes` el atributo que aparezca y anotarlo en el ADR 0028.

**81. Prueba de integración del módulo `off-hours-shutdown`.**
Qué: correr `TestOffHoursShutdown` (`tests/integration/off_hours_shutdown_test.go`): seis
trabajos habilitados con su horario, zona horaria, método, URI, cuerpo y token; que Cloud
Scheduler no pida una app de App Engine en el proyecto de pruebas y que gcloud devuelva
`httpTarget.body` en base64.
Dónde: `tests/integration/off_hours_shutdown_test.go:20`, `tests/fixtures/off-hours-shutdown/`.
Si falla: corregir la prueba o el módulo según lo que devuelva la API.

## 3.9 Agregados por el flujo de destroy

Del 23 nov 2026, con `destroy.yml` ([`pipeline.md`](pipeline.md) §1.5), actualizados al
proyecto único el 24 nov 2026: el flujo destruye `3-workloads/envs/<env>` y, con `incluir_red`,
el spoke `2-networks/envs/<env>`; no borra proyectos.

**85. Primer destroy de dev con `destroy.yml` (HYPOTHESIS).**
Qué: que el flujo destruya `3-workloads/envs/dev` (y, con `incluir_red`, `2-networks/envs/dev`)
y el trabajo de huérfanos salga con 0; que Cloud Asset devuelva `labels` y, para las cuentas de
servicio, `additionalAttributes.email` (lo que usa `destroy-orphans.py` para reconocer lo del
entorno); cuánto tarda el índice en dejar de listar lo destruido (el trabajo lista hasta
`ORPHAN_ATTEMPTS` = 3 veces, con `ORPHAN_WAIT_SECONDS` = 300 entre una y otra); que el plan de
destrucción de cada raíz dé la misma huella en `plan` y en `destroy` (como el punto 48); y que
GitHub rechace por API un valor de `entorno` fuera de la lista (`gh workflow run destroy.yml
--ref main -f entorno=prod -f confirmacion=prod`; si GitHub lo acepta, lo rechaza el trabajo
`pedido de destrucción`). Que el listado traiga el proyecto mismo es el punto 118. Desde el
24 nov 2026 (r2/pipeline) el script también reconoce los restos de GKE por la regla "contiene
`<prefix>-<env>-`" y avisa de los que no puede atribuir: ver también puntos 140 y 141.
Dónde: `.github/workflows/destroy.yml:224`, `scripts/destroy-orphans.py:109`,
`scripts/destroy-plan-check.py`; `_terraform-root.yml` con `destroy: true`.
Si falla: un recurso que GCP deja a propósito y sale como huérfano: agregar la regla en
`scripts/destroy-orphans.py` con su motivo y su fuente, y su caso en `scripts/selftest.sh`. Si el
índice tarda más, subir `ORPHAN_ATTEMPTS` u `ORPHAN_WAIT_SECONDS` en `destroy.yml` o volver a
lanzar el flujo (las raíces vacías se saltan y solo corre la búsqueda).
Verificado en parte el 2026-12-02 con `destroy.yml` (46981969680): el flujo destruyó
`3-workloads/envs/dev` (28 recursos) y los trabajos `plan -destroy` y `destroy` de la raíz
pasaron; Cloud Asset trajo lo que `destroy-orphans.py` necesita para reconocer 46 recursos
esperados. Los dos primeros listados (a los 0 y 5 min) dijeron "quedan recursos" sin decir cuáles
(el flujo de entonces mandaba esa salida a `/dev/null`; desde el PR #18 cada intento la escribe en
el registro, `destroy.yml:243`); en el tercero, a los 11 min, solo quedaba una entrada. No se
probó `entorno=prod` por API.
Falló el 2026-12-02 la salida con 0 del trabajo de huérfanos: `HUERFANO
sqladmin.googleapis.com/BackupRun .../instances/bnt-dev-data-sql-usc1/backupRuns/<id> [RUNNING]`.
No es un recurso que GCP deje por su cuenta: el módulo de entonces (`modules/cloud-sql/main.tf:83`
antes del PR #18) fijaba `retain_backups_on_delete = true` en todos los entornos, y
`gcloud sql backups list` mostró el
respaldo automático de dev con `INSTANCE_DELETION_TIME`. Se borró a mano con el sí del dueño
(`gcloud sql backups delete`); la entrada `sqladmin.googleapis.com/Backup` de Cloud Asset se fue
en menos de un minuto, la de `BackupRun` no (sin `updateTime`), y `gh run rerun --failed`
(intento 2, de 01:37 a 01:48 UTC del 3 dic) siguió en rojo solo por ella.
Propuestas de ese día: `retain_backups_on_delete = var.environment == "prod"` en el módulo
(dev y qa no conservarían respaldos al destruirse; necesita un `apply.yml` antes del destroy), y
en `destroy-orphans.py` contrastar un `BackupRun` con `gcloud sql backups list` antes de llamarlo
huérfano, con su caso en `selftest.sh`.
Arreglo integrado a `main` con el PR #18 (`2da03a1`), sin aplicar:
`retain_backups_on_delete = var.environment == "prod"` en `modules/cloud-sql/main.tf:15`;
`destroy-orphans.py --sql-backups` separa como "entrada atrasada" (línea `ATRASADO`, sin hacer
fallar) el `BackupRun` o `Backup` que la API de Cloud SQL ya no lista, y deja como huérfano el
que sí lista o el que no pudo contrastar; `destroy.yml` pasa la lista de la API
(`gcloud sql backups list`, `destroy.yml:237`) y escribe en el registro lo que quedaba en cada
intento. Marcador nuevo: `modules/cloud-sql/main.tf:12` (el plan de qa muestra una actualización
en sitio de `settings.retain_backups_on_delete` de `true` a `false`, sin reemplazo ni reinicio, y
el de prod no muestra cambios). Dev se destruyó antes del arreglo: su próxima instancia nace con
`false`.
Verificado el 2026-12-03 con `destroy.yml` (ejecución 47052353779): destroy de dev en 10.4 min (06:44:28Z a 06:54:52Z) con la búsqueda de huérfanos en verde; cada intento imprime lo que quedaba (punto 11).

**86. Bóveda de Backup and DR en el destroy.**
Qué: con `enable_backup = true` (ejemplos de dev y qa), la bóveda tiene retención forzada de 30
días. Según la
[documentación de la bóveda](https://docs.cloud.google.com/backup-disaster-recovery/docs/concepts/backup-vault),
ningún respaldo se borra antes y, desde el 1 nov 2026, Backup and DR pone un gravamen (lien) en el
proyecto que tenga respaldos retenidos. El destroy ya no borra el proyecto, así que el gravamen
no lo frena; lo que puede fallar es borrar la bóveda. Según el esquema de google 6.50.0,
`ignore_inactive_datasources` permite borrar una bóveda "sin respaldos, pero con fuentes de datos
vacías"; el módulo no lo fija, así que una bóveda que tuvo respaldos podría no borrarse aunque ya
estén vencidos (HYPOTHESIS). Comprobar: destroy de `3-workloads` con una bóveda sin respaldos
(pasa), con respaldos (falla en la bóveda, el resto se borra) y después de vencidos.
Dónde: `modules/backup-dr/main.tf:21` (marcador) y `:34`;
`stages/3-workloads/envs/*/operations.tf:51` (`retention_days = 30`); `destroy-plan-check.py` lo
avisa con `backup_count`.
Si falla: para la prueba de destroy, desplegar dev con `"enable_backup": false`. Propuesta no
construida: `ignore_inactive_datasources` por variable del módulo, en `true` fuera de prod,
aplicado antes del destroy.

**87. Conexión de Private Service Access en el destroy de `2-networks/envs/<env>`.**
Qué: según la
[documentación de PSA](https://docs.cloud.google.com/vpc/docs/configure-private-services-access),
después de borrar una instancia de Cloud SQL el servicio espera cuatro días antes de liberar sus
recursos, y la conexión no se borra mientras tanto. Por eso `destroy.yml` solo destruye el spoke
con `incluir_red` y sugiere hacerlo días después, en otra ejecución (HYPOTHESIS en el flujo).
Comprobar el mensaje de error, que volver a lanzar `destroy.yml` con `incluir_red` pasado el
plazo complete el destroy, y si Memorystore y Filestore tienen una espera parecida.
Dónde: `modules/network-spoke/main.tf:160`; `.github/workflows/destroy.yml:10`.
Si falla: volver a lanzar `destroy.yml` con `incluir_red` después del plazo (`3-workloads`, ya
vacía, se salta). Alternativa no construida: `deletion_policy = "ABANDON"` en
`google_service_networking_connection` (según el esquema de google 6.50.0, Terraform deja de
administrarla y la conexión sigue existiendo); dejaría el peering de servicios vivo y no se sabe
si la red se puede borrar con él (HYPOTHESIS).

**88. Recrear un entorno después del destroy.** Obsoleto por el ADR 0029 (un solo proyecto).
El destroy ya no borra proyectos: no hay ID de proyecto que reutilizar ni `project_suffix`. Lo
que podría no reutilizarse de inmediato es el nombre de una instancia de Cloud SQL borrada
(punto 116) y, sin comprobar, el de un bucket (punto 89).

**89. Bucket de la aplicación sin `force_destroy`.**
Qué: `module.storage` de `3-workloads` no pasa `force_destroy` (por defecto `false`); si el
bucket tiene objetos (también versiones no actuales), el destroy de `3-workloads` falla en él, y
nadie del equipo puede vaciarlo (las personas tienen solo lectura). Se espera, sin verlo en GCP,
que un entorno recién desplegado no tenga objetos (HYPOTHESIS).
Dónde: `stages/3-workloads/envs/*/data.tf:109`; `modules/storage/variables.tf:201`;
`destroy-plan-check.py` lo avisa.
Si falla: propuesta no construida: `force_destroy = var.environment != "prod"` en la raíz (el
módulo ya lo prohíbe en prod), aplicado antes del destroy.
Verificado el 2026-12-02 con `destroy.yml` (46981969680): el bucket de la aplicación de dev, sin
objetos, se borró sin `force_destroy` (`module.storage.google_storage_bucket.this: Destruction
complete`). Con objetos sigue sin probarse.

## 3.10 Agregados por el rediseño a un solo proyecto (24 nov 2026)

Del 24 nov 2026, con el rediseño del ADR 0029. Salen de los reportes de construcción de los
cuatro bloques (base, redes, cargas y pipeline), de los marcadores nuevos del código y de la
revisión de la documentación. Todo es HYPOTHESIS hasta el primer apply. Lo que esos reportes
señalaron y ya tenía un punto se agregó a ese punto:

| Tema | Punto |
|---|---|
| Agente de Cloud Storage consultado con el ID del proyecto | 13 (y 27, obsoleto) |
| Notificación de SCC de proyecto, opcional | 2, 23 y 34 |
| Contactos esenciales en el proyecto | 57 |
| Política de firewall de red de `onprem-sim` en lugar de la jerárquica | 7 y 36 |
| Cuotas compartidas por los entornos | 9 |
| Destroy sin borrar proyectos; la red solo con `incluir_red` | 11, 85, 86, 87 y 88 |
| Cuenta `tf-read` en lugar de la cuenta de auditoría creada a mano | 50 |
| Rol del apagado creado en `0-bootstrap` | 73 y 74 |
| Lista de permitidos global de Binary Authorization | 42 |
| Namespace `<app>-<env>` de Workload Identity | 46 |
| Validación de `applications` en `1-base` distinta de la de `3-workloads` | 26 |

**90. Etiqueta de protección en un proyecto sin organización.**
Qué: que la llave de etiqueta `<prefix>-proteccion` con padre `projects/<id>` y su valor
`etapa-0` se creen en un proyecto sin organización (HYPOTHESIS del ADR 0029 §5) y que la persona
de la etapa 0 pueda ligarla (`tagUser` sobre el valor y `createTagBinding` sobre cada recurso).
Dónde: `stages/0-bootstrap/deny_policy.tf:143`; interruptor `enable_protection_tags`.
Si falla: `enable_protection_tags = false`: la protección queda en que ninguna cuenta tiene
`storage.admin` sin condición, `serviceAccountAdmin` ni `projectIamAdmin` sin condición (lo dice
el código, ADR 0029 §5); la regla sin etiqueta de la denegación sigue (punto 93).

**91. Etiqueta en el bucket y el llavero del estado, y herencia en la llave.**
Qué: que el bucket y el llavero del estado acepten el enlace de etiqueta con ubicación y que la
llave `state` herede la etiqueta de su llavero (las etiquetas no se admiten en llaves sueltas; la
herencia es HYPOTHESIS). Comprobar con `gcloud resource-manager tags bindings list --effective`.
Dónde: `stages/0-bootstrap/deny_policy.tf:165`.
Si falla: sin indicación en el código. Sin herencia, la llave queda fuera de la regla con
etiqueta y la protege solo que ninguna cuenta del pipeline tiene KMS sobre el llavero del estado
(`kms_not_bootstrap`, `stages/0-bootstrap/service_accounts.tf:68`).

**92. Formato del enlace de etiqueta de las cuentas del pipeline.**
Qué: que el enlace acepte `//iam.googleapis.com/projects/<id>/serviceAccounts/<id único>` para
las nueve cuentas (ocho de raíz y `tf-read`).
Dónde: `stages/0-bootstrap/deny_policy.tf:184`.
Si falla: sin indicación en el código; probar con el correo de la cuenta en lugar del ID único y
repetir el apply de la etapa 0 (propuesta).

**93. Política de denegación del proyecto.**
Qué: que la persona de la etapa 0 tenga `roles/iam.denyAdmin` en el proyecto (el rol `owner` no
lo incluye), que la API de denegación acepte el proyecto como padre y que las reglas
funcionen: con la etiqueta, `tf-wl-dev` recibe un rechazo al intentar `getIamPolicy` o
`setIamPolicy` sobre `tf-base` (prueba que propone el código); sin etiqueta, ninguna cuenta del
pipeline puede crear llaves de cuentas de servicio, cambiar el pool o el proveedor de WIF, crear
o cambiar roles personalizados ni borrar el proyecto y, desde el 24 nov 2026, tampoco pedir
tokens ni firmas de cuentas de servicio (punto 127) ni cambiar los servicios habilitados (punto
154). La política tiene cuatro reglas desde la re-revisión: la de valores de secretos y la de
llaves para todos (punto 155) se suman a las dos de arriba (ADR 0029 §5). Reemplaza al punto 32.
Dónde: `stages/0-bootstrap/deny_policy.tf:200`; interruptor `enable_deny_policy`.
Si falla: sin indicación en el código. Sin `denyAdmin`, darlo a la persona en el proyecto y
repetir (runbook 01); si la API no acepta el proyecto, `enable_deny_policy = false` y la
protección queda como en el punto 90 (propuesta).

Falló el 2026-12-01 con `gcloud projects add-iam-policy-binding <ID> --member="user:<correo>" --role="roles/iam.denyAdmin"` (como `owner`, en un proyecto sin organización): `INVALID_ARGUMENT: Role roles/iam.denyAdmin is not supported for this resource.` Tampoco lo sustituye un rol personalizado: `gcloud iam list-testable-permissions //cloudresourcemanager.googleapis.com/projects/<ID> --filter="name:iam.denypolicies"` da `NOT_SUPPORTED` para `create`, `update`, `delete` y `replace`. La documentación de Google pide Deny Admin sobre la organización ([deny-access](https://docs.cloud.google.com/iam/docs/deny-access), consultada el 2026-12-01). Sin organización nadie puede crear la política: la etapa 0 se aplica con `enable_deny_policy = false` y la protección queda como en el punto 90.

**94. Agentes de servicio creados en la etapa 0.**
Qué: que `generateServiceIdentity` acepte cada servicio de `service_identity_services`
(Artifact Registry, Filestore, Backup for GKE, Pub/Sub, Memorystore, Secret Manager y Cloud SQL)
y que los agentes de `container`, `compute` y `run` existan justo después de habilitar sus APIs,
antes de que `1-base` les dé permisos sobre las llaves.
Dónde: `stages/0-bootstrap/main.tf:77`.
Si falla: agregar a la lista el servicio cuyo agente falte (lo dice el código).

**95. Cuenta de Compute por defecto sin `roles/editor`.**
Qué: que `google_project_default_service_accounts` con `DEPRIVILEGE` le quite `roles/editor` sin
borrarla (`gcloud projects get-iam-policy`) y que ninguna carga la use. Va en `0-bootstrap` y no
en `1-base`, como decía el ADR 0029 §4: quitar un rol básico necesita `setIamPolicy` sin
condición, y ninguna cuenta del pipeline lo tiene.
Dónde: `stages/0-bootstrap/main.tf:136`.
Si falla: sin indicación en el código; quitar el rol a mano con la persona dueña del proyecto y
anotarlo (propuesta).

**96. Presupuesto filtrado al proyecto.**
Qué: que el filtro `projects/<número>` limite el presupuesto (`budget_amount`) al proyecto y que
los avisos lleguen por correo a los administradores de la cuenta de facturación. Lo aplica la
persona de la etapa 0, con `roles/billing.costsManager` en la cuenta de facturación.
Dónde: `stages/0-bootstrap/main.tf:275`.
Si falla: sin indicación en el código; crear el presupuesto en la consola de facturación con los
mismos umbrales (propuesta).

**97. Roles de proyecto de cada cuenta del pipeline.**
Qué: que cada raíz aplique con su cuenta y su lista de roles (`base_roles`, `hub_roles`,
`net_env_roles` y `workloads_roles`). Los roles de proyecto de las cuentas del pipeline solo los
da `0-bootstrap` (ADR 0029 §3) y su mínimo privilegio es HYPOTHESIS hasta el primer apply de
cada raíz. Desde el 24 nov 2026 (r2/identidad) `workloads_roles` ya no trae roles de cuentas de
servicio, de etiquetas ni de IAM de proyecto (puntos 131 y 136).
Dónde: `stages/0-bootstrap/service_accounts.tf:11` (listas en las líneas 141 a 224).
Si falla: agregar el permiso que falte con el rol predefinido más chico, en `0-bootstrap` y
nunca en la raíz (lo dice el código), y volver a aplicar la etapa 0 a mano.
Verificado en parte el 2026-12-02 con `apply.yml` (46933340320, 46941537473 y 46965091280): las
ocho cuentas de raíz aplicaron el escenario B con los roles de `0-bootstrap`, sin cambiar la
etapa 0. El único permiso que faltó, leer la imagen para Cloud Run (punto 42), se dio en `1-base`
sobre los repositorios de cada entorno (PR #13), no como rol de proyecto. GKE, MIG, Filestore,
Memorystore, Backup and DR y el balanceador interno no se desplegaron: sus roles siguen sin
probar.

**98. `storage.buckets.create` con la condición de prefijo.**
Qué: que `storage.admin` condicionado a `projects/_/buckets/<prefix>-<dominio>-` deje crear el
bucket nuevo, es decir, que el permiso se evalúe con el nombre del bucket y no sobre el
proyecto. Afecta al bucket de logs de `1-base` (`common`) y al de la aplicación de
`3-workloads` (`<env>`).
Dónde: `stages/0-bootstrap/service_accounts.tf:72`.
Si falla: agregar a la condición la cláusula
`resource.type == "cloudresourcemanager.googleapis.com/Project"` (lo dice el código).
Verificado el 2026-12-02 con `apply.yml`: con `storage.admin` condicionado por prefijo, `tf-base`
creó el bucket de logs `bnt-common-ops-audit-logs-<sufijo>` (46929070967) y cada `tf-wl-<env>`
el bucket de su aplicación `bnt-<env>-data-app-usc1-<sufijo>` (dev en 46933340320, qa y prod en
46941537473).

**99. Condición de llaves y secretos por entorno.** Resuelto en el código el 2026-11-24 (r2/identidad): `tf-wl-<env>` ya no asigna IAM de secretos ni de llaves.
Era: que `tf-wl-dev` pudiera dar `secretAccessor` sobre un secreto `<prefix>-dev-` y no sobre uno
de prod, con un rol condicionado por nombre (`kms_secret_env`, rol `TfKmsSecretIamGranter`).
Ahora: el rol y la condición ya no existen. `1-base` da `secretAccessor` secreto por secreto a
las cuentas `workload` y `run` de cada entorno (`stages/1-base/runtime_accounts.tf`), así que no
queda condición por nombre que verificar. Lo que queda por comprobar de esas cuentas está en los
puntos 131 a 135.

**100. Roles de las cuentas de red.**
Qué: que el hub (`tf-net`: VPN, DNS, `onprem-sim` y sus políticas de firewall de red) y cada
spoke (`tf-net-<env>`: PSA, etiquetas seguras, política de firewall de red, la zona adjunta a la
VPC hub) apliquen con `net_roles` y `net_env_roles`; en particular, que `compute.securityAdmin`
alcance para crear, asociar y cambiar las políticas de firewall de red globales, que
`servicenetworking.networksAdmin` alcance para la conexión de PSA y que el rol personalizado
`TfNetworkTagManager` (en lugar de `tagAdmin` desde el 24 nov 2026) alcance para las etiquetas
seguras del spoke y su IAM en un proyecto sin organización. El hub, con `onprem_dns_vm = true`,
también tiene `compute.instanceAdmin.v1` (punto 128).
Dónde: `stages/0-bootstrap/service_accounts.tf:229`; tablas de roles de
`stages/2-networks/README.md` y `stages/2-networks/envs/*/README.md` (marcadores en los README).
Si falla: como el punto 97.
Verificado en parte el 2026-12-02 con `apply.yml`: el hub (36 recursos: VPN, DNS, `onprem-sim` y
sus políticas de firewall de red; 46933340320) y los tres spokes (43 cada uno: PSA, etiquetas
seguras y su IAM, política de firewall de red y zonas; dev en 46933340320, qa y prod en
46941537473) aplicaron con `net_roles` y `net_env_roles`. Sin la VM DNS (`onprem_dns_vm =
false`), el rol del punto 128 no se usó.

**101. `policyEditor` sobre la política de acceso.** Resuelto en el código el 2026-11-24 (r2/identidad): ninguna cuenta del pipeline recibe roles de la política de acceso.
Era: que la persona de la etapa 0 pudiera dar `roles/accesscontextmanager.policyEditor` a
`tf-base` sobre la política, para que `1-base` creara el perímetro.
Ahora: el perímetro lo crea la persona en `0-bootstrap` (`stages/0-bootstrap/org.tf`) y
`tf-base` no tiene roles de organización ni de la política de acceso. Lo que queda por comprobar
es el punto 126.

**102. `attribute.environment` en trabajos sin entorno de GitHub.** Resuelto en el código el 2026-11-24 (r2/identidad): el mapeo da `'none'` cuando falta la afirmación.
Era: que el mapeo de `attribute.environment` no fallara cuando el token no trae la afirmación
`environment` (trabajos `plan`, `drift.yml`) y que esos trabajos solo obtuvieran `tf-read`.
Ahora: `attribute.environment` y `attribute.deploy` leen `environment` y `job_workflow_ref` solo
después de comprobar que están (`'<afirmación>' in assertion`) y si no dan `'none'`; las cuentas
de escritura se toman por `attribute.deploy`, no por `attribute.environment`
(`stages/0-bootstrap/wif.tf`). Lo que queda por comprobar en GCP es el punto 124.

**103. Agentes de servicio antes del permiso sobre las llaves.**
Qué: que cada agente exista antes de recibir `cryptoKeyEncrypterDecrypter` en `1-base` (los
crea `0-bootstrap` o aparecen al habilitar la API) y pueda cifrar con su llave. Los agentes son
uno por proyecto: el de Cloud SQL, por ejemplo, recibe permiso sobre las llaves de los tres
entornos (riesgo aceptado, ADR 0029 §9).
Dónde: `stages/1-base/kms.tf:70`.
Si falla: ver punto 94; si es propagación de IAM, repetir el apply (propuesta).
Verificado el 2026-12-02 con `apply.yml`: `1-base` dio a los agentes el permiso sobre sus llaves
(46929070967 y 46933340320) y con esas llaves se crearon los repositorios de Artifact Registry
(punto 41), el bucket de logs, los buckets de las aplicaciones y las tres instancias de Cloud SQL
(46933340320 y 46941537473), sin errores de permiso de KMS.

**104. `tagUser` para nodos y VM.** Resuelto en el código el 2026-11-24 (r2/identidad): los permisos de etiquetas cambiaron de lugar.
Era: que `roles/resourcemanager.tagUser` en el proyecto, que daba `1-base` (`stages/1-base/iam.tf`)
al agente de GKE y a `<número>@cloudservices`, junto con el `tagUser` de proyecto de
`tf-wl-<env>`, bastaran para crear la plantilla del MIG y los pools de GKE con las etiquetas
seguras `lb_backend` e `iap_ssh` del spoke.
Ahora: el `tagUser` de proyecto del agente de GKE y de `<número>@cloudservices` lo da
`0-bootstrap` (punto 137); `tf-wl-<env>` ya no tiene `tagUser` de proyecto: el spoke le da
`tagUser` solo sobre sus valores y al agente de GKE `tagHoldAdmin` (punto 136).

**105. Proyecto de cuota de `1-base`.**
Qué: que todas las APIs que usa `1-base` acepten el proyecto como proyecto de cuota, con
`serviceusage.serviceUsageConsumer` de `0-bootstrap`.
Dónde: `stages/1-base/providers.tf:4`.
Si falla: sin indicación en el código.
Verificado el 2026-12-02 con `apply.yml` (46929070967 y 46933340320): `1-base` aplicó sus 203
recursos con el proyecto como proyecto de cuota; ningún error de proyecto de cuota (los únicos
errores fueron los del punto 28).

**106. Dominios permitidos y agentes de servicio.**
Qué: solo con organización y `directory_customer_id`: que los agentes de servicio de Google
(Logging, Cloud Storage, GKE) sigan recibiendo roles con `iam.allowedPolicyMemberDomains` activa
y que la restricción no rechace los `principalSet://` de WIF. Desde el 24 nov 2026 la política la
aplica la persona en `0-bootstrap`: ver también punto 125.
Dónde: `modules/org/main.tf:56`.
Si falla: sin indicación en el código.

**107. Política de organización con padre proyecto.** Resuelto en el código el 2026-11-24 (r2/identidad): ninguna cuenta del pipeline tiene `orgpolicy.policyAdmin`.
Era: que `tf-base` creara las políticas con padre `projects/<id>` con
`roles/orgpolicy.policyAdmin`, que `0-bootstrap` le daba en la organización cuando había
`org_id` (alcanzaba a toda la organización).
Ahora: las políticas las aplica la persona de la etapa 0 (`stages/0-bootstrap/org.tf`) y
`tf-base` no tiene roles de organización. El marcador del módulo
(`modules/org/main.tf:67`) sigue: lo que queda por comprobar es el punto 125.

**108. Exclusión del sink y escritura con CMEK.**
Qué: que la exclusión `bucket-de-logs` descarte los registros de acceso a datos del propio
bucket de logs (sin ella, cada escritura del sink se volvería a exportar) y que la identidad del
sink de proyecto escriba en el bucket con CMEK. El sink exporta `logName:"cloudaudit.googleapis.com"`.
Dónde: `modules/log-export/main.tf:96`; `stages/1-base/main.tf:129`.
Si falla: sin indicación en el código.

**109. Perímetro en dry-run sin `status`.**
Qué: solo con `access_policy_id`: que la API acepte el perímetro solo con `spec` (dry-run) y que
el cambio a forzado se aplique en un solo plan (hoy no se usa: el código lo deja en dry-run).
Dónde: `modules/vpc-sc/main.tf:42`.
Si falla: sin indicación en el código.

**110. Etiquetas seguras con padre proyecto.**
Qué: que las llaves de etiqueta segura de cada spoke (`lb_backend`, `iap_ssh`), con padre el
proyecto y `purpose_data` `network = "<proyecto>/<red>"`, se creen y se puedan usar en las
reglas de la política de firewall de red en un proyecto sin organización (HYPOTHESIS del ADR
0029 §6).
Dónde: `modules/firewall/main.tf:25`.
Si falla: sin indicación en el código; alternativa: reglas por cuenta de servicio de destino en
lugar de etiquetas (propuesta).
Verificado en parte el 2026-12-02 con `apply.yml` (dev en 46933340320, qa y prod en
46941537473): cada spoke creó las llaves `lb_backend` e `iap_ssh` con padre el proyecto
(`google_tags_tag_key.this[...]: Creation complete`, `tagKeys/<id>`), sus valores, su IAM y las
reglas de su política de firewall de red que las usan como `target_secure_tags`. Sin VM, que las
reglas filtren tráfico por etiqueta no se probó.

**111. Una conexión de PSA por spoke.**
Qué: que cada VPC spoke del mismo proyecto tenga su propia conexión de `servicenetworking` con su
rango (la guía de PSA no lo dice para varias VPC de un proyecto) y que Cloud SQL, Memorystore y
Filestore de cada entorno se creen sobre la suya.
Dónde: `modules/network-spoke/main.tf:160` (el mismo marcador cubre el destroy, punto 87).
Si falla: sin indicación en el código.
Verificado el 2026-12-02 con `apply.yml`: cada spoke creó su rango y su conexión de
`servicenetworking` (tres `google_service_networking_connection`) y la instancia de Cloud SQL de
cada entorno se creó sobre la suya (dev en 46933340320, qa y prod en 46941537473); la Connectivity
Test de dev a su instancia dio `REACHABLE`. Memorystore y Filestore no se desplegaron.

**112. VPN, BGP y DNS entrante con la política del hub.**
Qué: que los túneles y las sesiones BGP suban con la política de firewall de red de la VPC hub
(denegación por defecto) y que esa denegación no corte las consultas de on-premises a
`dns_inbound_forwarder_ips`.
Dónde: `stages/2-networks/firewall.tf:22`; `stages/2-networks/README.md` (marcador en el README).
Si falla: agregar una regla `allow` desde `onprem_cidrs`, TCP y UDP 53 (lo dice el código).
Verificado en parte el 2026-12-02 con `apply.yml` (46933340320, hub): con la política de la VPC
hub se crearon dos gateways de HA VPN, cuatro túneles y cuatro sesiones BGP, y la traza de la
prueba de humo de dev llegó a un túnel (punto 6). Las consultas de on-premises al DNS entrante no
se probaron.
Verificado el 2026-12-02 con `gcloud compute vpn-tunnels list` (21:52 UTC): los cuatro túneles en
`ESTABLISHED`; y con `gcloud compute routers get-status <router> --region us-central1` (22:12 UTC):
en el router del hub, las dos sesiones BGP con on-premises en `UP` / `Established`, con 1 ruta
aprendida cada una; en el de `onprem-sim`, las dos en `UP` / `Established`, con 5 rutas
aprendidas cada una. La política de firewall de red del hub no impide que suban.

**113. Zona del entorno adjunta a la VPC hub.**
Qué: que `tf-net-<env>` pueda adjuntar la zona del entorno a la VPC hub del mismo proyecto
(`dns.networks.bindPrivateDNSZone`, con `dns.admin` de proyecto) y que on-premises la resuelva
por el reenvío entrante del hub.
Dónde: `stages/2-networks/envs/*/dns.tf:63`.
Si falla: sin indicación en el código.
Verificado en parte el 2026-12-02 con `apply.yml` (dev en 46933340320, qa y prod en
46941537473): el apply de cada spoke, que crea la zona del entorno adjunta a la VPC hub, terminó
en verde. Que on-premises la resuelva no se probó.

**114. Cuentas nuevas usables en el mismo apply.** Resuelto en el código el 2026-11-24 (r2/identidad): las cuentas de ejecución las crea `1-base`, en un apply anterior.
Era: que las cuentas de ejecución y la `-sched`, que creaba `3-workloads` en el mismo apply que
las usaba (nodos de GKE, plantilla del MIG, Cloud Run, usuarios IAM de Cloud SQL y trabajos de
Cloud Scheduler), se pudieran usar sin errores de propagación.
Ahora: las crea `1-base` (`stages/1-base/runtime_accounts.tf`) y `3-workloads` solo las lee de
`runtime_service_accounts`; la propuesta del bloque base quedó construida. Lo que queda por
comprobar es el punto 131.

**115. Filtros de Monitoring por entorno.**
Qué: que Cloud Monitoring acepte `starts_with()` sobre `url_map_name`, `cluster_name` y
`database_id`, y `metadata.user_labels.env` en `gce_instance`, en alertas, SLO y tablero, y que
cada entorno vea solo sus series (las de los tres entornos están en el mismo proyecto).
Dónde: `modules/observability/main.tf:13`.
Si falla: sin indicación en el código.
Verificado en parte el 2026-12-02 con `apply.yml`: Cloud Monitoring aceptó las alertas, el SLO,
el servicio y el tablero de `observability` de los tres entornos (46933340320 y 46941537473) y,
con el balanceador encendido en dev y prod, los cambiaron (46965091280). Que cada entorno vea
solo sus series no se revisó.

**116. Nombre de la instancia de Cloud SQL al recrear un entorno.**
Qué: el nombre de una instancia borrada no se puede reutilizar de inmediato (HYPOTHESIS del
código: hasta una semana); recrear un entorno después del destroy necesita otro
`sql_instance_name`. Comprobar el plazo y el error. Reemplaza al punto 88.
Desde el PR #18 (`2da03a1`) la descripción de la variable dice lo contrario, con fuente: el
nombre de una instancia borrada se puede reutilizar de inmediato (documentación de Cloud SQL,
"Delete instances", consultada el 2026-12-03 según el código). Queda por ver al recrear dev con
`sql_instance_name = "sql"`.
Dónde: `stages/3-workloads/envs/*/variables.tf:495`.
Si falla: cambiar `sql_instance_name` en `GCP_TFVARS_JSON` (por ejemplo `sql2`; lo dice el
código).

**117. Misma huella con `tf-read` y con la cuenta de la raíz.**
Qué: que el plan con la cuenta de lectura y el del apply con la cuenta de la raíz den la misma
huella; una fuente de datos que dependa de la identidad la cambiaría en cada ejecución.
Dónde: `.github/workflows/_terraform-root.yml:36`; punto 48.
Si falla: sin indicación en el código; buscar en `plan.json` el atributo que cambia y quitar o
fijar la fuente de datos (propuesta).
Verificado el 2026-12-02 con `apply.yml` (46929070967) en `1-base`: el plan de `tf-read` (contra un
estado vacío local, porque la raíz no tenía estado) y el del apply con `tf-base` dieron la
misma huella (`Huella igual a la revisada: 5474bef3...`, `Plan: 203 to add`). Falta en las
demás raíces.
Verificado el 2026-12-02 en las demás raíces: el trabajo `apply` dio "Huella igual a la revisada"
en `1-base` otra vez, el hub, el spoke y las cargas de dev (46933340320); en el hub, las cargas
de dev y los spokes y las cargas de qa y prod (46941537473); y en las cargas de dev y prod con
Cloud Run y con los dominios (46965091280 y 46971274044).

**118. Cloud Asset lista el proyecto mismo.**
Qué: que `gcloud asset search-all-resources --scope=projects/<ID>` traiga el propio proyecto (si
no, `unmanaged-resources.py` y `destroy-orphans.py` salen con 2 en cada corrida) y que la cuota
de la API alcance con `tf-read`.
Dónde: `.github/workflows/drift.yml:270`, `scripts/unmanaged-resources.py:61`,
`.github/workflows/destroy.yml:224`.
Si falla: sin indicación en el código; ajustar la comprobación de los scripts al resultado de la
API, con su caso en `scripts/selftest.sh` (propuesta).
Verificado el 2026-12-02 con `drift.yml` (46974125950, trabajo `recursos no administrados
(proyecto)`, con `tf-read`): el listado trae el proyecto mismo (el script no salió con 2) y la
cuota de la API alcanzó (438 recursos, punto 49). `destroy-orphans.py` no ha corrido.

**119. Cuotas del proyecto de pruebas.**
Qué: que las cuotas del proyecto de pruebas (redes, routers, IP por región) alcancen para las
pruebas de Terratest en paralelo (`go test -parallel`).
Desde el 24 nov 2026 (r2/pipeline) `scripts/terratest-project-check.py` impide usar el proyecto
de la landing zone como proyecto de pruebas, así que este consumo no se suma al del punto 9.
Dónde: `tests/helpers/project.go:70`; `tests/README.md` (marcador de las cuotas).
Si falla: bajar `-parallel` o pedir cuota (propuesta).

**120. Binary Authorization en las pruebas.**
Qué: que el patrón con `*` final (`us-docker.pkg.dev/cloudrun/container/hello*` en
`binary_authorization_allowlist_patterns` de `1-base`) admita la etiqueta `:latest` en la prueba
de extremo a extremo, y que la política del proyecto de pruebas no bloquee la imagen del fixture
de Cloud Run. Desde el 24 nov 2026 (r2/pipeline) Terratest no corre en el proyecto de la landing
zone (`scripts/terratest-project-check.py` y `RequireProjectEnv` de `tests/helpers`), así que
la política de `1-base` solo cuenta en la prueba de extremo a extremo.
Dónde: `tests/helpers/env.go:60`; `tests/README.md` (marcador del `*` final);
`tests/fixtures/cloud-run/main.tf:88`.
Si falla: publicar la imagen en un repositorio del proyecto y apuntar `cloud_run_image` a él
(propuesta).

**121. Ramas de despliegue de los entornos de GitHub.**
Qué: que los cuatro entornos (`common`, `dev`, `qa` y `prod`) tengan "Deployment branches:
main" y que eso funcione como segunda barrera: desde el 24 nov 2026 (r2/identidad) la primera
es `attribute.deploy`, que da `'none'` a un token con `ref` distinta de `refs/heads/main`
(punto 123). Un trabajo de una rama distinta de `main` que declare el entorno no debe obtener el
token de la cuenta (HYPOTHESIS: que GitHub no empiece ese trabajo). Comprobar con una rama de
prueba que declare `environment: dev`.
Dónde: configuración de los entornos en [`pipeline.md`](pipeline.md); principales de WIF en
`stages/0-bootstrap/service_accounts.tf:360` a `:363` (`wif_environment_principal`); ADR 0029 §3.
Si falla: con `attribute.deploy`, una rama distinta de `main` sigue sin obtener las cuentas de
escritura; sin la regla de GitHub queda una sola barrera. No encender `GCP_ENABLED` hasta
configurarla (propuesta).

**122. `tf-read` lee los estados de todas las raíces.**
Qué: `tf-read` tiene `objectViewer` sin condición sobre todo el bucket de estado, y la toma por
WIF cualquier trabajo del repositorio (`attribute.repository_id`, sin entorno ni rama). Los
estados pueden tener valores sensibles: el secreto compartido de la VPN en el estado del hub
(ADR 0006) y lo que los proveedores guarden en claro. Comprobar qué estados tienen valores
sensibles (`terraform show -json` de cada raíz) y decidir si se acepta. El alcance de `tf-read`
no cambió con los arreglos del 24 nov 2026: `attribute.deploy` solo limita las cuentas que
escriben.
Dónde: `stages/0-bootstrap/service_accounts.tf:444` (`state|read`) y `:452` (WIF por
repositorio); ADR 0029 §3.
Si no se acepta: propuestas no construidas: condicionar la lectura de `tf-read` por prefijo y
dejar fuera `2-networks/hub/` (el plan del hub lo haría su propia cuenta), o limitar quién toma
`tf-read` con un atributo de rama (por verificar).
Verificado el 2026-12-02 con `drift.yml` (46974125950): con `tf-read`, el trabajo de recursos no
administrados leyó los nueve estados del bucket y los `plan` de las ocho raíces leyeron los
suyos. Qué valores sensibles guardan y si se acepta sigue sin revisar (backlog D9).

## 3.11 Agregados por los arreglos de R2 (24 nov 2026)

Del 24 nov 2026, con los arreglos de R2 integrados en el código de `6d27623` (ramas
`r2/identidad`, `r2/pipeline`, `r2/politicas` y `r2/integracion`). Salen de los marcadores
nuevos del código y de los cambios de las cuentas, del pipeline, de las reglas de Conftest y de
las pruebas. Todo es HYPOTHESIS hasta el primer apply o la primera ejecución en GitHub. Cuando
un punto viejo cubre el mismo tema, el punto nuevo lo dice ("Ver también" o "Reemplaza al").

**123. WIF de escritura por `attribute.deploy`.**
Qué: que el trabajo `apply` de `_terraform-root.yml`, llamado desde `apply.yml` y `destroy.yml`
en `main`, traiga en su token `ref = refs/heads/main`, el entorno de GitHub, un
`job_workflow_ref` igual a `<dueño>/<repo>/.github/workflows/_terraform-root.yml@refs/heads/main`
y `event_name` igual a `push` o `workflow_dispatch` (desde la re-revisión, r2/seg2: antes
bastaba el prefijo `<dueño>/<repo>/.github/workflows/`), y que así `attribute.deploy` valga su
entorno (`common`, `dev`, `qa` o `prod`) y tome la cuenta de su raíz. Las afirmaciones son las
que documenta GitHub para flujos reutilizables (fuentes citadas en `wif.tf`); su valor real es
HYPOTHESIS hasta la primera ejecución, en especial el de `job_workflow_ref` (punto 156). Ver
también puntos 12 y 121.
Dónde: `stages/0-bootstrap/wif.tf:46` (`local.wif_deploy`); principales en
`stages/0-bootstrap/service_accounts.tf:360`.
Si falla: sin indicación en el código. Se nota en el primer `apply`: falla la autenticación
(falla cerrado). Comparar el `job_workflow_ref` del token con el prefijo de `wif.tf`, corregir la
expresión en `0-bootstrap` y que la persona la vuelva a aplicar (propuesta).
Verificado en parte el 2026-12-02 con `apply.yml` lanzado con `workflow_dispatch` desde `main`:
los trabajos `apply` de `common` (`1-base` y el hub) y de `dev` (46933340320), y de `qa` y `prod`
(46941537473), se autenticaron con la cuenta de su raíz y aplicaron. Falta `push`: en las
ejecuciones por `push` de los merges del día solo corrió `GCP habilitado` y las raíces se
saltaron, porque `GCP_ENABLED` valía `false` (por ejemplo, 46940917549). `destroy.yml` no ha corrido.

**124. Trabajo sin entorno o fuera de `main`: `tf-read` y `attribute.deploy = none`.**
Qué: que un trabajo sin entorno de GitHub (el `plan` de un PR, `drift.yml`), de otra rama, de
otro evento o de otro flujo obtenga su token sin que falle el mapeo, con `attribute.environment`
y `attribute.deploy` en `'none'`, y que solo pueda tomar `tf-read`; y que el `apply` de `main`
obtenga `attribute.deploy` igual a su entorno. Reemplaza al punto 102 (resuelto en el código).
Dónde: `stages/0-bootstrap/wif.tf:99`.
Si falla: sin indicación en el código. Una expresión de mapeo que falla deja sin token a todos
los trabajos, también a los de `tf-read` (lo dice el código): corregirla en `0-bootstrap` y que
la persona la vuelva a aplicar (propuesta).
Verificado en parte el 2026-12-02: los trabajos sin entorno obtuvieron su token sin que fallara
el mapeo y tomaron `tf-read`: los `plan` de `apply.yml` (46933340320), los de `pr.yml` en un PR
(46965605317) y `drift.yml` (46974125950); los `apply` de `main` tomaron la cuenta de su entorno
(punto 123). Que un trabajo sin entorno, de otra rama o de otro flujo no pueda tomar una cuenta
de escritura no se probó.

**125. Políticas de organización que aplica la persona de la etapa 0.**
Qué: solo con `org_id`: que la persona que aplica `0-bootstrap` pueda crear las políticas con
padre `projects/<id>` (necesita `roles/orgpolicy.policyAdmin` en la organización) y que
`iam.allowedPolicyMemberDomains` (con `directory_customer_id`) no rechace los `principalSet://`
de WIF ni los agentes de servicio de Google en los cambios de IAM de `1-base` a `3-workloads`.
Ninguna cuenta del pipeline tiene ese rol. Reemplaza al punto 107 (resuelto en el código); ver
también puntos 3 y 106.
Dónde: `stages/0-bootstrap/org.tf:12`; `modules/org/main.tf:56` y `:67`.
Si falla: sin indicación en el código. Sin el rol, dejar `org_id` vacío: los controles quedan en
las reglas de Conftest y en los pasos manuales del runbook 01, como sin organización
(propuesta).

**126. Perímetro de VPC-SC en dry-run que crea la persona de la etapa 0.**
Qué: solo con `access_policy_id`: que la persona que aplica `0-bootstrap` cree el perímetro
(necesita `roles/accesscontextmanager.policyAdmin` en la organización o `policyEditor` sobre la
política), que quede en dry-run y registre violaciones sin bloquear, con la regla de entrada de
las nueve cuentas del pipeline. Reemplaza al punto 101 (resuelto en el código); ver también
puntos 5 y 109.
Dónde: `stages/0-bootstrap/org.tf:34`; `modules/vpc-sc/main.tf:42` y `:140`.
Si falla: el perímetro en dry-run no bloquea nada. Sin el rol, dejar `access_policy_id` vacío
(sin perímetro, propuesta).

**127. Regla sin etiqueta ampliada a tokens y firmas.**
Qué: la regla sin etiqueta de la política de denegación niega ahora a las nueve cuentas
`getAccessToken`, `getOpenIdToken`, `implicitDelegation`, `signBlob` y `signJwt` sobre las
cuentas de servicio. Verificar que crear un trabajo de Cloud Scheduler con `oauth_token` de la
cuenta `sched` y un clúster de GKE con la cuenta `gke-nodes` siga funcionando (según el código
solo piden actAs, que no se niega) y que la toma de las cuentas por WIF no cambie. Desde la
re-revisión (r2/seg2) la misma regla niega además cambiar los servicios habilitados: punto 154.
Ver también punto 93.
Dónde: `stages/0-bootstrap/deny_policy.tf:96`.
Si falla: sin indicación en el código. Quitar de la lista el permiso que nombre el error y
anotarlo como riesgo aceptado (propuesta).

**128. `compute.instanceAdmin.v1` del hub para la VM DNS.**
Qué: con `onprem_dns_vm = true` en `0-bootstrap`: que `tf-net` cree la VM DNS de `onprem-sim`
con este rol, más `networkAdmin` (subred y dirección interna) y `serviceAccountUser` sobre la
cuenta `<prefix>-common-net-dns` que crea `1-base`, y que sin el rol no pueda. El rol va sin
condición: riesgo aceptado mientras la opción esté activa, porque el hub podría cambiar o borrar
las VM de los entornos (§5). Ver también punto 100.
Dónde: `stages/0-bootstrap/service_accounts.tf:242`.
Si falla: como el punto 97.
Verificado el 2026-12-03 con `apply.yml` (ejecución 47047810616): el apply del hub creó la VM DNS con `tf-net` después de aplicar `0-bootstrap` con `onprem_dns_vm = true` (el plan de `0-bootstrap` agregó solo este enlace).

**129. VM DNS de `onprem-sim`.**
Qué: con `onprem_dns_vm = true` (exige `simulate_onprem`): que la imagen `debian-12` traiga
`python3` y `systemd`, que el servicio `onprem-dns` arranque (`systemctl status onprem-dns` por
SSH con IAP) y que desde una VM de un spoke `dig dns.<onprem_dns_domain>` devuelva la IP de la VM
por zona de peering del spoke → zona de peering del hub → zona de reenvío de `onprem-sim`
(desde el 2026-12-03; antes, zona de reenvío del hub → VPN, que falló: punto 160). Orden:
`0-bootstrap` → `1-base` → hub. Ver también puntos 7 y 36.
Dónde: `stages/2-networks/onprem_dns.tf:26`; `stages/2-networks/dns.tf:22`;
`stages/2-networks/firewall.tf:42`.
Si falla: sin indicación en el código. Revisar el arranque en la salida del puerto serie (punto
130). Si falta un paso del orden, el apply del hub falla al crear la VM (falla cerrado, README
de `stages/2-networks`).
Verificado el 2026-12-03 con `gcloud compute instances get-serial-port-output` de la VM DNS: la imagen `debian-12` trae `python3` y `systemd`; el diario dice "Started onprem-dns.service" y "Zona onprem.<dominio> en <IP>:53 (UDP y TCP), 1 registros" (ejecución 47047810616).

**130. Registros de la VM DNS.**
Qué: que los registros del arranque lleguen a Cloud Logging. `onprem-sim` no tiene ruta a las
API de Google, así que quizá solo queden en la salida del puerto serie 1
(`gcloud compute instances get-serial-port-output`).
Dónde: `stages/2-networks/onprem_dns.tf:30`.
Si falla: leer la salida del puerto serie 1 (lo sugiere el código).
Verificado el 2026-12-03 con `gcloud compute instances get-serial-port-output`: los registros del arranque y del servicio `onprem-dns` están en la salida del puerto serie 1.

**131. Cuentas de ejecución de `1-base` usables por `3-workloads`.**
Qué: que `3-workloads` use en el apply siguiente las cuentas que creó `1-base` (nodos de GKE,
plantilla del MIG, Cloud Run, usuarios IAM de Cloud SQL y trabajos de Cloud Scheduler) sin
errores de propagación, y que la postcondición de `remote_state.tf` las encuentre en
`runtime_service_accounts`. Reemplaza al punto 114 (resuelto en el código).
Dónde: `stages/1-base/runtime_accounts.tf:256`; `stages/3-workloads/envs/*/remote_state.tf:21`.
Si falla: sin indicación en el código; repetir el apply de `3-workloads` (propuesta). Si falla
la postcondición, `applications` de `1-base` no incluye la aplicación (lo dice el mensaje).
Verificado en parte el 2026-12-02 con `apply.yml`: la postcondición de `remote_state.tf` pasó en
las tres raíces de `3-workloads` (46933340320 y 46941537473), y las cargas de dev y prod usaron la
cuenta `run` que creó `1-base` para el servicio de Cloud Run y su usuario IAM de Cloud SQL
(46958993442 y 46965091280), sin errores de propagación. Las cuentas `gke-nodes`, `workload`,
`mig` y `sched` no se usaron (sin GKE, MIG ni apagado).

**132. Usuarios IAM de Cloud SQL sin actAs.**
Qué: que `tf-wl-<env>` cree los usuarios IAM de Cloud SQL de `workload`, `run` y `mig` sin
`serviceAccountUser` sobre `workload`: solo lo tiene sobre `gke_nodes`, `mig`, `run` y `sched`
de su entorno. Ver también punto 14.
Dónde: `stages/1-base/runtime_accounts.tf:64`.
Si falla: sin indicación en el código; agregar `workload` a `attached_uses` de `1-base`
(propuesta).
Verificado en parte el 2026-12-02 con `apply.yml`: `tf-wl-dev` (46958993442) y `tf-wl-prod`
(46965091280) crearon el usuario IAM de Cloud SQL de la cuenta `run`
(`google_sql_user.iam: Creation complete`). Los de `workload` y `mig` no se crearon en el
escenario B.

**133. Condición de Cloud SQL por instancias del entorno.**
Qué: que `cloudsql.client` y `cloudsql.instanceUser`, que `1-base` da a `workload`, `run` y
`mig` con la condición
`resource.name.startsWith("projects/<proyecto>/instances/<prefix>-<env>-data-")`, dejen entrar
con un token IAM a la instancia del entorno y nieguen la de otro entorno. El formato sale de la
documentación de condiciones de Cloud SQL que cita el código. Ver también punto 14.
Dónde: `stages/1-base/runtime_accounts.tf:133`.
Si falla: sin indicación en el código; corregir la expresión con el nombre que muestre el error
(propuesta).

**134. Rol del apagado que da `1-base`.**
Qué: que `<prefix>OffHoursScheduler`, que `1-base` da a la cuenta `<prefix>-<env>-<app>-sched`
de los entornos de `off_hours_environments` (nunca prod), baste para las tres llamadas de los
trabajos (`gcloud scheduler jobs run` de cada uno con respuesta 2xx). Desde la re-revisión
(r2/seg2) la concesión va condicionada a la instancia y los clústeres del entorno: lo que esa
condición deja y niega es el punto 157. Ver también puntos 70 y 73.
Dónde: `stages/1-base/runtime_accounts.tf:194`.
Si falla: como el punto 73.

**135. Enlace de Workload Identity después del primer clúster.**
Qué: que con `gke_workload_identity_bindings = true` la asignación falle antes de que exista el
pool `<proyecto>.svc.id.goog` y funcione después del primer clúster (`gcloud iam
workload-identity-pools describe <proyecto>.svc.id.goog --location=global`), y que un pod del
clúster `<prefix>-<env>-<app>-gke` con una cuenta de Kubernetes anotada obtenga el token de la
cuenta `workload` (el enlace es por clúster desde la re-revisión; lo que niega es el punto 158).
Orden: apply de `3-workloads` con `enable_gke`, `gke_workload_identity_bindings = true` en
`1-base` y apply de `1-base`. Ver también punto 46.
Dónde: `stages/1-base/runtime_accounts.tf:420`; aviso `workload_identity_enlazada` en
`stages/3-workloads/envs/*/service_accounts.tf:37`.
Si falla: dejar `gke_workload_identity_bindings = false` hasta el primer clúster (lo dice el
código).

**136. Etiquetas seguras sin `tagUser` de proyecto para `tf-wl-<env>`.**
Qué: que `tf-wl-<env>` cree la plantilla del MIG y los pools de GKE con `lb_backend` e
`iap_ssh` con el `tagUser` sobre esos valores que le da el spoke, sin `tagUser` de proyecto
(`gcloud resource-manager tags bindings list --parent=<recurso>` muestra el enlace); que el
agente de GKE, con `tagHoldAdmin` sobre `lb_backend` (spoke) y `tagUser` de proyecto (punto
137), ligue la etiqueta a los nodos; y que `tf-net-<env>` pueda asignar esos permisos con
`TfNetworkTagManager` (`tagValues.setIamPolicy`). Ver también puntos 100 y 104 (resuelto en el
código).
Dónde: `stages/2-networks/envs/*/firewall.tf:136`; `stages/3-workloads/envs/*/main.tf:59`;
`modules/gke/main.tf:263`.
Si falla: sin indicación en el código; dar el permiso que nombre el error sobre el valor, desde
el spoke (propuesta). No dar `tagUser` de proyecto a `tf-wl-<env>`: trae
`iam.serviceAccounts.deleteTagBinding`, que la denegación no puede negar (lo dice el código en
`stages/0-bootstrap/service_accounts.tf:299`).

**137. `tagUser` de proyecto de los agentes desde `0-bootstrap`.**
Qué: que el agente de GKE exista justo después de habilitar `container` y que `tagUser` de
proyecto, para él y para `<número>@cloudservices`, baste para crear nodos y VM con
`resource_manager_tags`. Va en `0-bootstrap` y no en `1-base` para que `tf-base` no pueda
asignar `tagUser`. Limitarlo a los valores no está documentado para etiquetas del mismo
proyecto (HYPOTHESIS del código): queda como riesgo aceptado de dos agentes de Google. Con esto
el punto 104 queda resuelto en el código.
Dónde: `stages/0-bootstrap/main.tf:153`.
Si falla: si el agente no existía, el binding falla y se repite el apply de la etapa 0 (lo dice
el código).

**138. Canal de operaciones.**
Qué: con `operations_alert_email` en `1-base`: que la API acepte el correo (como el de
`audit-alerts`), que `1-base` publique el canal en `notification_channel_ids["operations"]` y
que las alertas de los entornos (`3-workloads`) lleguen ahí y no al canal de seguridad. Sin la
variable el canal no se crea y cada entorno avisa solo a sus `notification_emails`. Ver también
punto 58.
Dónde: `stages/1-base/main.tf:152`; `stages/3-workloads/envs/*/remote_state.tf:122`.
Si falla: sin indicación en el código; permitir remitentes externos en la lista (propuesta, como
el punto 58).

**139. Binary Authorization con atestadores por entorno.**
Qué: con `binary_authorization_env_attestors` en `1-base`: que una imagen con solo la
atestación de dev se rechace en un clúster de prod; que el agente de Binary Authorization del
proyecto pueda leer cada atestador (si está en otro proyecto necesita
`roles/binaryauthorization.attestorsVerifier` allí; los atestadores no los crea el repositorio);
y que Cloud Run, que solo tiene la regla por defecto, exija el atestador del primer entorno de la
promoción que tenga uno (riesgo escrito en el código: Cloud Run de qa y prod solo exige ese). Sin
la variable sigue el modo de la lista global (punto 42).
Dónde: `stages/1-base/artifacts.tf:178`; los dos modos en `stages/1-base/artifacts.tf:30`.
Si falla: sin indicación en el código; volver al modo sin atestadores por entorno mientras se
corrige (propuesta).

**140. Restos de GKE en Cloud Asset.**
Qué: en el primer destroy de dev: qué trae Cloud Asset para discos, NEG y firewalls que deja GKE
(`description`, `labels`, `network` en `additionalAttributes`); que los nombres `gke-*` y
`k8s1-*` lleven el clúster y el namespace sin recortar; y que el controlador de PD escriba el
namespace en la descripción. Con eso `destroy-orphans.py` atribuye los restos al entorno; los
que no puede atribuir los avisa sin fallar. Los formatos de los datos de prueba
(`scripts/testdata/destroy/assets-gke.json`) son HYPOTHESIS. Ver también punto 85.
Dónde: `scripts/destroy-orphans.py:110`.
Si falla: corregir la regla con el formato real y agregar su caso en `scripts/selftest.sh`
(propuesta, como el punto 85).

**141. `versionedResources` en el listado de Cloud Asset.** Resuelto en el código el 2026-11-24 (r3/cierre): `destroy.yml` pide el campo con `--read-mask`.
Era: `destroy-orphans.py` busca la red de un resto de GKE también en
`versionedResources[].resource`, pero las llamadas a `gcloud asset search-all-resources` no
pasaban `--read-mask`. La
[referencia de `gcloud asset search-all-resources`](https://cloud.google.com/sdk/gcloud/reference/asset/search-all-resources)
dice que sin `--read-mask` se devuelven todos los campos salvo `versionedResources`. Ahora la llamada de
`destroy.yml` pide los campos que leen `destroy-orphans.py` y `unmanaged-resources.py`, con
`versionedResources`. La de `drift.yml` no cambia: `unmanaged-resources.py` no lee ese campo.
Qué tipos de Cloud Asset traen la red en `versionedResources` sigue siendo HYPOTHESIS del
código (punto 140).
Dónde: `scripts/destroy-orphans.py:207` y `:284`; `.github/workflows/destroy.yml:229`;
`.github/workflows/drift.yml:272`.
Si falla: si `gcloud` rechaza la máscara, quitar el campo que nombre el error (los nombres salen
de la lista de rutas válidas de la referencia de `gcloud`); sin `versionedResources`, la regla
por red solo usa `additionalAttributes` (propuesta).

**142. Nombre de los DockerImage en Cloud Asset.**
Qué: que Cloud Asset nombre las imágenes
`projects/<número>/locations/<ubicación>/repositories/<repositorio>/dockerImages/<imagen>`,
la forma que cubre la regla de `unmanaged-allowlist.txt` (el archivo dice que el formato está
sin comprobar en el proyecto real), y que un repositorio creado a mano siga saliendo como no
administrado. Ver también punto 49.
Dónde: `scripts/unmanaged-allowlist.txt:86` (regla); marcador en
`scripts/unmanaged-allowlist.txt:11`.
Si falla: corregir la regla con el nombre real, solo para la imagen y nunca para el repositorio
(propuesta, como el punto 49).

**143. `!cancelled()` y trabajos omitidos con `GCP_DISABLED_ENVS`.**
Qué: en la primera ejecución de `apply.yml` con `GCP_DISABLED_ENVS=dev`: que los trabajos de
dev se omitan y que qa empiece después del hub y prod después de qa, porque `!cancelled()` deja
evaluar la condición y un trabajo omitido solo cuenta como listo si su entorno está apagado; y
que con dev encendido y su prueba de humo fallida, qa y prod no corran. Con `prod` en la
variable, el trabajo `gate` falla. `scripts/disabled-envs.py` está probado en
`scripts/selftest.sh`; el orden de los trabajos en GitHub es HYPOTHESIS.
Dónde: `.github/workflows/apply.yml:269` (y el comentario de las líneas 10 a 21);
`scripts/disabled-envs.py`.
Si falla: dejar `GCP_DISABLED_ENVS` vacía (todos los entornos se despliegan) y corregir la
condición del trabajo que no corrió o que corrió de más (propuesta).
Verificado en parte el 2026-12-02 con `apply.yml` (46933340320): con dev encendido y su prueba de
humo en rojo, `qa / 2-networks`, `qa / 3-workloads`, `prod / 2-networks` y `prod / 3-workloads`
se saltaron (`skipped`). `GCP_DISABLED_ENVS` no se usó en esa ejecución. Quedó en `dev` el
2026-12-02, justo antes del destroy de dev (46981969680); no ha corrido ningún `apply.yml` desde
entonces, así que la omisión de los trabajos de dev sigue sin verse.

**144. Patrones `!` de `paths` en `apply.yml`.**
Qué: que un merge a `main` que solo cambia `gcp-datacenter/docs/**` o archivos `.md` de
`gcp-datacenter/` no dispare `apply.yml` (el último patrón que coincide decide, según el
comentario del flujo), y que uno que también cambia un `.tf` o un flujo sí lo dispare. `pr.yml`
corre siempre.
Dónde: `.github/workflows/apply.yml:64`.
Si falla: si un cambio de código no lo dispara, lanzar `apply.yml` a mano (`workflow_dispatch`)
y corregir la lista; si lo dispara un cambio de solo documentación, el apply da "sin cambios"
(propuesta).

Verificado el 2026-11-25 con `gh api "repos/{owner}/{repo}/actions/runs?head_sha=de1e77c93d8d731dbd6c9a7721aef93550e2369b"`: el merge del PR 2 (`de1e77c`, 18:16:15 UTC), que solo cambió dos archivos de `gcp-datacenter/docs/` y `CLAUDE.md`, no lanzó ninguna ejecución (`total=0` a las 18:18:23 UTC). Los dos archivos coinciden con las dos exclusiones, así que no distingue cuál actuó; un `.md` fuera de `docs/` (por ejemplo un README de módulo) no se probó.

Verificado el 2026-11-25 con `gh api "repos/{owner}/{repo}/actions/workflows/apply.yml/runs?per_page=3"`: el merge del PR 1 (`7b1e4d5`, con `.tf` y flujos) sí disparó `apply.yml` por `push` (ejecución 45665085596, en verde; los trabajos de GCP se omitieron porque `GCP_ENABLED` no existía).

**145. Omisiones `[sin-organizacion]` de Terratest.**
Qué: con `TERRATEST_ORG_ID` vacío: que `TestOrg` y `TestVPCSC` se omitan con la marca
`[sin-organizacion]` en el motivo, que `scripts/go-test-report.sh` las liste sin contarlas
contra `TERRATEST_MAX_SKIPS` y que cualquier otra omisión siga contando. El script está probado
en `scripts/selftest.sh` con salidas de ejemplo; que la corrida de GitHub las dé igual es
HYPOTHESIS.
Dónde: `scripts/go-test-report.sh:62`; `tests/helpers/env.go:128` (`OrgSkipMarker`) y
`tests/helpers/env.go:133` (`RequireOrganization`).
Si falla: corregir la marca o el filtro del script con su caso en `scripts/selftest.sh`
(propuesta); mientras tanto `terratest.yml` sigue en rojo (§5).

**146. Primer plan real de las raíces de entorno con las reglas 11 y 12.**
Qué: que el primer plan real de `2-networks/envs/<env>` y `3-workloads/envs/<env>` pase sin
rechazos de `env_root_scope` (recursos únicos del proyecto, tipos de `1-base`, cualquier
`google_project_iam_member` o `_member_remove`, cualquier `google_service_account_iam_*` y
nombres sin `<prefix>-<env>-`; desde la re-revisión, r2/seg2, el IAM de proyecto se rechaza
para todo principal) ni de `resource_locations`.
Las dos reglas se probaron con planes de ejemplo, no con un plan contra GCP (§5, "Planes de
ejemplo de Conftest").
Dónde: `policies/env_root_scope.rego:1`; `policies/resource_locations.rego:1`.
Si falla: un rechazo de algo que el diseño permite se corrige en la regla, con su prueba y
revisión de seguridad; uno real se corrige en la raíz (propuesta).
Verificado el 2026-12-02 con `apply.yml` (46941537473): Conftest pasó (`29 tests, 29 passed`)
sobre los planes reales de `2-networks/envs/{dev,qa,prod}` y `3-workloads/envs/{dev,qa,prod}`, en
el trabajo `plan` y otra vez en el `apply`, sin rechazos de `env_root_scope`. Con Cloud Run,
`resource_locations` rechazó la región en URL del NEG (punto 147); corregido en la regla.

**147. Primer plan real de `0-bootstrap` y `1-base` con `resource_locations`.**
Qué: que la lista de ubicaciones permitidas (`us-central1`, `us-east4` y sus zonas, `us` y
`global`) admita los llaveros de `us`, la notificación de SCC en `global`, el bucket de estado
en `US` y cualquier otra ubicación de los planes reales de esas raíces. Es la misma lista que la
política de organización (punto 3), escrita aparte.
Dónde: `policies/resource_locations.rego:31`.
Si falla: agregar la ubicación a la regla y a `additional_allowed_locations` de `0-bootstrap`
juntas (propuesta).
Falló el 2026-12-02 en el plan de `stages/3-workloads/envs/dev` de `pr.yml` (46965605317), después
del apply de Cloud Run: con el NEG sin servidor ya creado, el plan lo trae con
`region = https://www.googleapis.com/compute/v1/projects/<ID>/regions/us-central1`, y la regla lo
rechazó porque comparaba el valor entero. La ubicación es correcta; el formato no. Corregido en
`policies/resource_locations.rego`: de una URL o ruta de región o zona de Compute se revisa el
nombre del final, y cualquier otra forma se revisa entera (pruebas en
`resource_locations_test.rego`). Verificado el 2026-12-02 con `bash scripts/policy-check.sh`
(las pruebas nuevas pasan) y en `pr.yml` del PR del arreglo.
Verificado en parte el 2026-12-02 con `apply.yml` (46929070967): Conftest pasó sobre el plan real
de `1-base` (`29 tests, 29 passed`), con los llaveros de `us`. El plan de `0-bootstrap` no se pasó
por Conftest (no consta en la evidencia del día).

**148. `TestOrg`: políticas con padre proyecto y su destroy.**
Qué: con organización (`TERRATEST_ORG_ID` y `TEST_ALLOW_ORG`): que la prueba cree las políticas
de `modules/org` con padre `projects/<id>` en el proyecto de pruebas (la cuenta necesita
`roles/orgpolicy.policyAdmin`, que solo se da en la organización), que las lea con su valor y
que el destroy las quite. No corre en paralelo: las políticas valen para todo el proyecto
mientras dura. Ver también puntos 125 y 145.
Dónde: `tests/integration/org_test.go:38`.
Si falla: corregir la prueba o el módulo según lo que devuelva la API (propuesta).

**149. `TestLogExport`: filtro de la exclusión.**
Qué: que `exclusions[].filter` de `gcloud logging sinks describe` sea idéntico a la salida
`exclusion_filter` del fixture; que la API no normalice el texto es HYPOTHESIS. Ver también
punto 108.
Dónde: `tests/integration/log_export_test.go:53`.
Si falla: comparar con la forma que devuelva la API (propuesta).

**150. Roles de la cuenta de la bóveda de Backup and DR.**
Qué: que la cuenta de servicio de la bóveda (salida `vault_service_account` de
`modules/backup-dr`) tenga los roles que pide Backup and DR sobre los recursos protegidos.
Ninguna raíz los da: la cuenta solo se conoce después de crear la bóveda (`3-workloads`) y
`tf-wl-<env>` no asigna roles de proyecto (lo dice el código). Se espera que el primer respaldo
falle sin ellos (HYPOTHESIS). Comprobar también el formato del recurso de Cloud SQL en la
asociación. La restricción de acceso de la bóveda (`WITHIN_PROJECT`) es el punto 159.
Dónde: `modules/backup-dr/main.tf:46`; `stages/3-workloads/envs/*/operations.tf:66`.
Si falla: sin indicación en el código. Propuesta no construida: que la persona dueña del
proyecto dé los roles después del primer apply de `3-workloads` y se anote, o definir qué raíz
los da.

**151. Plan del hub con `simulate_onprem = false`.**
Qué: con on-premises real, el hub lee el secreto de la VPN con una fuente de datos en cada plan,
también en los trabajos `plan` que usan `tf-read`. `tf-read` no tiene `secretAccessor` y la
denegación de `0-bootstrap` le niega `secretmanager.versions.access`, así que el plan del hub
debe fallar en el pipeline (falla cerrado: el secreto no sale). Verificar que falla por la
denegación y no por otra causa. Mientras siga así, el modo real no se puede aplicar desde el
pipeline: limitación conocida (§5).
Dónde: `stages/2-networks/vpn.tf:98`.
Si falla (el plan pasa): revisar qué identidad leyó el secreto; `tf-read` no debe leerlo
(propuesta). Las salidas propuestas para la limitación están en §5.

## 3.12 Agregados por la re-revisión de seguridad (24 nov 2026)

Del 24 nov 2026, con el arreglo de los cinco hallazgos de la re-revisión de seguridad (N1 a N5,
rama `r2/seg2`, commit `9e3ee07`) y con los cambios de `r3/cierre` en `modules/backup-dr`. Salen
de los marcadores nuevos o cambiados del código. Todo es HYPOTHESIS hasta el primer apply o la
primera ejecución en GitHub. Los riesgos que el arreglo deja abiertos están en el ADR 0029 §9 y
en la §5 de esta lista.

**152. Condiciones de Cloud SQL, GKE y Backup and DR de `tf-wl-<env>`.**
Qué: `cloudsql.admin`, `container.clusterAdmin` y `backupdr.admin` de `tf-wl-<env>` van
condicionados con la forma `resource.type != <tipo> || resource.name.startsWith(<prefijo del
entorno>)`: instancias `projects/<id>/instances/<prefix>-<env>-data-` (y sus respaldos),
clústeres `projects/<id>/locations/<primary_region o dr_region>/clusters/<prefix>-<env>-` y
bóvedas `…/backupVaults/<prefix>-<env>-`. Verificar que `tf-wl-<env>` cree y cambie su instancia
(con la réplica de DR), sus bases y usuarios IAM, su clúster y sus pools, y su bóveda, plan y
asociación; y que `tf-wl-dev` reciba un rechazo al exportar o parchear la instancia de prod, al
cambiar el clúster de prod (también al crearle un pool) o al borrar la bóveda de prod. La
documentación de Cloud SQL no dice cómo se evalúa la condición al crear una instancia, y la de
GKE evalúa `clusters.create` sobre el proyecto: la condición no limita el nombre de un clúster
nuevo (riesgo 3 del ADR 0029 §9). Ver también puntos 97 y 133.
Dónde: `stages/0-bootstrap/service_accounts.tf:108` (`local.workloads_conditions`).
Si falla: sin indicación en el código. Si el apply del entorno falla con un permiso negado,
corregir la expresión con el nombre que muestre el error y volver a aplicar la etapa 0 a mano; no
quitar la condición (propuesta).
Verificado en parte el 2026-12-02 con `apply.yml`: `tf-wl-dev` (46933340320), `tf-wl-qa` y
`tf-wl-prod` (46941537473) crearon su instancia de Cloud SQL con `cloudsql.admin` condicionado, y
dev y prod crearon el usuario IAM de su cuenta `run` (46958993442 y 46965091280). Sin réplica de
DR, GKE ni bóveda en el escenario B; los rechazos entre entornos no se probaron.

**153. Roles finos de `tf-wl-<env>`: `container.clusterAdmin` y cinco roles de Monitoring.**
Qué: que `container.clusterAdmin` alcance para el clúster y los pools de `3-workloads` (la raíz
no usa el proveedor `kubernetes`) y que `alertPolicyEditor`, `dashboardEditor`,
`notificationChannelEditor`, `servicesEditor` y `uptimeCheckConfigEditor` alcancen para el
módulo `observability` (alertas que citan canales y el SLO, el servicio y el tablero), sin
`container.admin` ni `monitoring.editor`. Ver también punto 97.
Dónde: `stages/0-bootstrap/service_accounts.tf:277` (Monitoring) y `:108` (GKE).
Si falla: agregar el rol de Monitoring más chico que nombre el error, nunca `monitoring.editor`
(trae permisos de Service Usage); para GKE, el permiso que falte sin permisos sobre objetos de
Kubernetes (propuesta).
Encontrado el 2026-12-02, antes de que fallara: el `terraform plan -lock=false` de
`stages/3-workloads/envs/dev` contra el estado real (cuenta del dueño), con el nombre de sslip.io
de la IP real en `domain_names`, reemplaza la verificación de disponibilidad destruyendo primero
(`-/+`, el host fuerza el reemplazo) mientras la alerta `uptime["web"]` todavía la usa. La
referencia de `projects.uptimeCheckConfigs.delete` dice que el borrado "will fail if the Uptime
check configuration is referenced by an alert policy". Corregido en
`modules/observability/main.tf` con `create_before_destroy`. Con el arreglo, el mismo plan
muestra `+/-` (crea primero): `Plan: 2 to add, 3 to change, 2 to destroy`. Que el reemplazo pase
en el apply con los dominios es HYPOTHESIS hasta esa ejecución.
Verificado el 2026-12-02 con `apply.yml` (46971274044): en dev y prod el apply creó la
verificación nueva, actualizó la alerta y destruyó la vieja, con `Plan: 2 to add, 3 to change, 2
to destroy` en cada uno; la prueba de humo pasó. Los cinco roles de Monitoring alcanzaron para el
módulo `observability` en los tres entornos (46933340320, 46941537473 y esa ejecución), sin
`monitoring.editor`. `container.clusterAdmin` no se probó: no hay GKE en el escenario B.

**154. Regla 2 de la denegación con Service Usage.**
Qué: la regla sin etiqueta niega además `serviceusage.googleapis.com/services.enable`,
`services.disable` y `consumerpolicy.update` a las nueve cuentas. Verificar que ningún apply de
`1-base`, `2-networks` o `3-workloads` pida habilitar un servicio, que el uso del proyecto como
proyecto de cuota (`serviceusage.services.use`) siga funcionando y que la API de denegación
acepte los tres permisos. Un error `serviceusage.services.enable` denegado indica una API que
falta en `0-bootstrap` (lo dice el código). Ver también puntos 93, 105 y 127.
Dónde: `stages/0-bootstrap/deny_policy.tf:96`.
Si falla: agregar la API que falte a la lista de `0-bootstrap` y que la persona la vuelva a
aplicar (lo dice el código); no quitar el permiso de la regla (propuesta).

**155. Regla 4: nadie crea llaves de cuentas de servicio.**
Qué: la regla niega `iam.googleapis.com/serviceAccountKeys.create` a
`principalSet://goog/public:all`, sin excepción. Verificar que `gcloud iam service-accounts keys
create` sobre una cuenta de ejecución falle para la persona de la etapa 0 y para `tf-base`, y
que ningún agente de servicio de las APIs del proyecto necesite crear llaves administradas por el
usuario. La documentación pide no negar permisos a los agentes de servicio, y `public:all` los
incluye (HYPOTHESIS del código). Ver también punto 93.
Dónde: `stages/0-bootstrap/deny_policy.tf:132`.
Si falla: si un servicio deja de funcionar por la regla, la persona de la etapa 0 la quita o le
agrega una excepción con `roles/iam.denyAdmin` y lo anota (ADR 0029 §5). Propuesta no construida:
una variable con el principal de la etapa 0 en `exception_principals` (backlog).

**156. `job_workflow_ref` y `event_name` del trabajo `apply`.**
Qué: que el trabajo `apply` de `_terraform-root.yml`, llamado con `uses: ./.github/workflows/...`
desde `apply.yml` (`push` y `workflow_dispatch`) y desde `destroy.yml` (`workflow_dispatch`),
traiga `job_workflow_ref = <dueño>/<repo>/.github/workflows/_terraform-root.yml@refs/heads/main`
y el `event_name` del flujo que lo llama. GitHub no documenta el ref de una llamada con ruta
local: si fuera el SHA, `attribute.deploy` queda en `'none'` y el apply falla al autenticar
(falla cerrado). Verificar también que un flujo con otro evento (por ejemplo,
`pull_request_target`) o `_terraform-root.yml` de otra rama obtengan `'none'`. Ver también
puntos 123 y 124.
Dónde: `stages/0-bootstrap/wif.tf:46`; `.github/workflows/_terraform-root.yml:32`;
`stages/0-bootstrap/README.md`, línea 150.
Si falla: comparar el valor real de esas afirmaciones con `wif_deploy_workflow` y
`wif_deploy_events` de `wif.tf`, corregirlos y que la persona vuelva a aplicar la etapa 0
(propuesta). No volver al prefijo `.github/workflows/`: deja pasar cualquier
flujo del repositorio.
Verificado el 2026-12-02 con `apply.yml` lanzado con `workflow_dispatch` (46929070967): el trabajo
`1-base / apply` (entorno `common`) se autenticó con la cuenta de `1-base` (paso "Autenticar
con Workload Identity Federation (cuenta de la raíz)" en verde). Faltan `push`,
`destroy.yml` y los casos que deben dar `'none'`.
Verificado también el 2026-12-02 para los entornos, con `workflow_dispatch`: los `apply` del hub y
de `dev` (46933340320) y los de `qa` y `prod` (46941537473) se autenticaron con la cuenta de su
raíz. Siguen faltando `push`, `destroy.yml` y los casos que deben dar `'none'`.

**157. Rol del apagado condicionado al entorno.**
Qué: que los tres trabajos del apagado (`instances.patch`, `nodePools.setAutoscaling` y
`setSize`) respondan 2xx con la condición de la cuenta `sched` sobre la instancia
`<prefix>-<env>-data-` y los clústeres `<prefix>-<env>-` de su entorno, y que un trabajo de dev
contra la instancia de qa reciba 403. Que `nodePools.*` se evalúe con el nombre del clúster es
HYPOTHESIS. Ver también puntos 73 y 134.
Dónde: `stages/1-base/runtime_accounts.tf:151` (`local.off_hours_condition`) y `:194`.
Si falla: como el punto 73; corregir la expresión con el nombre que muestre el error, sin quitar
la condición (propuesta).

**158. Workload Identity por clúster.**
Qué: `1-base` enlaza la cuenta `workload` al `principalSet` de todos los pods del clúster
(`…/kubernetes.cluster/https://container.googleapis.com/v1/projects/<id>/locations/<ubicación>/clusters/<prefix>-<env>-<app>-gke[-dr]`).
Verificar que IAM acepte ese `principalSet` antes de que exista el clúster de DR; que un pod del
clúster con una cuenta de Kubernetes anotada (`iam.gke.io/gcp-service-account`) obtenga el token
de `workload`; y que un pod de otro clúster con el mismo namespace y la misma cuenta de
Kubernetes reciba un rechazo. Cualquier pod del clúster puede actuar como `workload`: la
documentación no tiene un identificador que combine clúster, namespace y cuenta (ADR 0029 §3).
Ver también puntos 46 y 135.
Dónde: `stages/1-base/runtime_accounts.tf:420`; `stages/3-workloads/envs/*/service_accounts.tf:37`
(aviso `workload_identity_enlazada`).
Si falla: si IAM rechaza el `principalSet` de un clúster que todavía no existe, el apply de
`1-base` falla (falla cerrado); propuesta no construida: enlazar solo los clústeres que ya
existen (backlog). Si un pod de otro clúster obtiene el token, apagar el enlace
(`gke_workload_identity_bindings = false`) y revisar el formato (propuesta).

**159. Bóveda de Backup and DR con `WITHIN_PROJECT`.**
Qué: `modules/backup-dr` pone `access_restriction = "WITHIN_PROJECT"` por defecto (variable
nueva, con validación de los valores de la API). Sin el campo, la API usa `WITHIN_ORGANIZATION`,
que supone una organización; el valor es permanente
([REST de `backupVaults`](https://docs.cloud.google.com/backup-disaster-recovery/docs/reference/rest/v1/projects.locations.backupVaults)
y [bóvedas](https://docs.cloud.google.com/backup-disaster-recovery/docs/concepts/backup-vault)).
Verificar que la bóveda se cree con ese valor en un proyecto sin organización y que los
respaldos de VM y Cloud SQL del mismo proyecto entren en ella. Ver también punto 150.
Dónde: `modules/backup-dr/main.tf:32`; `modules/backup-dr/README.md`, línea 29.
Si falla: sin indicación en el código. Si la API rechaza el valor, la bóveda no se crea: elegir
otro valor de `access_restriction` antes de volver a aplicar, sabiendo que después ya no se
puede cambiar (propuesta).

## 3.13 Agregados el 3 dic 2026 (PR #18, prueba de DNS y PR #20)

El PR #18 (merge `2da03a1` en `main`) integró arreglos que ninguna ejecución ha aplicado todavía.
Los cambios que tocan puntos existentes, con sus marcadores, están en ellos: 24 (réplica
promovida con `dr_active`), 28 (cuentas en tandas), 36 y 50 (VM DNS desde los spokes y prueba de
humo), 85 (respaldos solo en prod y contraste con la API de Cloud SQL) y 116 (nombre de la
instancia, sin marcador). Los puntos 161 y 162 son los dos marcadores nuevos del PR #18 que no tenían punto; el 160 es la prueba de DNS del 3 dic; 163 y 164 salieron de las ejecuciones del 3 dic y los arregla el PR #20. Lo que no lleva línea de verificado es
HYPOTHESIS hasta su primera ejecución en GCP.

**160. Dominio on-premises con la VM DNS: zona de peering del hub hacia `onprem-sim`.**
Falló el 2026-12-03 con `dig dns.onprem.eq2.internal` desde la VM del MIG de prod: SERVFAIL;
`dig @192.168.0.10` sí respondía. Era con `onprem_dns_vm = true` y la zona de reenvío del hub
hacia la VM por la VPN (diseño de los puntos 36 y 129). SERVFAIL siempre, por UDP y por TCP,
también para nombres que no existen; el camino de red y la regla `allow-spokes-dns-icmp`
funcionaban (respondía `dig @192.168.0.10`). Una Connectivity Test de `35.199.192.10` (red
hub) a `192.168.0.10:53` UDP dio `REACHABLE`, y la de vuelta (VM DNS → `35.199.192.10`)
terminó en `DELIVER: packet delivered to Google service`, sin pasar por la VPN.
Causa, con fuente oficial
([zones-overview](https://docs.cloud.google.com/dns/docs/zones/zones-overview), "Forwarding
targets and routing methods", nota *Important*, consultada el 2026-12-03): "A Type 1 forwarding target *cannot* be a VM located in another Google Cloud VPC network
that's connected to a VPC network authorized to query the forwarding zone. It doesn't matter
*how* the two VPC networks are connected—either using VPC Network Peering or Cloud VPN."
La VM DNS es un destino de tipo 1 en otra VPC (`onprem-sim`) unida a la VPC hub por la VPN.
Además ([best-practices](https://docs.cloud.google.com/dns/docs/best-practices)): "Google
Cloud accepts responses from your DNS servers only if they're routed to the VPC network from
which the query originated"; la respuesta de la VM salía a Google por el camino especial de
`onprem-sim`, no por la VPN hacia el hub, como mostró la segunda Connectivity Test.
Arreglo en el código (2026-12-03, rama `fix/dns-onprem-sim`), la vía que da la misma nota:
"If you have a forwarding target in a second VPC network, create a forwarding zone and
authorize that zone for the second network, and then create a peering zone in the first VPC
network." Con `onprem_dns_vm = true`, el hub ya no tiene zona de reenvío del dominio: tiene
una zona de peering `<prefix>-common-net-dns-onprem` hacia la VPC `onprem-sim`
(`module.dns_onprem_peering`), y `onprem-sim` tiene la zona de reenvío
`<prefix>-common-net-dns-onprem-sim` hacia `onprem_dns_servers` con `forwarding_path =
private` (tipo 1, misma VPC). Las zonas de peering de los spokes (hacia el hub) no cambian;
la cadena spoke → hub → `onprem-sim` son tres VPC, el máximo del peering DNS transitivo (misma
página, "DNS peering limitations and key points"). Sin la VM DNS (on-premises real o
simulado sin VM) todo queda como antes: reenvío del hub por la VPN (tipo 2).
Qué verificar: (1) que el plan del hub con `onprem_dns_vm = true` sobre el estado actual borre
`module.dns.google_dns_managed_zone.this["onprem"]` y cree
`module.dns.google_dns_managed_zone.this["onprem-sim"]` y
`module.dns_onprem_peering[0].google_dns_managed_zone.this["onprem"]`, y que el apply no
choque por el nombre ni por el origen repetido en la VPC hub (el `depends_on` ordena borrar
antes de crear; ver "Por qué otra instancia" abajo); (2) que desde la VM del MIG de prod
`dig dns.<onprem_dns_domain>` dé NOERROR con la IP de la VM, y un nombre que no existe,
NXDOMAIN; (3) que la respuesta de la VM vuelva por el camino especial de Cloud DNS de
`onprem-sim` aunque esa VPC aprende `35.199.192.0/19` por BGP desde el hub (HYPOTHESIS; la
Connectivity Test de vuelta del 2026-12-03 apunta a que sí).
Por qué otra instancia del módulo y no cambiar el tipo de la zona del hub: en el proveedor de
la raíz (`hashicorp/google` 6.50.0, `.terraform.lock.hcl`), `forwarding_config` y
`peering_config` de `google_dns_managed_zone` no son `ForceNew` (solo `name`, `dns_name`,
`visibility` y `project` lo son; `resource_dns_managed_zone.go` de la etiqueta `v6.50.0`): el
cambio de tipo sería una actualización en el lugar con `PUT`, y no se encontró fuente oficial
de que la API de Cloud DNS acepte cambiar una zona de reenvío a una de peering (HYPOTHESIS en
cualquier sentido). Dos zonas a la vez no sirven: "Two private zones that have been
authorized to be accessible from the same VPC network cannot have identical origins unless
one zone is a subdomain of the other" (zones-overview, "Overlapping zones"). Con
`depends_on = [module.dns]`, Terraform borra la zona vieja antes de crear la nueva y, al
volver a `onprem_dns_vm = false`, borra la de peering antes de recrear la de reenvío.
Comprobado el 2026-12-03 con Terraform 1.16.5 y `terraform_data` con aprovisionadores que
escriben la hora (dos módulos, el segundo con `count` y `depends_on` al primero): con
`depends_on`, la creación del segundo empezó después de terminar el borrado del primero, en
los dos sentidos; sin `depends_on`, la creación corrió antes del borrado.
Dónde: `stages/2-networks/dns.tf:22` (marcador), `module.dns` y `module.dns_onprem_peering`
en `stages/2-networks/dns.tf`; prueba `hub_con_vm_dns` de
`stages/2-networks/tests/2-networks.tftest.hcl`.
Si falla: si el apply choca con la zona vieja (nombre u origen), volver a lanzar `apply.yml`
cuando la zona vieja ya no exista (propuesta). Si la resolución sigue en SERVFAIL, revisar
con `gcloud dns managed-zones describe` que la zona del hub sea de peering hacia
`onprem-sim` y la de `onprem-sim` de reenvío privado hacia la VM, y el registro de
consultas de las dos políticas (propuesta).
Verificado el 2026-12-03 con `gcloud compute ssh <vm-del-mig-de-prod> --tunnel-through-iap --command "grep nameserver /etc/resolv.conf; dig +short dns.onprem.eq2.internal; dig dns.onprem.eq2.internal"` en el proyecto nuevo, levantado desde cero con el código de `main` en `0d83f05` (PR #19; `apply.yml` 47057774144): el servidor es `169.254.169.254`, la respuesta `192.168.0.10` con `status: NOERROR`. Las dos zonas se crearon en el primer apply, así que no se comprobó el reemplazo de (1) sobre un estado viejo; (3) queda comprobado en la práctica: la respuesta vuelve. Connectivity Tests de la VM de prod a la VM DNS, UDP y TCP 53: `REACHABLE` (borradas después).

**161. GKE sin Google Groups for RBAC.**
Qué: desde el PR #18 `gke_authenticator_security_group` es opcional (antes, obligatorio con
`enable_gke`) y el módulo omite `authenticator_groups_config` cuando es null. Verificar que el
clúster se cree así en el proyecto sin organización y que el segundo plan no muestre cambios en
él; que la API acepte `security_posture_config` con `mode = "BASIC"` y
`vulnerability_mode = "VULNERABILITY_DISABLED"` (el código cita que el escaneo
`VULNERABILITY_BASIC` estaba programado para apagarse el 31 de julio de 2025; qué haría la API
con él es HYPOTHESIS);
y que el pool por defecto, ahora con disco de 20 GB, se cree y se elimine sin error de cuota
(con 100 GB por nodo ocuparía 300 de los 500 GB de `SSD_TOTAL_GB` de la región, según el código).
GKE no se ha encendido en el proyecto (`enable_gke = false` en los tres entornos,
[`despliegue-prueba-gratuita.md`](despliegue-prueba-gratuita.md) §2.4).
Dónde: `modules/gke/main.tf:83` y `:149`; `stages/3-workloads/envs/*/variables.tf:287`.
Si falla: sin indicación en el código. Para activar Google Groups for RBAC después, en un
proyecto con Google Workspace o Cloud Identity, el código cita
`gcloud container clusters update --security-group` (página "Configure Google Groups for RBAC").
Verificado el 2026-12-03 con `apply.yml` 47083422965 (`enable_gke` en prod con `dr_active`,
proyecto nuevo) y `gcloud container clusters describe`: el plan de prod creó los dos clústeres
(`-gke` en `us-central1` y `-gke-dr` en `us-east4`) y su pool `general` (`5 to add`), el apply
salió en verde y los dos están `RUNNING` con 3 nodos, sin `authenticatorGroupsConfig` y con
`securityPostureConfig` `mode: BASIC`, `vulnerabilityMode: VULNERABILITY_DISABLED`. Cada clúster
tiene solo el pool `bnt-prod-app-np-general` (`e2-standard-2`, 30 GB `pd-balanced`): el pool por
defecto se creó y se eliminó sin error de cuota (`SSD_TOTAL_GB` de `us-central1` en 190 de 500
después). `drift.yml` 47087125439 dio `No changes` en `3-workloads/envs/prod`. El enlace de
Workload Identity sigue apagado (`gke_workload_identity_bindings = false`): el punto 158 sigue
abierto.

**162. Guion de arranque del MIG.**
Qué: con `enable_mig = true`, que cada VM del MIG quede `HEALTHY` en
`gcloud compute instance-groups managed list-instances` y la autocuración no la recree. Según el
código, la imagen (copia de Debian 12) no sirve HTTP y sin guion la verificación de salud falla
siempre; desde el PR #18 el metadato `startup-script` (`files/mig-startup.sh`) levanta el
servicio systemd `bnt-mig-health`, que responde 200 en `mig_health_check_path` y `mig_http_port`
con el `python3` de la imagen. Verificar también que `dig` exista después del arranque: el guion
instala `dnsutils` por el Cloud NAT del spoke y, sin salida a internet, sigue sin fallar. Ningún
despliegue ha encendido el MIG (`enable_mig = false` en los tres entornos).
Dónde: `stages/3-workloads/envs/*/compute.tf:57`; `stages/3-workloads/envs/*/files/mig-startup.sh`.
Si falla: sin indicación en el código; la salida del guion queda en el diario de la VM
(`sudo journalctl -u google-startup-scripts.service`, lo dice el guion).
Verificado el 2026-12-03 con `gcloud compute instance-groups managed list-instances` (MIG de prod, 2 VM, ejecución 47047810616): las dos `HEALTHY`; por SSH con IAP, `which dig` da `/usr/bin/dig` y `curl http://127.0.0.1/healthz` da 200.

**163. Agregar la DR a secretos que ya existen (`secrets_deletion_protection`).**
Falló el 2026-12-03 con `apply.yml` 47055275113 (proyecto viejo, `dr_environments = ["prod"]`
después del primer apply): el plan de `1-base` reemplazaba `bnt-prod-sec-db-password`
(`replicas { location = "us-east4" } # forces replacement`) y el apply se detuvo con `cannot
destroy secret manager secret without setting deletion_protection=false and running terraform
apply`. Antes del error alcanzó a borrar los dos `google_secret_manager_secret_iam_member.runtime`
de ese secreto (el siguiente apply los vuelve a crear). El contenedor no tenía versiones
(`gcloud secrets versions list` → 0), así que el reemplazo no pierde datos (ADR 0015).
Arreglo (PR #20, `ae2a286`): variable `secrets_deletion_protection` de `1-base`, `true` por
defecto; runbook 04 con los tres applies: `false` sin tocar `dr_environments`, luego
`dr_environments` con el entorno, luego `true`.
Verificado el 2026-12-03 con `apply.yml` 47069659045 (proyecto nuevo, paso 1): `1-base` dio
`Plan: 0 to add, 3 to change, 0 to destroy` (los tres contenedores, en el lugar) y las otras
siete raíces `No changes`.
Dónde: `stages/1-base/kms.tf` (`module "secrets"`), `stages/1-base/variables.tf`.

**164. Recursos que crea Google con la VM DNS y el MIG (`drift.yml`).**
Falló el 2026-12-03 con `drift.yml` 47066161826 (proyecto nuevo): las ocho raíces sin cambios,
pero el trabajo de recursos no administrados marcó 3 que crea Google, no una persona: el
`compute.googleapis.com/InstanceGroup` del MIG de prod (mismo nombre y región que el MIG), el
`Disk` de arranque de la VM DNS (se crea con la VM) y `InstanceSettings` de la zona de la VM
DNS. El 2 de diciembre no salieron porque no había VM DNS ni MIG.
Arreglo (PR #20): `unmanaged-resources.py` toma como administrados el grupo de instancias de
cada MIG (`instance_group` o la ruta del MIG con `instanceGroups`) y el disco de
`boot_disk[0].source` de cada VM; `InstanceSettings` va por regla en
`unmanaged-allowlist.txt` (quién lo crea y cuándo es HYPOTHESIS).
Verificado el 2026-12-03 con `gcloud asset search-all-resources --scope=projects/<proyecto>` y
los nueve estados del bucket, a mano con el script: 3 no administrados con el de `main`
anterior, 0 con el del PR #20 (452 recursos).
Con GKE encendido, `drift.yml` 47087125439 (2026-12-03) marcó otros 8 que crea GKE para el
endpoint privado del plano de control: dos subredes `gke-…-pe-subnet` y, en Service Directory,
`goog-psc-default` con un servicio `gk3-…-pe` y su endpoint por clúster. Arreglo (PR #22): reglas
acotadas en `unmanaged-allowlist.txt` (el sufijo `-pe-subnet` y el prefijo `gk3-` son HYPOTHESIS
fuera de este listado).
Verificado el 2026-12-03 con `drift.yml` 47092799901 (`main` en `d774785`, proyecto nuevo con DR
activa y GKE en prod y DR): ocho raíces con `No changes` y `NO ADMINISTRADOS: 0` (1646 recursos
en Cloud Asset, 307 administrados, 1182 hijos y 148 permitidos por regla).
Dónde: `scripts/unmanaged-resources.py` (`build_managed`), `scripts/unmanaged-allowlist.txt`.

---

## 4. Marcadores `VERIFICAR-EN-APPLY` del código

Conteo al 24 nov 2026 (código de `a3d1f62`, rama `r3/cierre`), desde `gcp-datacenter/`:

```bash
grep -rn "VERIFICAR-EN-APPLY" modules stages --include=*.tf | wc -l                       # 136
grep -rln "VERIFICAR-EN-APPLY" modules stages --include=*.tf | wc -l                      # 53 archivos
grep -rn "VERIFICAR-EN-APPLY" modules --include=*.tf | wc -l                              # 57
grep -rn "VERIFICAR-EN-APPLY" stages --include=*.tf | grep -v /envs/ | wc -l              # 52
grep -rn "VERIFICAR-EN-APPLY" stages --include=*.tf | grep /envs/ | wc -l                 # 27 (9 por entorno)
grep -rn "VERIFICAR-EN-APPLY" tests --include=*.tf | wc -l                                # 4 (fuera del conteo)
```

Las raíces de `envs/{dev,qa,prod}` tienen sus marcadores en las mismas líneas (3 en cada spoke
de `2-networks` y 6 en cada raíz de `3-workloads`), así que se listan una vez con `envs/*` y
"(x3)": las 136 líneas son 118 marcadores distintos (57 en módulos, 52 en etapas fuera de
`envs/` y 9 en `envs/*`). Cada fila de las tablas de abajo apunta a una línea con el marcador
y cada marcador tiene su fila: lo comprueba un script que lee las tablas y el código, y en los
`envs/*` exige el marcador en la misma línea de dev, qa y prod (resultado del 24 nov 2026, código
de `a3d1f62`: "malas: 0; marcadores sin fila: 0"). Fuera de los `.tf`, los README, el pipeline, los scripts y
las pruebas tienen marcadores propios (al final de esta sección). "Si falla" cita el código
cuando lo dice; si no, la entrada dice "sin indicación".

Revisado el 2026-12-02 sobre `679ead0` con los `grep` de arriba y un script que compara las
tablas con el código: siguen 136 líneas en 53 archivos;
tres marcadores se habían movido con los arreglos del despliegue (`artifacts.tf:178`,
`observability/main.tf:232` y `:317`) y se corrigieron sus filas ("filas: 118 malas o sin fila:
0"). Las filas con un resultado del despliegue lo dicen en "Qué verificar".

Revisado el 2026-12-03 sobre `2da03a1` (PR #18) con los mismos `grep` y el script: 145 líneas en
56 archivos (62 en módulos, 53 en etapas fuera de `envs/` y 30 en `envs/`), 125 marcadores
distintos; las raíces de `3-workloads` tienen ahora 7 cada una. El PR movió 14 filas
(`cloud-sql/main.tf`, `gke/main.tf` y `runtime_accounts.tf`), que se corrigieron, y agregó 9
líneas con 7 marcadores nuevos, cada uno con su fila: `cloud-sql/main.tf:12`, `:258` y `:291`;
`gke/main.tf:83` y `:149`; `runtime_accounts.tf:259`; y `compute.tf:57` en las tres raíces de
`3-workloads`. También amplió el texto de `firewall.tf:42` del hub. Resultado: "filas: 125;
malas: 0; marcadores sin fila: 0". Ninguna fila nueva está verificada.

### Etapa 0 (`stages/0-bootstrap`)

| Archivo:línea | Qué verificar | Si falla |
|---|---|---|
| `custom_roles.tf:6` | Permisos de los cuatro roles personalizados admitidos en roles de proyecto (punto 33) | Ver punto 33 |
| `custom_roles.tf:92` | Los tres permisos de `<prefix>OffHoursScheduler` bastan para las tres llamadas de los trabajos (puntos 73 y 134) | Ver punto 73 |
| `deny_policy.tf:96` | Con la regla sin etiqueta ampliada a tokens y firmas, Cloud Scheduler con `oauth_token` de `sched` y GKE con `gke-nodes` siguen funcionando (punto 127); ningún apply pide habilitar un servicio (punto 154) | Ver puntos 127 y 154 (una API que falta se agrega en `0-bootstrap`, lo dice el código) |
| `deny_policy.tf:132` | Regla 4: crear llaves de cuentas de servicio falla para la persona y para `tf-base`, y ningún agente de servicio necesita crearlas (punto 155) | Ver punto 155 |
| `deny_policy.tf:143` | Llave de etiqueta con padre proyecto en un proyecto sin organización, y la persona puede ligarla (punto 90) | `enable_protection_tags = false` (punto 90) |
| `deny_policy.tf:165` | Bucket y llavero del estado aceptan la etiqueta; la llave la hereda (punto 91) | Ver punto 91 |
| `deny_policy.tf:184` | Formato del enlace de etiqueta de las cuentas por ID único (punto 92) | Ver punto 92 |
| `deny_policy.tf:200` | `iam.denyAdmin` de la persona, proyecto como padre y las reglas de la denegación (punto 93) | Ver punto 93 |
| `main.tf:77` | `generateServiceIdentity` de cada servicio y agentes de `container`, `compute` y `run` al habilitar sus APIs (punto 94) | Agregar el servicio a la lista (lo dice el código) |
| `main.tf:122` | OS Login en el proyecto: `OS_LOGIN_DISABLED` no lo marca y SSH por IAP con `roles/compute.osLogin` (punto 59) | Ver punto 59 |
| `main.tf:136` | `DEPRIVILEGE` deja la cuenta de Compute por defecto sin `roles/editor` (punto 95) | Ver punto 95 |
| `main.tf:153` | Agente de GKE disponible al habilitar `container`; `tagUser` de proyecto del agente y de `<número>@cloudservices` basta para nodos y VM con etiquetas (punto 137) | Repetir el apply (lo dice el código) |
| `main.tf:263` | Doble región válida en `state_bucket_dual_regions` (punto 31) | Ver punto 31 |
| `main.tf:266` | Permiso del agente de Cloud Storage sobre la llave al crear el bucket (punto 13) | Repetir el apply (propagación de IAM) |
| `main.tf:275` | Presupuesto limitado al proyecto por `projects/<número>` y avisos por correo (punto 96) | Ver punto 96 |
| `org.tf:12` | Con organización: la persona crea las políticas con padre proyecto y `iam.allowedPolicyMemberDomains` no rechaza WIF ni agentes (punto 125) | Ver punto 125 |
| `org.tf:34` | Con `access_policy_id`: la persona crea el perímetro en dry-run y registra violaciones sin bloquear (puntos 5 y 126) | Ver punto 126 |
| `providers.tf:5` | Primer plan con `cloudresourcemanager`, `serviceusage` y `storage` habilitadas (punto 22) | `gcloud services enable` antes del primer plan (lo dice el código) |
| `service_accounts.tf:11` | Cada raíz aplica con su cuenta y sus roles de proyecto (punto 97) | Agregar el rol más chico aquí, nunca en la raíz (lo dice el código) |
| `service_accounts.tf:72` | `storage.buckets.create` con la condición de prefijo (punto 98) | Cláusula `resource.type` de proyecto (lo dice el código) |
| `service_accounts.tf:108` | `tf-wl-<env>` aplica su Cloud SQL, su GKE y su Backup and DR con las condiciones por entorno, y `tf-wl-dev` recibe un rechazo sobre los de prod (puntos 152 y 153) | Ver punto 152 |
| `service_accounts.tf:145` | Condición `modifiedGrantsByRole` en el proyecto, configuración de auditoría de `1-base` y rechazo de otro rol (punto 28) | Ver punto 28 |
| `service_accounts.tf:229` | Hub y spokes aplican con los roles de red (punto 100) | Ver punto 100 |
| `service_accounts.tf:242` | Con `onprem_dns_vm`: el hub crea la VM DNS con `compute.instanceAdmin.v1`, y sin él no (punto 128) | Ver punto 128 |
| `service_accounts.tf:277` | `observability` aplica con los cinco roles de Monitoring (punto 153) | Ver punto 153 |
| `service_accounts.tf:314` | `roles/viewer` alcanza para refrescar todo y `networkmanagement.admin` para las Connectivity Tests (punto 50) | Ver punto 50 |
| `service_accounts.tf:339` | `init`/`plan`/`apply` del backend con las condiciones de estado (punto 1) | Managed folders con IAM propio por prefijo |
| `wif.tf:46` | `job_workflow_ref` y `event_name` del trabajo `apply` de `_terraform-root.yml` dan `attribute.deploy` igual a su entorno (puntos 123 y 156) | Ver punto 156 |
| `wif.tf:99` | Trabajo sin entorno: obtiene `tf-read` con `attribute.environment` y `attribute.deploy` en `none` (punto 124) | Ver punto 124 |

### Etapa 1 (`stages/1-base`)

| Archivo:línea | Qué verificar | Si falla |
|---|---|---|
| `artifacts.tf:89` | CMEK del repositorio de Artifact Registry (punto 41) | Ver punto 41 |
| `artifacts.tf:178` | Binary Authorization: la imagen de un repositorio del proyecto pasa y otra se rechaza (punto 42); con atestadores por entorno, una imagen de dev no entra a prod (punto 139) | Ver puntos 42 y 139 |
| `kms.tf:70` | Cada agente existe antes de recibir el permiso sobre su llave y puede cifrar (punto 103) | Ver punto 103 |
| `main.tf:56` | `tf-base` escribe la configuración de auditoría con la condición y aparecen los registros de acceso a datos (punto 28) | Ver punto 28 |
| `main.tf:152` | Canal de operaciones: la lista acepta correo de Cloud Monitoring (punto 138) | Ver punto 138 |
| `main.tf:167` | Contactos esenciales en el proyecto e idioma (punto 57) | Ver punto 57 |
| `main.tf:194` | SCC publica en el tema con `enforce_in_transit = true` (punto 34) | Ver punto 34 |
| `main.tf:203` | Notificación de proyecto de SCC y permiso de publicación de la cuenta de SCC (puntos 2 y 23) | Ver punto 2 |
| `providers.tf:4` | Todas las APIs aceptan el proyecto de cuota (punto 105) | Sin indicación |
| `runtime_accounts.tf:64` | Usuarios IAM de Cloud SQL de `workload`, `run` y `mig` sin actAs (punto 132) | Ver punto 132 |
| `runtime_accounts.tf:133` | Condición de Cloud SQL por instancias del entorno: entra al suyo, no al de otro entorno (punto 133) | Ver punto 133 |
| `runtime_accounts.tf:151` | Condición del rol del apagado: los tres trabajos en 2xx sobre su entorno y 403 sobre otro (punto 157) | Ver punto 157 |
| `runtime_accounts.tf:194` | El rol del apagado basta para las tres llamadas; concesión condicionada al entorno (puntos 73, 134 y 157) | Ver punto 73 |
| `runtime_accounts.tf:256` | Cuentas de ejecución usables por `3-workloads` en el apply siguiente (punto 131) | Ver punto 131 |
| `runtime_accounts.tf:259` | Con las cuentas en tandas y `time_sleep` (PR #18), el primer apply en un proyecto nuevo las crea sin el 429 de cuentas creadas por minuto (punto 28) | Ver punto 28 |
| `runtime_accounts.tf:420` | Enlace de Workload Identity por clúster: falla sin el pool y funciona después del primer clúster; un pod de otro clúster recibe un rechazo (puntos 46, 135 y 158) | `gke_workload_identity_bindings = false` hasta el primer clúster (lo dice el código) |

### Etapa 2, hub (`stages/2-networks`)

| Archivo:línea | Qué verificar | Si falla |
|---|---|---|
| `dns.tf:22` | Resolución de `onprem_dns_domain` desde un spoke con la VM DNS de `onprem-sim`: zona de peering del hub → zona de reenvío de `onprem-sim` (puntos 7, 36, 129 y 160). Falló el 2026-12-03 con el diseño anterior (reenvío del hub por la VPN) | Ver punto 160 |
| `dns.tf:100` | Registro de Cloud DNS en la VPC `onprem-sim` y detector `DNS_LOGGING_DISABLED` (punto 61) | Ver punto 61 |
| `firewall.tf:22` | VPN, BGP y DNS entrante con la denegación de la política de la VPC hub (punto 112) | Regla `allow` desde `onprem_cidrs`, TCP y UDP 53 (lo dice el código) |
| `firewall.tf:42` | La VM DNS de `onprem-sim` responde a un spoke y la respuesta vuelve por el camino especial de Cloud DNS de `onprem-sim` (puntos 36, 129 y 160); con `onprem_dns_vm`, una VM de un spoke llega a la VM DNS por IP privada (ping, TCP y UDP 53) y las Connectivity Tests hacia ella dan `REACHABLE` (puntos 36 y 50) | Ver puntos 36 y 160 |
| `onprem_dns.tf:26` | VM DNS: `python3` y `systemd` en `debian-12`, servicio `onprem-dns` y `dig` desde un spoke (punto 129) | Ver punto 129 |
| `onprem_dns.tf:30` | Registros del arranque en Cloud Logging o solo en el puerto serie (punto 130) | Leer el puerto serie 1 (lo sugiere el código) |
| `vpn.tf:98` | Con `simulate_onprem = false`, el plan con `tf-read` falla por la denegación (punto 151) | Limitación conocida (§5) |
| `vpn.tf:140` | Anuncios de las dos VPN, preferencia por la primaria y paso a la de DR (punto 37) | Ver punto 37 |

### Etapa 2, spokes (`stages/2-networks/envs/*`)

| Archivo:línea | Qué verificar | Si falla |
|---|---|---|
| `dns.tf:27` (x3) | Imágenes de `pkg.dev` y llamadas a `*.run.app` por el VIP elegido (punto 40) | Ver punto 40 |
| `dns.tf:63` (x3) | `tf-net-<env>` adjunta la zona a la VPC hub y on-premises la resuelve (punto 113) | Sin indicación |
| `firewall.tf:136` (x3) | `tf-wl-<env>` crea la plantilla del MIG y los pools con `tagUser` sobre los valores y sin `tagUser` de proyecto; `tf-net-<env>` lo asigna con `TfNetworkTagManager` (punto 136) | Ver punto 136 |

### Etapa 3 (`stages/3-workloads/envs/*`)

| Archivo:línea | Qué verificar | Si falla |
|---|---|---|
| `compute.tf:57` (x3) | Con `enable_mig`, la VM del MIG queda `HEALTHY` (`gcloud compute instance-groups managed list-instances`) con el guion de arranque `files/mig-startup.sh`, y `dig` existe después del arranque (punto 162) | Ver punto 162 |
| `load_balancing.tf:98` (x3) | Que el mismo grupo de instancias y el mismo NEG sin servidor sirvan a la vez al balanceador externo y al interno | Sin indicación |
| `load_balancing.tf:193` (x3) | El certificado administrado se activa cuando los registros A de `domain_names` apuntan a `lb_ip_address`. Verificado el 2026-12-02 en dev y prod con nombres de sslip.io (`apply.yml` 46971274044 y `gcloud compute ssl-certificates list`): `ACTIVE` el de dev a las 15:20 y los dos hacia las 15:27, hora local; qa no tiene balanceador | Crear los registros en la zona pública (fuera del repositorio) |
| `load_balancing.tf:234` (x3) | Registros de `internal_lb_dns_authorization_records_by_region` y certificado interno de DR `ACTIVE` sin balanceador (punto 54) | Ver punto 54 |
| `main.tf:59` (x3) | El `tagUser` sobre los valores basta para la plantilla del MIG y los pools con etiquetas (punto 136; el 104 quedó resuelto en el código) | Ver punto 136 |
| `operations.tf:58` (x3) | Con `off_hours_shutdown`: respaldo diario de Cloud SQL dentro de la ventana movida y qué pasa los días apagados (punto 76) | Ver punto 76 |
| `operations.tf:66` (x3) | Formato del recurso de Cloud SQL en la asociación de Backup and DR y roles de la cuenta de la bóveda (punto 150) | Ver punto 150 |

### Módulos

| Archivo:línea | Qué verificar | Si falla |
|---|---|---|
| `audit-alerts/main.tf:12` | Que SHA reconozca los filtros de una sola línea y dé por buenas las alertas (punto 58) | Ver punto 58 |
| `audit-alerts/main.tf:23` | Tipo de recurso con que llegan las series de cada métrica (`global`, `gcs_bucket`, `cloudsql_database`) (punto 58) | Ver punto 58 |
| `audit-alerts/main.tf:151` | El buzón acepta correo de Cloud Monitoring (punto 58) | Ver punto 58 |
| `audit-alerts/main.tf:183` | Alerta aceptada justo después de crear la métrica (punto 58) | Repetir el apply (lo dice el código) |
| `backup-dr/main.tf:19` | API `backupdr` habilitada en el proyecto (la habilita `0-bootstrap`) y bóveda en otra región que acepte respaldos de VM y Cloud SQL | Sin indicación |
| `backup-dr/main.tf:21` | El destroy de dev falla mientras la bóveda tenga respaldos dentro de la retención forzada | Ver punto 86 (`destroy.yml` lo avisa en el plan; para la prueba, `enable_backup = false` en dev) |
| `backup-dr/main.tf:32` | La bóveda se crea con `WITHIN_PROJECT` en un proyecto sin organización y recibe los respaldos de VM y Cloud SQL del proyecto (punto 159) | Ver punto 159 |
| `backup-dr/main.tf:46` | Plan de Cloud SQL (`sqladmin.googleapis.com/Instance`) en el proveedor 6.x y roles de la cuenta de la bóveda (salida `vault_service_account`), que ninguna raíz da (punto 150) | Ver punto 150 |
| `backup-dr/main.tf:64` | `log_retention_days` aceptado y recuperación a un punto en el tiempo de esos días (punto 45) | Ver punto 45 |
| `backup-dr/main.tf:98` | Backup for GKE en otra región, complemento activo y permiso del agente de `gkebackup` sobre la llave | Sin indicación |
| `cloud-run/main.tf:10` | Salida directa a la VPC con la red y la subred del spoke como `projects/<proyecto>/...` | Sin indicación |
| `cloud-run/main.tf:35` | `invoker_iam_disabled` y `run.app` no alcanzable desde internet (punto 16). Verificado el 2026-12-02 en dev y prod (punto 16) | Ver punto 16 |
| `cloud-sql/main.tf:12` | Solo prod conserva respaldos al borrar la instancia (PR #18): el plan de qa muestra una actualización en sitio de `settings.retain_backups_on_delete`, sin reemplazo ni reinicio, y el de prod no cambia (punto 85) | Ver punto 85 |
| `cloud-sql/main.tf:19` | `pgaudit.log` con varias clases; la réplica acepta las mismas banderas | Ver punto 14 |
| `cloud-sql/main.tf:112` | Segundo plan sin cambios en `backup_configuration` con el plan de Backup and DR asociado (punto 45) | `ignore_changes` sobre ese bloque (lo dice el código) |
| `cloud-sql/main.tf:215` | Agente de Cloud SQL con permiso sobre `kms_key` (lo da `1-base`, punto 103) | Sin indicación |
| `cloud-sql/main.tf:217` | Conexión de PSA de la red existente antes del create (punto 111) | Sin indicación |
| `cloud-sql/main.tf:226` | Con la instancia detenida a mano y `allow_scheduled_stop = false`, el plan falla con el mensaje de la `postcondition`; con `true`, sin cambios en `activation_policy` (punto 75) | Ver punto 75 |
| `cloud-sql/main.tf:258` | Con `promote_replica` (`dr_active`, PR #18): después de promover con gcloud el plan no reemplaza la réplica, y sin la promoción previa el apply la promueve (punto 24) | Ver punto 24 |
| `cloud-sql/main.tf:291` | Respaldos y PITR que deja la promoción, ajustados en sitio sin reiniciar la instancia (punto 24) | Ver punto 24 |
| `cloud-sql/main.tf:393` | Réplica REGIONAL entre regiones con CMEK; retraso de replicación por debajo de 15 min | Si el retraso supera 15 min, el objetivo de RPO no se cumple (README del módulo) |
| `cloud-sql/main.tf:429` | Roles condicionados por `resource.name` y entrada con token IAM, solo con `grant_iam_login_roles = true`: las raíces pasan `false` y los da `1-base` (puntos 14 y 133) | Ver punto 14 |
| `compute-mig/main.tf:72` | Etiquetas seguras de la plantilla en las instancias y reglas `lb_backend` aplicadas | Sin indicación |
| `compute-mig/main.tf:164` | `max_surge_fixed` igual al número de zonas del MIG regional | Sin indicación |
| `compute-mig/main.tf:208` | Con `business_hours`: política sin señal de CPU, 0 VM fuera del horario y `min_replicas` dentro (punto 72) | Ver punto 72 |
| `dns/main.tf:92` | El filtro devuelve las IP de reenvío entrante (y solo esas) al terminar el apply | Sin indicación |
| `filestore/main.tf:48` | Permiso del agente sobre la llave (lo da `1-base`), PSA sobre la VPC del spoke y `deletion_protection_enabled` en el tier | Sin indicación |
| `firewall/main.tf:25` | Etiquetas seguras con padre proyecto sin organización y formato de `purpose_data` (punto 110) | Ver punto 110 |
| `gke/main.tf:47` | Plano de control con Private Service Connect (punto 8) | Ver punto 8 |
| `gke/main.tf:59` | Endpoint privado alcanzable desde la VPC del spoke y los rangos autorizados (el peering del plano de control no es transitivo) | Bastión en el spoke o endpoint por DNS (no construido, README del módulo) |
| `gke/main.tf:83` | Sin grupo (`authenticator_security_group = null`, PR #18), el clúster se crea sin `authenticator_groups_config` y el segundo plan no muestra cambios en él (punto 161) | Ver punto 161 |
| `gke/main.tf:149` | La API acepta `security_posture_config` con `mode = BASIC` y `vulnerability_mode = VULNERABILITY_DISABLED` al crear el clúster (punto 161) | Ver punto 161 |
| `gke/main.tf:161` | `node_config` del pool por defecto eliminado sin diferencias en el segundo plan | Ya se ignora en `lifecycle` |
| `gke/main.tf:263` | Nodos con las etiquetas seguras del spoke: `tagUser` de proyecto del agente (0-bootstrap), `tagHoldAdmin` y `tagUser` sobre el valor (spoke) (puntos 136 y 137) | Ver punto 136 |
| `gke/main.tf:300` | Con `scheduled_scaling`: plan sin cambios en los pools y el clúster después de un apagado y un encendido (punto 71) | Ver punto 71 |
| `hybrid-connectivity/main.tf:143` | Interfaces y sesiones BGP de los attachments DEDICATED y PARTNER | Sin indicación |
| `load-balancer/main.tf:187` | Certificado administrado ACTIVE cuando los registros A apuntan a la IP; puede tardar hasta 60 min. Verificado el 2026-12-02 (ver `load_balancing.tf:193`): unos 2 min (dev) y 9 min (prod) después del fin del apply 46971274044, a las 15:18 hora local | Crear los registros A |
| `load-balancer/main.tf:357` | Certificado interno tras los registros de `dns_authorization_records`; una CA pública no emite para `*.internal` | Usar `certificate_manager_certificates` |
| `load-balancer/main.tf:463` | On-premises llega al balanceador interno de DR por las dos VPN (punto 44) | Ver punto 44 |
| `log-export/main.tf:18` | Que la API de Cloud Storage acepte el número de proyecto (`project_number`); ninguna raíz lo pasa (punto 27, obsoleto) | Sin indicación |
| `log-export/main.tf:54` | Bloqueo sobre un bucket ya creado (punto 15) | Ver punto 15 |
| `log-export/main.tf:86` | Permiso del agente de Cloud Storage sobre la llave al crear el bucket (punto 15) | Repetir el apply |
| `log-export/main.tf:96` | Exclusiones del sink y escritura de su identidad en el bucket con CMEK (puntos 108 y 149) | Sin indicación |
| `memorystore/main.tf:65` | Permiso del agente sobre la llave (lo da `1-base`) y PSA sobre la VPC del spoke | Sin indicación |
| `network-hub/variables.tf:104` | Flow logs al 100 % sin hallazgo de `VPC_FLOW_LOGS_SETTINGS_NOT_RECOMMENDED` y volumen contra la estimación (punto 62) | Ver punto 62 |
| `network-spoke/main.tf:160` | Una conexión de PSA por VPC spoke del proyecto y su destroy después de borrar las instancias de `3-workloads` (puntos 87 y 111) | Ver punto 87 (volver a lanzar `destroy.yml` pasado el plazo que documenta PSA) |
| `network-spoke/main.tf:186` | Dos spokes no crean su peering a la vez; las rutas BGP llegan al spoke (punto 6) | El pipeline aplica los entornos en serie |
| `network-spoke/variables.tf:115` | Lo mismo en los spokes; dev y qa con 0.5 sí se marcan (punto 62) | Ver punto 62 |
| `observability/main.tf:13` | `starts_with()` y `metadata.user_labels.env` aceptados en alertas, SLO y tablero; cada entorno ve solo sus series (punto 115) | Sin indicación |
| `observability/main.tf:75` | Los buzones de `notification_emails` existen y aceptan las alertas | Sin indicación |
| `observability/main.tf:232` | La alerta de memoria de VM necesita Ops Agent | Sin él la condición queda sin datos |
| `observability/main.tf:317` | SLI por solicitudes con los filtros del balanceador y `select_slo_burn_rate` con tráfico real | Sin indicación |
| `off-hours-shutdown/main.tf:97` | Trabajos de Cloud Scheduler en 2xx con el token de la cuenta `-sched` y operación de la API en `DONE` (puntos 70 y 71) | Ver punto 70 |
| `off-hours-shutdown/main.tf:101` | `setSize` de un pool regional cuenta `nodeCount` por zona; la operación del primer paso termina antes del segundo (punto 71) | Ver punto 71 |
| `org/main.tf:22` | Con organización: ubicaciones permitidas (punto 3) | Ver punto 3 |
| `org/main.tf:56` | Con organización: agentes de servicio y WIF con `iam.allowedPolicyMemberDomains` (puntos 106 y 125) | Sin indicación |
| `org/main.tf:67` | Con organización: política con padre proyecto y `orgpolicy.policyAdmin` de la persona que aplica `0-bootstrap` (punto 125; el 107 quedó resuelto en el código) | Ver punto 125 |
| `secrets/main.tf:21` | Agente de Secret Manager con permiso sobre las llaves antes de crear los secretos | Lo da la raíz que llama al módulo (`1-base`) |
| `storage/main.tf:86` | Agente de Cloud Storage con permiso sobre la llave (lo da `1-base`); llave de `us` para un bucket con `custom_placement_config` | Sin indicación |
| `storage/main.tf:89` | Con organización: `gcp.resourceLocations` y la doble región (punto 3) | Ver punto 3 |
| `vpc-sc/main.tf:42` | Con `access_policy_id`: perímetro en dry-run sin bloque `status` (puntos 109 y 126) | Sin indicación |
| `vpc-sc/main.tf:140` | Con `access_policy_id`: regla de entrada de las cuentas del pipeline (puntos 5 y 126) | Ver punto 5 |

### Marcadores fuera de los `.tf`

No entran en el conteo de arriba. Líneas al 24 nov 2026 (código de `a3d1f62`); los README que
se están editando en esta misma revisión (`tests/README.md`) se citan sin línea. Los README de
los módulos que solo remiten al marcador de su `main.tf` (`audit-alerts`, `cloud-sql`, `dns`,
`firewall`, `network-spoke`) no se listan: su punto es el de la fila del `.tf`. Tampoco las
menciones del README de `gcp-datacenter/`, que citan sus puntos.
Revisado el 2026-12-03 sobre `2da03a1` (PR #18): se corrigieron las líneas que el PR movió
(`stages/2-networks/README.md`, `destroy.yml` y `destroy-orphans.py`; en este, la fila apuntaba
desde antes una línea arriba de cada marcador) y la de `scripts/unmanaged-resources.py`, que
decía 54 con el marcador en la 61 desde antes del PR. El PR no agregó marcadores fuera de los `.tf`: los del
README de `cloud-sql` remiten a su `main.tf`, y el del runbook 04 al punto 24.

| Archivo y línea | Qué verificar | Punto |
|---|---|---|
| `stages/0-bootstrap/README.md`, línea 150 | Valor de `job_workflow_ref` cuando `apply.yml` y `destroy.yml` llaman a `_terraform-root.yml` con ruta local | 156 |
| `modules/backup-dr/README.md`, línea 29 | La bóveda con `WITHIN_PROJECT` en un proyecto sin organización | 159 |
| `stages/2-networks/README.md`, línea 87 | La VPN y el reenvío DNS entrante con la denegación de la política del hub | 112 |
| `stages/2-networks/README.md`, línea 95 | VM DNS de `onprem-sim`: `python3`, el servicio y `dig` desde un spoke | 129 |
| `stages/2-networks/README.md`, línea 111, "Enrutamiento con dos VPN" | Regreso asimétrico entre las dos VPN | 38 |
| `stages/2-networks/README.md`, línea 147 | `compute.securityAdmin` alcanza para las políticas de firewall de red globales | 100 |
| `stages/2-networks/envs/*/README.md` (x3), línea 126 | Los roles del spoke alcanzan, en especial `servicenetworking.networksAdmin` y el rol de etiquetas sin organización | 100 y 136 |
| `.github/workflows/_terraform-root.yml`, líneas 16 y 36 | `tf-read` refresca cada recurso; misma huella que el apply | 50 y 117 |
| `.github/workflows/_terraform-root.yml`, línea 32 | `@refs/heads/main` y no un SHA en `job_workflow_ref` del trabajo `apply` | 156 |
| `.github/workflows/drift.yml`, línea 270 | Cuota de `cloudasset` con `tf-read` y el proyecto mismo en el listado | 60 y 118 |
| `.github/workflows/destroy.yml`, línea 224 (y la HYPOTHESIS de la línea 10) | Tiempo del índice de Cloud Asset y el proyecto mismo en el listado; destroy de la red días después | 85, 87 y 118 |
| `scripts/unmanaged-resources.py`, línea 61 | Proyecto mismo en el listado, formato de `name` y lista de permitidos | 49 y 118 |
| `scripts/unmanaged-allowlist.txt`, línea 11 | Reglas escritas con la documentación de Google, no con el proyecto real (también la de DockerImage) | 49 y 142 |
| `scripts/destroy-orphans.py`, líneas 109 y 110 (y su mención en `scripts/selftest.sh`) | `labels`, `additionalAttributes.email` y el proyecto mismo en el listado; restos de GKE | 85 y 140 |
| `tests/README.md`, cuatro marcadores | Cuotas de las pruebas en paralelo; patrón `*` y `:latest`; trazas de la VPN hacia `onprem-sim`; `cloudasset.assets.searchAllResources` de quien corre la prueba | 119, 120, 50 y 85 |
| `tests/helpers/project.go`, línea 70 | Cuotas de las pruebas en paralelo | 119 |
| `tests/helpers/env.go`, línea 60 | El patrón con `*` final admite `:latest` | 120 |
| `tests/e2e/smoke_test.go`, línea 37 | Permisos de `tf-read` y resultado de cada prueba | 50 |
| `tests/e2e/config_example_test.go`, línea 28 | El patrón del ejemplo con `*` final | 120 |
| `tests/e2e/e2e_test.go`, línea 143 | `cloudasset.assets.searchAllResources` de quien corre la prueba | 85 |
| `tests/e2e/stages_test.go`, línea 92 | Quien opera la prueba con suplantación necesita `iam.serviceAccountTokenCreator` sobre las cuentas (la etapa 0 no lo da) | §5, "Sin acceso de emergencia" |
| `tests/integration/compute_mig_test.go`, línea 55 | El JSON de `managed list` trae el autoescalador asociado | 72 |
| `tests/integration/off_hours_shutdown_test.go`, línea 20 | Cloud Scheduler sin app de App Engine en el proyecto de pruebas | 81 |
| `tests/fixtures/cloud-run/main.tf`, líneas 54 y 88; `tests/fixtures/compute-mig/main.tf`, línea 53; `tests/fixtures/support/cmek/main.tf`, línea 47 | CMEK y agentes de servicio en los fixtures; la política de Binary Authorization del proyecto de pruebas no bloquea la imagen | 94 y 120 |

---

## 5. Alcance no cubierto y limitaciones conocidas

No son fallas que el apply vaya a descubrir: son decisiones o huecos conocidos. Cada uno dice
qué, dónde y qué hacer si llega a importar.

**Cloud IDS y Private Service Connect no se construyen.** La especificación los menciona como
servicios, no como configuración mínima (contrato §8). Si se piden: módulo nuevo y ADR.

**Cuotas compartidas por todo el proyecto.** Los tres entornos, el hub y `onprem-sim`
comparten las cuotas de redes, peerings, CPU e IP por región e instancias de Cloud SQL (ADR 0029
§10; punto 9). Un entorno que crece puede dejar sin cuota a otro. Si importa: aumentos de cuota
antes de desplegar prod completo. Desde el 24 nov 2026 las pruebas de integración de Terratest no
pueden correr en el proyecto de la landing zone (`scripts/terratest-project-check.py`, punto
119).

**Lo que ya no separa a los entornos (riesgo aceptado del ADR 0029 §9).** Dentro del proyecto
único, después de la re-revisión de seguridad (r2/seg2):
- `tf-wl-<env>` tiene condicionados a su entorno `cloudsql.admin`, `container.clusterAdmin`,
  `backupdr.admin` y `storage.admin` (puntos 152 y 153), pero sin condición los roles de
  Compute, Cloud Run, Memorystore, Filestore, Backup for GKE, Certificate Manager y Monitoring
  (`stages/0-bootstrap/service_accounts.tf:279`). Lo frena la revisión del plan antes del apply
  (ADR 0025), no un control técnico. Los cuatro riesgos residuales del ADR 0029 §9:
  1. `compute.instanceAdmin.v1` sin condición: cambiar los metadatos de las VM y de los nodos de
     GKE de prod da `root` con la cuenta de esa VM (secretos, Cloud SQL o imágenes de prod), y
     detener o borrar VM de prod. Lo detectan solo los registros de auditoría; la alerta no está
     construida (backlog);
  2. un MIG creado con la plantilla de prod que ya existe obtiene VM con la cuenta `mig` de prod
     sin `actAs` (HYPOTHESIS de la re-revisión);
  3. GKE evalúa `clusters.create` sobre el proyecto: `tf-wl-dev` podría crear un clúster con un
     nombre de prod que aún no exista, y `1-base` ya enlazó ese `principalSet` a la cuenta
     `workload` de prod (punto 158);
  4. Memorystore, Filestore, Backup for GKE, los planes y las asociaciones de Backup and DR, las
     alertas y canales de Monitoring, y los usuarios y bases de Cloud SQL quedan sin límite por
     entorno.
- Desde el 24 nov 2026 (r2/identidad) `tf-wl-<env>` ya no puede adjuntar una cuenta de prod a una
  VM: las cuentas de ejecución las crea `1-base` y `tf-wl-<env>` solo tiene `serviceAccountUser`
  sobre las de su entorno (puntos 131 a 135);
- con `onprem_dns_vm = true`, la cuenta del hub tiene `compute.instanceAdmin.v1` sin condición y
  podría cambiar o borrar las VM de los entornos (punto 128);
- los agentes de servicio son uno por proyecto y tienen permiso sobre las llaves de los tres
  entornos (punto 103); el de Cloud Run lee los repositorios de los tres entornos
  (`stages/1-base/artifacts.tf:121`);
- Binary Authorization tiene una sola política. Sin atestadores por entorno su lista de
  permitidos es global: una imagen del repositorio de dev pasa en prod (punto 42; desviación del
  ADR 0029 §4). Con `binary_authorization_env_attestors` los clústeres de GKE exigen la
  atestación de su entorno, pero Cloud Run solo tiene la regla por defecto (punto 139);
- la cuenta del apagado tiene el rol condicionado a la instancia y los clústeres de su entorno
  (punto 157), pero `tf-wl-dev` y `tf-wl-qa` tienen `cloudscheduler.admin` sin condición y pueden
  cambiar o borrar los trabajos del otro entorno;
- el pool de Workload Identity es uno por proyecto. El enlace es por clúster: cualquier pod de
  `<prefix>-<env>-<app>-gke[-dr]` con una cuenta de Kubernetes anotada obtiene la cuenta
  `workload` de ese entorno, y un pod de otro clúster no (puntos 46, 135 y 158). Desde la
  re-revisión `tf-wl-<env>` ya no tiene permisos sobre los objetos de Kubernetes.

**Protección de la etapa 0 si las etiquetas fallan.** Si la etiqueta de protección no funciona
sin organización (punto 90), la denegación por etiqueta desaparece. Desde el 24 nov 2026
(r2/identidad) `tf-wl-<env>` ya no tiene `iam.serviceAccountUser` ni
`<prefix>TfServiceAccountManager` en el proyecto, así que ya no tiene el camino para cambiar el
IAM de `tf-base` y tomar su identidad. Queda `tf-base`, con `<prefix>TfServiceAccountManager`
sin condición (`stages/0-bootstrap/service_accounts.tf:214`): sin la etiqueta podría cambiar el
IAM de las otras cuentas del pipeline. La regla sin etiqueta le niega pedir sus tokens o firmas
(punto 127); que eso baste para impedir la toma de identidad es HYPOTHESIS, porque actAs sigue
permitido. Tampoco puede crear llaves de ninguna cuenta: la regla 4 vale para todos, con o sin
etiqueta (punto 155). Las cuentas de spoke tienen `<prefix>TfNetworkTagManager`
(`stages/0-bootstrap/service_accounts.tf:250`), que alcanza el IAM del valor de protección pero
no liga ni quita etiquetas de recursos (lo dice `stages/0-bootstrap/custom_roles.tf`).

**`tf-read` lee todos los estados y la toma cualquier trabajo del repositorio.** Incluido el
estado del hub con el secreto de la VPN (punto 122). No cambió con `attribute.deploy`.

**Las políticas de organización y el perímetro los aplica una persona.** Desde el 24 nov 2026
(r2/identidad) ninguna cuenta del pipeline tiene `orgpolicy.policyAdmin` ni roles de la política
de acceso: los aplica la persona de `0-bootstrap` (`stages/0-bootstrap/org.tf`) con esos roles en
la organización (puntos 125 y 126). Un cambio a esas políticas no pasa por el plan revisado de
`apply.yml`: lo aplica la persona a mano, como el resto de la etapa 0 (runbook
[01](runbooks/01-arranque-etapa-0.md)).

**VPC-SC y políticas de organización solo con organización.** Sin `org_id` en `0-bootstrap` no
hay políticas de organización (ubicaciones, dominios, IP externas y las demás de `modules/org`),
y sin `access_policy_id` no hay perímetro; con ellos, el perímetro queda siempre en dry-run
(HYPOTHESIS que todo eso funcione sobre el proyecto: puntos 3, 5, 106, 109, 125 y 126). Los
controles del CIS que dependen de eso quedan como "Solo con organización" en
[`cumplimiento-cis.md`](cumplimiento-cis.md).

**El acceso de emergencia es la persona dueña del proyecto.** Quien crea el proyecto queda como
`owner` y es quien aplica la etapa 0; nadie más tiene `iam.serviceAccountTokenCreator` sobre las
cuentas de raíz. Las operaciones manuales de los runbooks (rotar o deshabilitar una llave,
promover la réplica, un apply con `-target`) exigen esa persona o una concesión temporal suya,
auditada; el procedimiento no está escrito.

**Límites del apagado fuera de horario (ADR 0028).** Construido para dev y qa
(`off_hours_shutdown`); estos huecos quedan a propósito:
- Sin alerta si un trabajo de Cloud Scheduler falla, y el trabajo solo ve la respuesta inicial
  de la API, no el final de la operación. Si se necesita: una alerta de Cloud Monitoring sobre
  los registros de Cloud Scheduler (propuesta).
- Memorystore, Filestore, la cuota del clúster de GKE, los balanceadores, Cloud Armor, Cloud
  NAT, la VPN y el almacenamiento y la IP de Cloud SQL se siguen cobrando de noche.
- Durante el horario, el MIG con el apagado tiene `mig_min_replicas` VM fijas, sin autoescalado
  por CPU (el programa de escalado es la única señal).
- No hay flujo para lanzar a mano el trabajo de encendido: las personas tienen solo lectura, así
  que encender antes de hora necesita una identidad con `cloudscheduler.jobs.run` (por ejemplo,
  un flujo nuevo con la cuenta `tf-wl-<env>`, no construido).
- Las alertas de dev y qa pueden dispararse de noche (punto 79).

**`destroy.yml` solo destruye las cargas de dev y qa y, si se pide, su spoke.** prod, el hub,
`1-base` y la etapa 0 no tienen flujo de destroy; se desmontan a mano con la guía
[`guia-colaborador-gcp.md`](guia-colaborador-gcp.md). Lo del entorno que vive en `1-base`
(llaves, repositorios y contenedores de secretos) se queda a propósito (ADR 0029 §8). Además,
los entornos de GitHub dev y qa no piden revisores: la barrera humana del destroy es la
confirmación escrita, y cualquiera con permiso de lanzar flujos en el repositorio puede pedirlo
([`pipeline.md`](pipeline.md) §1.5, "Aprobación"). Si importa: revisores obligatorios en esos
entornos (también frenan los apply).

**Servicios de PSA y plano de control de GKE no alcanzables desde on-premises.** Cloud SQL,
Memorystore y Filestore (rango `psa`, `10.X.176.0/20`) y el endpoint privado de GKE viven detrás
de otro peering dentro del spoke; el peering no es transitivo, así que el hub y on-premises no
llegan a ellos aunque el hub anuncie el /16 completo (ADR 0003 y 0012). Si on-premises los
necesita: proxy o bastión en el spoke, endpoint de GKE por DNS, o exportar las rutas del peering
de servicios (por verificar).

**On-premises simulado: VM DNS opcional.** Por defecto la VPC `onprem-sim` no tiene VM: la zona
de reenvío existe pero nadie responde. Desde el 24 nov 2026 hay una VM DNS de prueba como código,
opcional (`onprem_dns_vm = true` en `0-bootstrap` y en `2-networks`, que exige
`simulate_onprem`; `stages/2-networks/onprem_dns.tf`). Mientras esté activa, el hub tiene
`compute.instanceAdmin.v1` sin condición (punto 128). El camino de red ya está construido (la
política de firewall de red de `onprem-sim`); las pruebas son los puntos 36 y 129.

**El modo on-premises real no se puede aplicar desde el pipeline.** Con `simulate_onprem =
false`, el hub lee el secreto de la VPN con una fuente de datos en cada plan, también en los
trabajos `plan` con `tf-read`, que no puede leerlo (la denegación se lo niega): el plan del hub
falla en el pipeline, cerrado, sin que el secreto salga (`stages/2-networks/vpn.tf:98`, punto
151). Salidas propuestas en el código, no construidas: que el plan del hub corra con `tf-net` en
el entorno `common`; que el valor nunca entre al plan, con un atributo de solo escritura
(Terraform 1.11 o posterior; el repositorio admite 1.9); o leerlo solo en el apply con `tf-net`,
lo que exige que el plan revisado y el del apply tengan la misma huella. Las tres cambian el
pipeline o la versión mínima. Con `simulate_onprem = true` (por defecto) no se lee ningún secreto.

**WIF: las cuentas de escritura solo desde `_terraform-root.yml` en `main`.** El
proveedor confía en el ID numérico del repositorio y del dueño (ADR 0023). Desde el 24 nov 2026
las cuentas de raíz solo aceptan tokens con `attribute.deploy` igual a su entorno: entorno de
GitHub, `ref = refs/heads/main`, `job_workflow_ref` igual a
`<dueño>/<repo>/.github/workflows/_terraform-root.yml@refs/heads/main` y `event_name` igual a
`push` o `workflow_dispatch` (r2/identidad y, con el flujo y el evento exactos, r2/seg2; ADR 0029
§3, puntos 123, 124 y 156). Un flujo nuevo del repositorio que llame a `_terraform-root.yml` con
otro evento, o cualquier otro flujo, obtiene `'none'`. La configuración de
los entornos de GitHub queda como segunda barrera: revisores (punto 12) y ramas de despliegue
(punto 121). `tf-read` la toma cualquier trabajo del repositorio (punto 122).

**Riesgos residuales de la identidad del pipeline (ADR 0023).** `tf-base` administra el IAM de
los contenedores de secretos (`<prefix>TfSecretContainerAdmin`; la denegación le niega leer
valores), el IAM de las cuentas de ejecución, el IAM de personas de solo lectura y la
configuración de auditoría. Desde el 24 nov 2026 `tf-wl-<env>` ya no asigna IAM de secretos, de
llaves ni de proyecto, y Conftest rechaza todo IAM de proyecto y de cuentas de servicio en las
raíces de entorno (punto 146). Los frena la revisión del plan antes del apply (ADR 0025), no un
control técnico. Nadie, tampoco `tf-base`, puede crear llaves de cuentas de servicio (regla 4,
punto 155).

**Una sola región en México.** Si se exigiera residencia de datos, `northamerica-south1` no
tiene región de DR en el país (ADR 0002): habría que aceptar DR entre zonas o una región de DR
fuera de México, y reabrir el ADR.

**Memorystore sin AUTH.** AUTH queda apagado para no guardar la cadena en el estado (ADR 0015,
`modules/memorystore`). La caché confía en la red: IP privada, firewall del spoke y TLS (y, con
organización, el perímetro opcional en dry-run). Si se exige autenticación por cliente:
Memorystore for Redis Cluster con IAM.

**El secreto compartido de la VPN vive en el estado cifrado.** En los dos modos el valor queda en
el estado de `2-networks/hub` (CMEK de la etapa 0; ADR 0006), que leen `tf-net` y `tf-read`
(punto 122). Rotarlo recrea el túnel (`shared_secret` fuerza el reemplazo); con on-premises real
se rota de a un túnel con `onprem_vpn_secret_version_overrides` mientras los otros tres mantienen
la conectividad (README de `stages/2-networks`).

**Nombres de objetos del bucket de estado visibles para todas las cuentas de raíz.** La
cláusula `resource.type == "storage.googleapis.com/Bucket"` que permite listar deja ver los
nombres (no el contenido) de todos los prefijos (contrato §6.2, ADR 0010). Si importa: managed
folders.

**Planes de ejemplo de Conftest, parte escritos a mano.** `policies/fixtures/` tiene 43 planes
(`ls policies/fixtures | wc -l` → 43); 18 son recortes de un `terraform show -json` real de un
ejemplo sin GCP (`ls policies/fixtures | grep -c _real_` → 18, 24 nov 2026, código de
`a3d1f62`) y los demás están escritos a mano. Ninguno sale de un plan contra GCP: con GCP,
regenerar al menos uno por regla desde un plan real (puntos 146 y 147).

**Recursos no administrados sin correr.** El trabajo de `drift.yml` que compara Cloud Asset
Inventory con los estados está construido y probado con datos de ejemplo
(`scripts/testdata/unmanaged/`), pero no se ha corrido contra el proyecto real (puntos 49 y 118).

**Terratest nocturno en rojo hasta configurar sus compuertas.** Sin `TEST_ALLOW_EXPENSIVE` y
sus datos, las pruebas se omiten y `terratest.yml` falla porque el máximo de omitidas es 0
(`TERRATEST_MAX_SKIPS`; [`pipeline.md`](pipeline.md) §1.4). Desde el 24 nov 2026
(r2/pipeline), con `TERRATEST_ORG_ID` vacío las pruebas que solo valen con organización
(`TestOrg` y `TestVPCSC`) se omiten con la marca `[sin-organizacion]` y no cuentan contra ese
máximo (punto 145).

**Imagen de las pruebas y Binary Authorization.** `tests/e2e/config.example.json` y
`tests/helpers/env.go` usan por defecto `us-docker.pkg.dev/cloudrun/container/hello`, que la
política de `1-base` solo admite si `binary_authorization_allowlist_patterns` la incluye (el
ejemplo de la prueba lo hace; punto 120). Con la lista global (sin atestadores por entorno),
ese patrón también vale para prod mientras esté puesto. La configuración de ejemplo de la prueba deja `enable_vpn_dr = true`:
crea ocho túneles.

**Nadie puede cargar valores de secretos.** Los contenedores se crean sin valores (ADR 0015) y
las versiones las carga "el equipo dueño fuera de Terraform", pero ningún grupo recibe
`roles/secretmanager.secretVersionAdder` (`stages/1-base`). Definir el grupo y otorgarlo en
`1-base` por secreto (propuesta) antes de dar de alta aplicaciones con secretos.

**El grupo de soporte no tiene permiso de IAP.** La política de firewall de red del spoke
permite el rango de IAP hacia las VM con `iap_ssh`, pero ningún grupo recibe
`roles/iap.tunnelResourceAccessor` ni OS Login. Si se necesita acceso por IAP: asignarlo a un
grupo en `1-base` (propuesta).

**Una aplicación con cargas por entorno.** La raíz `3-workloads/envs/<env>` tiene un solo
`application` y un solo prefijo de estado (`3-workloads/<env>`). `1-base` puede crear
repositorios y secretos para varias aplicaciones, pero las cargas de una segunda aplicación
necesitan otra raíz u otro espacio de trabajo, que `apply.yml` y `drift.yml` no recorren
(runbook 02).

**Memorystore y Filestore sin DR.** Solo existen en la región primaria
(`stages/3-workloads/envs/*/data.tf`); con la región caída no hay caché ni NFS hasta crearlos en
`dr_region`, y sus datos no se replican.

**Restauración de Backup for GKE no construida.** Hay plan de respaldo, no plan de restauración;
restaurar en el clúster de DR es un paso manual (runbook 04).

**Terratest y prueba de extremo a extremo sin ejecutar.** `tests/` compila y sus fixtures
validan con `terraform validate`, pero ninguna prueba se ha corrido contra GCP; ningún criterio
de ejecución está demostrado.
