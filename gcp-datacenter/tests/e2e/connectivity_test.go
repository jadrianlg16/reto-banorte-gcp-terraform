package e2e

import (
	"context"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/gruntwork-io/terratest/modules/terraform"

	"gcp-datacenter/tests/helpers"
)

// connectivityCheck es una prueba de Network Intelligence Center (Connectivity Tests). Es un
// análisis de la configuración (rutas, firewall, peering, VPN): no envía tráfico ni necesita VM.
type connectivityCheck struct {
	name      string
	project   string   // proyecto donde se crea la prueba
	args      []string // origen y destino para gcloud network-management connectivity-tests create
	expect    string   // expectReachable, expectNotReachable o expectRouted
	rationale string
}

// Resultados esperados de una prueba de conectividad.
const (
	expectReachable    = "REACHABLE"     // result REACHABLE
	expectNotReachable = "NOT_REACHABLE" // result UNREACHABLE
	expectRouted       = "ROUTED"        // result definido y ningún descarte por ruta
)

// hostInCIDR devuelve la n-ésima dirección de un rango (n = 10 queda dentro de cualquier /28).
func hostInCIDR(cidr string, n int) (string, error) {
	p, err := netip.ParsePrefix(cidr)
	if err != nil {
		return "", err
	}
	a := p.Masked().Addr()
	for i := 0; i < n; i++ {
		a = a.Next()
	}
	if !p.Contains(a) {
		return "", fmt.Errorf("%s no tiene %d direcciones", cidr, n)
	}
	return a.String(), nil
}

// projectFromSelfLink devuelve el proyecto de un self_link o nombre de recurso
// (".../projects/<proyecto>/global/networks/<red>"). Todo vive en el proyecto único (ADR 0029):
// el spoke ya no tiene salida host_project_id y el proyecto sale de su network_self_link.
func projectFromSelfLink(link string) (string, error) {
	parts := strings.Split(link, "/")
	for i := 0; i+1 < len(parts); i++ {
		if parts[i] == "projects" && parts[i+1] != "" {
			return parts[i+1], nil
		}
	}
	return "", fmt.Errorf("sin proyecto en %q", link)
}

// networkURI convierte un network_self_link ("https://www.googleapis.com/compute/v1/projects/
// <proyecto>/global/networks/<red>") al formato que acepta `gcloud network-management
// connectivity-tests create` ("projects/<proyecto>/global/networks/<red>"). Con la URL completa
// gcloud falla antes de llamar a la API ("Invalid value for flag source_network"; visto el
// 2026-12-02, ejecución 46933340320).
func networkURI(link string) (string, error) {
	i := strings.Index(link, "projects/")
	if i < 0 || !strings.Contains(link[i:], "/global/networks/") || strings.HasSuffix(link, "/") {
		return "", fmt.Errorf("no es una red de VPC: %q", link)
	}
	return link[i:], nil
}

// appSourceIP devuelve una IP de la subred app de un spoke (salida subnets de 2-networks/envs).
func appSourceIP(t *testing.T, ctx context.Context, spoke *stageRun) (string, error) {
	subnets := terraform.OutputMapOfObjectsContext(t, ctx, spoke.opts, "subnets")
	app, ok := subnets["app"].(map[string]any)
	if !ok {
		return "", fmt.Errorf("%s: sin subred app", spoke.Key)
	}
	return hostInCIDR(helpers.PathString(app, "cidr"), 10)
}

// optionalOutput lee una salida de texto que puede ser null a propósito (recurso
// deshabilitado). Devuelve ("", false, nil) con null y un error si la raíz no declara la salida
// o no se pudo leer: un error nunca debe confundirse con "deshabilitado". Terraform no guarda en
// el estado las salidas con valor null, así que `terraform output <clave>` falla para ellas
// (lb_ip_address de dev sin balanceador, 2026-12-02): una salida ausente cuenta como null solo
// si la raíz la declara (declaresOutput) y tiene otras salidas: un estado vacío (raíz sin aplicar
// o destruida) da `{}` y es un error, no "deshabilitado".
func optionalOutput(t *testing.T, ctx context.Context, opts *terraform.Options, key string) (string, bool, error) {
	all, err := terraform.OutputAllContextE(t, ctx, opts)
	if err != nil {
		return "", false, fmt.Errorf("salidas de %s: %w", opts.TerraformDir, err)
	}
	return optionalFromOutputs(all, key, opts.TerraformDir)
}

// optionalFromOutputs es la decisión de optionalOutput sobre las salidas ya leídas de dir.
func optionalFromOutputs(all map[string]any, key, dir string) (string, bool, error) {
	v, err := outputValue(all, key, dir)
	if err != nil || v == nil {
		return "", false, err
	}
	s, ok := v.(string)
	if !ok || s == "" {
		return "", false, fmt.Errorf("salida %s: se esperaba texto y llegó %v", key, v)
	}
	return s, true, nil
}

// outputValue devuelve el valor de la salida key de las salidas ya leídas de dir, o nil si es
// null: presente con null, o ausente del estado y declarada por la raíz (Terraform no guarda las
// salidas null). Un estado sin salidas o una salida que la raíz no declara son un error.
func outputValue(all map[string]any, key, dir string) (any, error) {
	v, present := all[key]
	if present {
		return v, nil
	}
	if len(all) == 0 {
		return nil, fmt.Errorf("salida %s: %s no tiene ninguna salida (¿estado vacío?)", key, dir)
	}
	declared, err := declaresOutput(dir, key)
	switch {
	case err != nil:
		return nil, fmt.Errorf("salida %s: %w", key, err)
	case !declared:
		return nil, fmt.Errorf("salida %s: %s no la declara", key, dir)
	}
	return nil, nil
}

// declaresOutput dice si algún .tf de dir declara `output "<key>"`.
func declaresOutput(dir, key string) (bool, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.tf"))
	if err != nil {
		return false, err
	}
	if len(files) == 0 {
		return false, fmt.Errorf("sin archivos .tf en %s", dir)
	}
	re := regexp.MustCompile(`(?m)^\s*output\s+"` + regexp.QuoteMeta(key) + `"\s*\{`)
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			return false, err
		}
		if re.Match(raw) {
			return true, nil
		}
	}
	return false, nil
}

// sqlStoppedError devuelve un error si la instancia (respuesta de `gcloud sql instances
// describe --format=json`) está detenida y nil si no. Una instancia detenida conserva state
// RUNNABLE ("running, or has been stopped by owner" en la referencia v1 de DatabaseInstance);
// lo que la distingue es settings.activationPolicy NEVER. En dev y qa la detiene el apagado
// fuera de horario (ADR 0028) y la prueba de humo no la enciende: la cuenta de lectura
// (read_service_account de 0-bootstrap) no puede y encenderla fuera de horario la dejaría prendida hasta el siguiente apagado.
func sqlStoppedError(inst map[string]any) error {
	if helpers.PathString(inst, "settings.activationPolicy") != "NEVER" {
		return nil
	}
	return fmt.Errorf("la instancia %s está detenida (settings.activationPolicy NEVER), "+
		"normalmente por el apagado fuera de horario (ADR 0028), y no se puede probar la conexión; "+
		"la prueba de humo no la enciende. Vuelve a correr el trabajo (Re-run failed jobs) "+
		"después de la hora de encendido, o enciéndela antes con el trabajo de Cloud Scheduler "+
		"sql-primary-start (salida off_hours_shutdown.job_ids de 3-workloads/envs/dev: "+
		"gcloud scheduler jobs run <id>) y vuelve a correrlo; ver docs/pipeline.md §1.2",
		helpers.PathString(inst, "name"))
}

// sqlPrivateIP devuelve la IP privada (PSA) de la instancia de un nombre de conexión
// <proyecto>:<región>:<instancia>. Falla con un mensaje claro si la instancia está detenida.
func sqlPrivateIP(t *testing.T, ctx context.Context, conn string) (string, error) {
	parts := strings.Split(conn, ":")
	if len(parts) != 3 {
		return "", fmt.Errorf("nombre de conexión de Cloud SQL inesperado: %q", conn)
	}
	inst, err := helpers.GcloudObjectE(t, ctx, "sql", "instances", "describe", parts[2], "--project="+parts[0])
	if err != nil {
		return "", fmt.Errorf("gcloud sql instances describe %s: %w", parts[2], err)
	}
	if err := sqlStoppedError(inst); err != nil {
		return "", err
	}
	for _, a := range helpers.PathList(inst, "ipAddresses") {
		if helpers.PathString(a, "type") == "PRIVATE" {
			if ip := helpers.PathString(a, "ipAddress"); ip != "" {
				return ip, nil
			}
		}
	}
	return "", fmt.Errorf("la instancia %s no tiene IP privada", parts[2])
}

// buildConnectivityChecks arma las pruebas que la configuración desplegada permite expresar.
// Lo que exige una VM, DNS público o tráfico real queda como paso manual (tests/README.md).
// Una salida en null por un recurso deshabilitado omite su prueba (queda en el registro); un
// error al leer una salida o al describir un recurso habilitado falla la prueba. Todas las
// pruebas se crean en el proyecto único (ADR 0029), el de la red de dev.
//
// Salidas que lee: del hub (2-networks) onprem_sim_network_name y onprem_dns_vm; del spoke de dev
// (2-networks/envs/dev) network_self_link y subnets; de las cargas de dev
// (3-workloads/envs/dev) sql_instance_connection_name y lb_ip_address; del spoke de prod, si se
// aplicó, network_self_link y subnets.
func buildConnectivityChecks(t *testing.T, ctx context.Context, runs map[string]*stageRun, runID string) []connectivityCheck {
	t.Helper()
	var checks []connectivityCheck

	hub := runs[keyHub]
	devNet := runs[spokeKey("dev")]
	devWork := runs[workloadsKey("dev")]
	if hub == nil || devNet == nil {
		t.Errorf("faltan las raíces %s o %s: no hay pruebas de conectividad", keyHub, spokeKey("dev"))
		return nil
	}
	devSelfLink := terraform.OutputContext(t, ctx, devNet.opts, "network_self_link")
	project, err := projectFromSelfLink(devSelfLink)
	if err != nil {
		t.Errorf("network_self_link de %s: %v", spokeKey("dev"), err)
		return nil
	}
	devNetwork, err := networkURI(devSelfLink)
	if err != nil {
		t.Errorf("network_self_link de %s: %v", spokeKey("dev"), err)
		return nil
	}
	src, err := appSourceIP(t, ctx, devNet)
	if err != nil {
		t.Errorf("no se pudo elegir IP de origen en dev: %v", err)
		return nil
	}
	srcArgs := []string{"--source-ip-address=" + src, "--source-network=" + devNetwork, "--source-project=" + project}

	if devWork != nil {
		// 1) dev → Cloud SQL por IP privada (PSA). 3-workloads siempre crea la instancia.
		conn, ok, err := optionalOutput(t, ctx, devWork.opts, "sql_instance_connection_name")
		switch {
		case err != nil:
			t.Errorf("dev → Cloud SQL: %v", err)
		case !ok:
			t.Errorf("dev → Cloud SQL: sql_instance_connection_name es null y 3-workloads siempre crea la instancia")
		default:
			if ip, err := sqlPrivateIP(t, ctx, conn); err != nil {
				t.Errorf("dev → Cloud SQL: %v", err)
			} else {
				checks = append(checks, connectivityCheck{
					name:    "e2e-" + runID + "-dev-sql",
					project: project,
					args: append(append([]string{}, srcArgs...),
						"--destination-ip-address="+ip, "--destination-port=5432", "--protocol=TCP"),
					expect:    expectReachable,
					rationale: "las cargas de dev alcanzan Cloud SQL por su IP privada (PSA)",
				})
			}
		}

		// 2) Internet → balanceador externo de dev en 443 (null si no hay backend habilitado).
		ip, ok, err := optionalOutput(t, ctx, devWork.opts, "lb_ip_address")
		switch {
		case err != nil:
			t.Errorf("Internet → balanceador: %v", err)
		case !ok:
			t.Logf("Internet → balanceador: omitida, lb_ip_address es null (ningún backend habilitado)")
		default:
			checks = append(checks, connectivityCheck{
				name:    "e2e-" + runID + "-internet-lb",
				project: project,
				// Origen público de documentación (RFC 5737): el análisis no envía tráfico.
				args:      []string{"--source-ip-address=203.0.113.10", "--destination-ip-address=" + ip, "--destination-port=443", "--protocol=TCP"},
				expect:    expectReachable,
				rationale: "el balanceador HTTPS global de dev es alcanzable desde Internet en 443",
			})
		}
	}

	// 3) dev → on-premises (VPC onprem-sim por la HA VPN del hub; vive en el mismo proyecto que
	// todo lo demás, ADR 0029). El destino lo decide la salida onprem_dns_vm del hub
	// (onpremChecks): con la VM DNS de prueba, su IP en TCP y UDP 53 con REACHABLE; sin ella,
	// TEST_E2E_ONPREM_IP en TCP 22, donde solo se exige la ruta (pendiente 6 de §12).
	if hubOut, err := terraform.OutputAllContextE(t, ctx, hub.opts); err != nil {
		t.Errorf("dev → on-premises: salidas de %s: %v", hub.opts.TerraformDir, err)
	} else {
		sim, ok, err := optionalFromOutputs(hubOut, "onprem_sim_network_name", hub.opts.TerraformDir)
		vm, vmErr := onpremDNSVMFromOutputs(hubOut, hub.opts.TerraformDir)
		switch {
		case err != nil:
			t.Errorf("dev → on-premises: %v", err)
		case !ok:
			t.Logf("dev → on-premises: omitida, onprem_sim_network_name es null (simulate_onprem = false)")
		case vmErr != nil:
			t.Errorf("dev → on-premises: %v", vmErr)
		default:
			if vm == nil {
				t.Logf("dev → on-premises: sin VM DNS (onprem_dns_vm es null): ruta a TEST_E2E_ONPREM_IP en TCP 22")
			} else {
				t.Logf("dev → on-premises: VM DNS %s en %s: TCP y UDP 53, se exige REACHABLE", vm.name, vm.ip)
			}
			checks = append(checks, onpremChecks(runID, project, srcArgs, sim, vm,
				helpers.Getenv("TEST_E2E_ONPREM_IP", "192.168.0.10"))...)
		}
	}

	// 4) dev → prod: sin peering entre spokes (ADR 0003), no debe ser alcanzable.
	if prodNet := runs[spokeKey("prod")]; prodNet != nil {
		dst, err := appSourceIP(t, ctx, prodNet)
		if err != nil {
			t.Errorf("dev → prod: no se pudo elegir IP de destino en prod: %v", err)
		}
		prodNetwork, netErr := networkURI(terraform.OutputContext(t, ctx, prodNet.opts, "network_self_link"))
		if netErr != nil {
			t.Errorf("dev → prod: %v", netErr)
		}
		if err == nil && netErr == nil {
			checks = append(checks, connectivityCheck{
				name:    "e2e-" + runID + "-dev-prod",
				project: project,
				args: append(append([]string{}, srcArgs...),
					"--destination-ip-address="+dst, "--destination-port=22", "--protocol=TCP",
					"--destination-network="+prodNetwork,
					"--destination-project="+project),
				expect:    expectNotReachable,
				rationale: "los entornos están aislados por la red: no hay peering entre spokes (ADR 0003)",
			})
		}
	}
	return checks
}

// connectivitySummary es lo que evaluateConnectivity extrae del resultado de la API.
type connectivitySummary struct {
	result        string
	traces        int
	drops         []string // causas de los pasos drop
	aborts        []string // causas de los pasos abort (análisis incompleto)
	firewallDrops []string // regla que causó cada descarte FIREWALL_RULE, sin repetir
}

func summarizeConnectivity(result map[string]any) connectivitySummary {
	s := connectivitySummary{result: helpers.PathString(result, "reachabilityDetails.result")}
	for _, trace := range helpers.PathList(result, "reachabilityDetails.traces") {
		s.traces++
		var lastFirewall any // último paso APPLY_*_FIREWALL_RULE de la traza
		for _, step := range helpers.PathList(trace, "steps") {
			if st := helpers.PathString(step, "state"); st == "APPLY_INGRESS_FIREWALL_RULE" || st == "APPLY_EGRESS_FIREWALL_RULE" {
				lastFirewall = step
			}
			if cause := helpers.PathString(step, "drop.cause"); cause != "" {
				s.drops = append(s.drops, cause)
				if cause == "FIREWALL_RULE" {
					if d := firewallRuleDetail(lastFirewall); !contains(s.firewallDrops, d) {
						s.firewallDrops = append(s.firewallDrops, d)
					}
				}
			}
			state := helpers.PathString(step, "state")
			if _, isAbort := helpers.Path(step, "abort"); isAbort || state == "ABORT" {
				cause := helpers.PathString(step, "abort.cause")
				if cause == "" {
					cause = "ABORT"
				}
				s.aborts = append(s.aborts, cause)
			}
			// Sin permiso de lectura sobre un proyecto del camino: el análisis es parcial.
			if state == "VIEWER_PERMISSION_MISSING" {
				s.aborts = append(s.aborts, state)
			}
		}
	}
	return s
}

// firewallRuleDetail describe la regla del paso APPLY_*_FIREWALL_RULE que precede a un descarte
// FIREWALL_RULE (FirewallInfo de la referencia v1: displayName, priority, policy, direction), para
// que el error diga qué regla descartó el paquete. Sin ese paso: "regla sin identificar".
func firewallRuleDetail(step any) string {
	name := helpers.PathString(step, "firewall.displayName")
	if name == "" {
		return "regla sin identificar"
	}
	d := "regla " + name
	if p := helpers.PathString(step, "firewall.priority"); p != "" {
		d += " (prioridad " + p + ")"
	}
	if pol := helpers.PathString(step, "firewall.policy"); pol != "" {
		d += " de la política " + pol
	}
	if dir := helpers.PathString(step, "firewall.direction"); dir != "" {
		d += ", " + dir
	}
	return d
}

// evaluateConnectivity compara el resultado de `connectivity-tests describe` con lo esperado.
// Exige un resultado definido: UNDETERMINED, AMBIGUOUS o vacío fallan siempre, igual que
// cualquier paso abort en una traza (el análisis no terminó y no prueba nada). Única excepción,
// solo con expectRouted y resultado UNDETERMINED: el análisis que se detiene con UNKNOWN_IP de la
// IP de destino después del túnel VPN (unknownIPAfterVPN).
func evaluateConnectivity(expect string, result map[string]any) error {
	s := summarizeConnectivity(result)
	routedToUnknownIP := expect == expectRouted && s.result == "UNDETERMINED" && unknownIPAfterVPN(result)
	if len(s.aborts) > 0 && !routedToUnknownIP {
		return fmt.Errorf("análisis abortado (%s): el resultado %q no prueba nada", strings.Join(s.aborts, ", "), s.result)
	}
	if s.result != "REACHABLE" && s.result != "UNREACHABLE" && !routedToUnknownIP {
		return fmt.Errorf("resultado no definido %q: se exige REACHABLE o UNREACHABLE", s.result)
	}
	switch expect {
	case expectReachable:
		if s.result != "REACHABLE" && len(s.firewallDrops) > 0 {
			return fmt.Errorf("se esperaba REACHABLE y dio %s: el firewall descartó el paquete (DROP por FIREWALL_RULE: %s); "+
				"falta una regla allow para este tráfico o no se aplicó", s.result, strings.Join(s.firewallDrops, "; "))
		}
		if s.result != "REACHABLE" {
			return fmt.Errorf("se esperaba REACHABLE y dio %s (descartes: %v)", s.result, s.drops)
		}
	case expectNotReachable:
		if s.result != "UNREACHABLE" {
			return fmt.Errorf("se esperaba UNREACHABLE y dio %s", s.result)
		}
	case expectRouted:
		if s.traces == 0 {
			return fmt.Errorf("resultado %s sin trazas: no se puede comprobar la ruta", s.result)
		}
		for i, trace := range helpers.PathList(result, "reachabilityDetails.traces") {
			if err := routedThroughVPN(helpers.PathList(trace, "steps")); err != nil {
				return fmt.Errorf("traza %d: %w", i, err)
			}
		}
	default:
		return fmt.Errorf("expectativa desconocida %q", expect)
	}
	return nil
}

// unknownIPAfterVPN dice si todos los pasos abort del resultado son UNKNOWN_IP de la IP de
// destino de la prueba (destination.ipAddress) y vienen después de que su traza llegó a un túnel
// VPN (hay al menos uno). Es lo que da dev → on-premises sin ningún equipo en esa IP de
// onprem-sim (sin la VM DNS opcional): la ruta por la HA VPN quedó probada y el análisis solo no
// encuentra el destino. Visto el 2026-12-02 en la ejecución 46933340320 de apply.yml
// (pendientes-apply.md, punto 50). Un abort de otra causa o de otra IP, uno antes del túnel o un
// paso VIEWER_PERMISSION_MISSING dan false.
func unknownIPAfterVPN(result map[string]any) bool {
	dst := helpers.PathString(result, "destination.ipAddress")
	if dst == "" {
		return false
	}
	found := false
	for _, trace := range helpers.PathList(result, "reachabilityDetails.traces") {
		viaVPN := false
		for _, step := range helpers.PathList(trace, "steps") {
			state := helpers.PathString(step, "state")
			if state == "ARRIVE_AT_VPN_TUNNEL" ||
				(state == "APPLY_ROUTE" && helpers.PathString(step, "route.nextHopType") == "NEXT_HOP_VPN_TUNNEL") {
				viaVPN = true
			}
			if state == "VIEWER_PERMISSION_MISSING" {
				return false
			}
			if _, isAbort := helpers.Path(step, "abort"); isAbort || state == "ABORT" {
				if !viaVPN || helpers.PathString(step, "abort.cause") != "UNKNOWN_IP" ||
					helpers.PathString(step, "abort.ipAddress") != dst {
					return false
				}
				found = true
			}
		}
	}
	return found
}

// routedThroughVPN exige evidencia positiva de que la traza sale hacia on-premises por la HA
// VPN: un paso ARRIVE_AT_VPN_TUNNEL o un APPLY_ROUTE con route.nextHopType NEXT_HOP_VPN_TUNNEL
// (Step.State y RouteInfo.NextHopType de la referencia v1 de la API de Network Management).
// Antes de ese paso no se admite ningún descarte; después, solo FIREWALL_RULE (el firewall de
// onprem-sim puede descartar; lo que se prueba es la ruta). Sin esa evidencia la ruta no existe
// aunque ningún descarte diga "ROUTE": por ejemplo, la ruta por defecto a Internet del spoke
// termina en PRIVATE_TRAFFIC_TO_INTERNET.
func routedThroughVPN(steps []any) error {
	viaVPN := false
	for _, step := range steps {
		state := helpers.PathString(step, "state")
		if state == "ARRIVE_AT_VPN_TUNNEL" ||
			(state == "APPLY_ROUTE" && helpers.PathString(step, "route.nextHopType") == "NEXT_HOP_VPN_TUNNEL") {
			viaVPN = true
		}
		cause := helpers.PathString(step, "drop.cause")
		if state != "DROP" && cause == "" {
			continue
		}
		if !viaVPN {
			return fmt.Errorf("descarte %s antes de llegar a un túnel VPN: no hay ruta a on-premises", cause)
		}
		if cause != "FIREWALL_RULE" {
			return fmt.Errorf("descarte %s después del túnel VPN: solo se admite FIREWALL_RULE", cause)
		}
	}
	if !viaVPN {
		return fmt.Errorf("la traza no pasa por un túnel VPN (ni ARRIVE_AT_VPN_TUNNEL ni ruta NEXT_HOP_VPN_TUNNEL)")
	}
	return nil
}

// runConnectivityCheck crea la prueba, espera el resultado, lo compara con lo esperado y la
// borra.
func runConnectivityCheck(t *testing.T, ctx context.Context, c connectivityCheck) {
	t.Helper()
	project := "--project=" + c.project
	create := append([]string{"network-management", "connectivity-tests", "create", c.name, project, "--async"}, c.args...)
	if _, err := helpers.GcloudE(t, ctx, create...); err != nil {
		t.Errorf("%s: no se pudo crear la prueba de conectividad: %v", c.name, err)
		return
	}
	defer func() {
		if _, err := helpers.GcloudE(t, context.Background(), "network-management", "connectivity-tests", "delete", c.name, project); err != nil {
			t.Logf("%s: no se pudo borrar la prueba de conectividad: %v", c.name, err)
		}
	}()

	var result map[string]any
	helpers.WaitFor(t, ctx, "resultado de "+c.name, 5*time.Minute, 15*time.Second, func() error {
		r, err := helpers.GcloudObjectE(t, ctx, "network-management", "connectivity-tests", "describe", c.name, project)
		if err != nil {
			return err
		}
		if helpers.PathString(r, "reachabilityDetails.result") == "" {
			return fmt.Errorf("%s todavía sin resultado", c.name)
		}
		result = r
		return nil
	})

	s := summarizeConnectivity(result)
	t.Logf("%s: %s (trazas: %d, descartes: %v, abortos: %v) — %s", c.name, s.result, s.traces, s.drops, s.aborts, c.rationale)
	if err := evaluateConnectivity(c.expect, result); err != nil {
		t.Errorf("%s: %v: %s", c.name, err, c.rationale)
	}
}

// onpremDNSVM es la VM DNS de prueba de onprem-sim (stages/2-networks/onprem_dns.tf), leída de
// la salida onprem_dns_vm del hub.
type onpremDNSVM struct {
	name, zone, ip string
}

// onpremDNSVMFromOutputs lee la salida onprem_dns_vm del hub (objeto { name, zone, ip, record },
// o null con onprem_dns_vm = false) de las salidas ya leídas de dir. Devuelve nil sin VM DNS y un
// error si la salida no se puede leer o no trae una IPv4 en ip: un error nunca debe confundirse
// con "no hay VM DNS".
func onpremDNSVMFromOutputs(all map[string]any, dir string) (*onpremDNSVM, error) {
	const key = "onprem_dns_vm"
	v, err := outputValue(all, key, dir)
	if err != nil || v == nil {
		return nil, err
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("salida %s: se esperaba un objeto y llegó %v", key, v)
	}
	vm := &onpremDNSVM{
		name: helpers.PathString(m, "name"),
		zone: helpers.PathString(m, "zone"),
		ip:   helpers.PathString(m, "ip"),
	}
	if a, err := netip.ParseAddr(vm.ip); err != nil || !a.Is4() {
		return nil, fmt.Errorf("salida %s: ip %q no es una dirección IPv4", key, vm.ip)
	}
	return vm, nil
}

// onpremChecks arma las pruebas dev → on-premises: de la subred app de dev (srcArgs) a la VPC
// onprem-sim (sim) por la HA VPN del hub, en el proyecto único (ADR 0029).
//   - Con la VM DNS de prueba (vm distinto de nil): dos pruebas a su IP en el puerto 53, TCP y
//     UDP (el servidor files/onprem-dns.py escucha en los dos), que exigen REACHABLE. Un descarte
//     después del túnel ya no se acepta: la VM existe y el DNS de on-premises debe ser alcanzable.
//   - Sin ella: la prueba de siempre a fallbackIP (TEST_E2E_ONPREM_IP) en TCP 22, que exige solo
//     la ruta (expectRouted): ahí no hay ningún equipo y el análisis termina en UNKNOWN_IP después
//     del túnel (pendientes-apply.md, punto 50).
func onpremChecks(runID, project string, srcArgs []string, sim string, vm *onpremDNSVM, fallbackIP string) []connectivityCheck {
	dstNet := []string{
		"--destination-network=projects/" + project + "/global/networks/" + sim,
		"--destination-project=" + project,
	}
	if vm == nil {
		return []connectivityCheck{{
			name:    "e2e-" + runID + "-dev-onprem",
			project: project,
			args: append(append(append([]string{}, srcArgs...),
				"--destination-ip-address="+fallbackIP, "--destination-port=22", "--protocol=TCP"), dstNet...),
			expect:    expectRouted,
			rationale: "las rutas BGP del hub llegan al spoke por el peering (sin descarte por ruta)",
		}}
	}
	var checks []connectivityCheck
	for _, proto := range []string{"TCP", "UDP"} {
		checks = append(checks, connectivityCheck{
			// testId admite de 1 a 40 caracteres (referencia v1, connectivityTests.create): con
			// TEST_E2E_RUN_ID = smoke-<run_id de 11 dígitos>, "-dev-onprem-dns-tcp" llegaba a 40.
			name:    "e2e-" + runID + "-dev-dns-" + strings.ToLower(proto),
			project: project,
			args: append(append(append([]string{}, srcArgs...),
				"--destination-ip-address="+vm.ip, "--destination-port=53", "--protocol="+proto), dstNet...),
			expect: expectReachable,
			rationale: fmt.Sprintf("dev alcanza la VM DNS %s de onprem-sim (%s, %s:53/%s) por la HA VPN; "+
				"si la descarta default-deny-ingress de onprem-sim, falta o no se aplicó la regla allow "+
				"de TCP/UDP 53 desde los spokes en module.firewall_onprem_sim (stages/2-networks/firewall.tf)",
				vm.name, vm.zone, vm.ip, proto),
		})
	}
	return checks
}
