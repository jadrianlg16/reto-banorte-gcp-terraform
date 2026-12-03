package e2e

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gcp-datacenter/tests/helpers"
)

// Valores de la referencia v1 de la API de Network Management (projects.locations.global.
// connectivityTests, consultada el 23 nov 2026): Step.State, campos de Step y
// RouteInfo.NextHopType. Los fixtures solo pueden usar estos.
var (
	apiStepStates = strings.Fields(`STATE_UNSPECIFIED START_FROM_INSTANCE START_FROM_INTERNET
		START_FROM_GOOGLE_SERVICE START_FROM_PRIVATE_NETWORK START_FROM_GKE_MASTER
		START_FROM_CLOUD_SQL_INSTANCE START_FROM_GKE_POD START_FROM_REDIS_INSTANCE
		START_FROM_REDIS_CLUSTER START_FROM_CLOUD_FUNCTION START_FROM_APP_ENGINE_VERSION
		START_FROM_CLOUD_RUN_REVISION START_FROM_CLOUD_RUN_JOB START_FROM_STORAGE_BUCKET
		START_FROM_PSC_PUBLISHED_SERVICE START_FROM_SERVERLESS_NEG START_FROM_DMS_PRIVATE_CONNECTION
		START_FROM_DATASTREAM_PRIVATE_CONNECTION APPLY_INGRESS_FIREWALL_RULE APPLY_EGRESS_FIREWALL_RULE
		APPLY_ROUTE APPLY_FORWARDING_RULE ANALYZE_LOAD_BALANCER_BACKEND SPOOFING_APPROVED
		ARRIVE_AT_INSTANCE ARRIVE_AT_INTERNAL_LOAD_BALANCER ARRIVE_AT_EXTERNAL_LOAD_BALANCER
		ARRIVE_AT_HYBRID_SUBNET ARRIVE_AT_VPN_GATEWAY ARRIVE_AT_VPN_TUNNEL
		ARRIVE_AT_INTERCONNECT_ATTACHMENT ARRIVE_AT_VPC_CONNECTOR ARRIVE_AT_GKE_POD
		DIRECT_VPC_EGRESS_CONNECTION SERVERLESS_EXTERNAL_CONNECTION NGFW_PACKET_INSPECTION NAT
		SKIP_GKE_POD_IP_MASQUERADING SKIP_GKE_INGRESS_NETWORK_POLICY SKIP_GKE_EGRESS_NETWORK_POLICY
		APPLY_INGRESS_GKE_NETWORK_POLICY APPLY_EGRESS_GKE_NETWORK_POLICY PROXY_CONNECTION DELIVER DROP
		FORWARD ABORT VIEWER_PERMISSION_MISSING`)
	apiStepFields = strings.Fields(`description state causesDrop projectId instance firewall route
		endpoint googleService forwardingRule hybridSubnet vpnGateway vpnTunnel interconnectAttachment
		vpcConnector directVpcEgressConnection serverlessExternalConnection deliver forward abort drop
		loadBalancer network gkeMaster gkePod ipMasqueradingSkipped gkeNetworkPolicy
		gkeNetworkPolicySkipped cloudSqlInstance redisInstance redisCluster cloudFunction
		appEngineVersion cloudRunRevision cloudRunJob nat proxyConnection loadBalancerBackendInfo
		storageBucket serverlessNeg ngfwPacketInspection dmsPrivateConnection datastreamPrivateConnection`)
	apiNextHopTypes = strings.Fields(`NEXT_HOP_TYPE_UNSPECIFIED NEXT_HOP_IP NEXT_HOP_INSTANCE
		NEXT_HOP_NETWORK NEXT_HOP_PEERING NEXT_HOP_INTERCONNECT NEXT_HOP_VPN_TUNNEL NEXT_HOP_VPN_GATEWAY
		NEXT_HOP_INTERNET_GATEWAY NEXT_HOP_BLACKHOLE NEXT_HOP_ILB NEXT_HOP_ROUTER_APPLIANCE
		NEXT_HOP_NCC_HUB SECURE_WEB_PROXY_GATEWAY`)
)

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// checkFixtureShapes falla si un fixture usa un estado, un campo de Step o un tipo de siguiente
// salto que no existen en la API (revisión h7: ARRIVE_AT_CLOUD_SQL_INSTANCE no existe).
func checkFixtureShapes(t *testing.T) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("testdata", "connectivity", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("sin fixtures de conectividad: %v", err)
	}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var result map[string]any
		if err := json.Unmarshal(raw, &result); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, trace := range helpers.PathList(result, "reachabilityDetails.traces") {
			for _, step := range helpers.PathList(trace, "steps") {
				m, _ := step.(map[string]any)
				for k := range m {
					if !contains(apiStepFields, k) {
						t.Errorf("%s: campo de Step que no existe en la API: %s", f, k)
					}
				}
				if s := helpers.PathString(step, "state"); !contains(apiStepStates, s) {
					t.Errorf("%s: Step.State que no existe en la API: %q", f, s)
				}
				if n := helpers.PathString(step, "route.nextHopType"); n != "" && !contains(apiNextHopTypes, n) {
					t.Errorf("%s: RouteInfo.NextHopType que no existe en la API: %q", f, n)
				}
			}
		}
	}
}

// TestEvaluateConnectivity prueba sin GCP la evaluación de resultados de Connectivity Tests
// con respuestas de `gcloud network-management connectivity-tests describe --format=json`
// escritas a mano en testdata/connectivity, solo con campos y valores de la referencia v1 de
// la API de Network Management (ConnectivityTest.reachabilityDetails, Trace.steps, Step.state,
// causesDrop, route/vpnTunnel/firewall/deliver/drop/abort). No tiene compuerta: corre en
// `go test -run TestEvaluateConnectivity ./e2e/`.
func TestEvaluateConnectivity(t *testing.T) {
	cases := []struct {
		fixture string
		expect  string
		ok      bool
	}{
		{"reachable", expectReachable, true},
		{"reachable", expectNotReachable, false},
		{"reachable", expectRouted, false}, // entrega por peering, sin túnel VPN
		{"unreachable_no_route", expectNotReachable, true},
		{"unreachable_no_route", expectReachable, false},
		{"unreachable_no_route", expectRouted, false},
		{"unreachable_firewall", expectRouted, true}, // túnel VPN y después descarte del firewall
		{"unreachable_firewall", expectNotReachable, true},
		{"reachable_via_vpn", expectRouted, true},
		{"reachable_via_vpn", expectReachable, true},
		// Sin ruta a on-premises aunque ninguna causa diga "ROUTE" (revisión h1).
		{"unreachable_internet_gateway", expectRouted, false},
		{"unreachable_internet_gateway", expectNotReachable, true},
		{"unreachable_vpn_routing_loop", expectRouted, false}, // después del túnel solo FIREWALL_RULE
		{"unreachable_firewall_before_vpn", expectRouted, false},
		// Resultados no definidos: nunca pasan, se espere lo que se espere.
		{"undetermined_abort", expectNotReachable, false},
		{"undetermined_abort", expectRouted, false},
		{"undetermined_abort", expectReachable, false},
		{"ambiguous", expectNotReachable, false},
		{"ambiguous", expectRouted, false},
		{"ambiguous", expectReachable, false},
		// Un paso abort invalida el análisis aunque el resultado diga UNREACHABLE.
		{"unreachable_with_abort", expectNotReachable, false},
		{"unreachable_with_abort", expectRouted, false},
		// ROUTED necesita trazas para comprobar la ruta.
		{"unreachable_no_traces", expectRouted, false},
		{"unreachable_no_traces", expectNotReachable, true},
		// Sin equipo en la IP de onprem-sim: UNKNOWN_IP después del túnel prueba la ruta y nada
		// más (2026-12-02, ejecución 46933340320).
		{"routed_unknown_ip", expectRouted, true},
		{"routed_unknown_ip", expectReachable, false},
		{"routed_unknown_ip", expectNotReachable, false},
		{"unknown_ip_before_vpn", expectRouted, false},
		{"unknown_ip_before_vpn", expectNotReachable, false},
		// Casos límite de la revisión de seguridad del PR #11: la excepción no se extiende.
		{"routed_unknown_ip_other_ip", expectRouted, false},       // UNKNOWN_IP de otra IP
		{"routed_unknown_ip_no_result", expectRouted, false},      // resultado sin definir
		{"routed_unknown_ip_internal_error", expectRouted, false}, // otra causa de abort
		{"routed_unknown_ip_viewer_missing", expectRouted, false}, // análisis parcial
		{"routed_unknown_ip_mixed", expectRouted, false},          // una traza no pasa por la VPN
		// Con la VM DNS de onprem-sim en el destino (puerto 53): se exige REACHABLE, así que el
		// descarte de la política de onprem-sim falla aunque la ruta por la VPN exista.
		{"onprem_dns_reachable", expectReachable, true},
		{"onprem_dns_reachable", expectRouted, true},
		{"onprem_dns_dropped", expectReachable, false},
		{"onprem_dns_dropped", expectRouted, true}, // lo que la expectativa vieja dejaba pasar
	}
	for _, c := range cases {
		t.Run(c.fixture+"/"+c.expect, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join("testdata", "connectivity", c.fixture+".json"))
			if err != nil {
				t.Fatal(err)
			}
			var result map[string]any
			if err := json.Unmarshal(raw, &result); err != nil {
				t.Fatal(err)
			}
			err = evaluateConnectivity(c.expect, result)
			if c.ok && err != nil {
				t.Errorf("debía pasar y falló: %v", err)
			}
			if !c.ok && err == nil {
				t.Errorf("debía fallar y pasó")
			}
		})
	}

	checkFixtureShapes(t)

	if err := evaluateConnectivity(expectReachable, map[string]any{}); err == nil {
		t.Error("un resultado vacío debía fallar")
	}
	if err := evaluateConnectivity("OTRO", map[string]any{"reachabilityDetails": map[string]any{"result": "REACHABLE"}}); err == nil {
		t.Error("una expectativa desconocida debía fallar")
	}
}

// TestNetworkURI prueba sin GCP el paso de network_self_link al formato de gcloud
// network-management, que rechaza la URL completa (2026-12-02).
func TestNetworkURI(t *testing.T) {
	cases := []struct {
		link, want string
		ok         bool
	}{
		{"https://www.googleapis.com/compute/v1/projects/example-project/global/networks/bnt-dev-net-spoke", "projects/example-project/global/networks/bnt-dev-net-spoke", true},
		{"projects/example-project/global/networks/bnt-dev-net-spoke", "projects/example-project/global/networks/bnt-dev-net-spoke", true},
		{"//compute.googleapis.com/projects/p-1/global/networks/n", "projects/p-1/global/networks/n", true},
		{"https://www.googleapis.com/compute/v1/projects/p/regions/us-central1/subnetworks/s", "", false},
		{"projects/p/global/networks/", "", false},
		{"", "", false},
	}
	for _, c := range cases {
		got, err := networkURI(c.link)
		if (err == nil) != c.ok || got != c.want {
			t.Errorf("networkURI(%q) = %q, %v; se esperaba %q (ok %v)", c.link, got, err, c.want, c.ok)
		}
	}
}

// TestDeclaresOutput prueba sin GCP cómo optionalOutput distingue una salida null (Terraform no
// la guarda en el estado) de una que la raíz no declara.
func TestDeclaresOutput(t *testing.T) {
	dir := t.TempDir()
	tf := "output \"lb_ip_address\" {\n  value = null\n}\n\n  output \"otra\"{\n  value = 1\n}\n# output \"comentada\" {\n"
	if err := os.WriteFile(filepath.Join(dir, "outputs.tf"), []byte(tf), 0o600); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]bool{"lb_ip_address": true, "otra": true, "lb_ip": false, "comentada": false, "lb_ip_address_x": false} {
		got, err := declaresOutput(dir, key)
		if err != nil || got != want {
			t.Errorf("declaresOutput(%q) = %v, %v; se esperaba %v", key, got, err, want)
		}
	}
	if _, err := declaresOutput(t.TempDir(), "lb_ip_address"); err == nil {
		t.Error("un directorio sin .tf debía fallar")
	}

	// optionalFromOutputs: ausente es null solo si la raíz la declara y el estado no está vacío.
	cases := []struct {
		name    string
		all     map[string]any
		key     string
		want    string
		present bool
		ok      bool
	}{
		{"con valor", map[string]any{"lb_ip_address": "203.0.113.5", "otra": 1}, "lb_ip_address", "203.0.113.5", true, true},
		{"null explícito", map[string]any{"lb_ip_address": nil, "otra": 1}, "lb_ip_address", "", false, true},
		{"ausente y declarada", map[string]any{"otra": 1}, "lb_ip_address", "", false, true},
		{"ausente y sin declarar", map[string]any{"otra": 1}, "lb_ip", "", false, false},
		{"estado vacío", map[string]any{}, "lb_ip_address", "", false, false},
		{"no es texto", map[string]any{"lb_ip_address": 5.0}, "lb_ip_address", "", false, false},
	}
	for _, c := range cases {
		got, present, err := optionalFromOutputs(c.all, c.key, dir)
		if got != c.want || present != c.present || (err == nil) != c.ok {
			t.Errorf("%s: optionalFromOutputs = %q, %v, %v; se esperaba %q, %v (ok %v)", c.name, got, present, err, c.want, c.present, c.ok)
		}
	}
	// Las raíces reales declaran las salidas opcionales que lee la prueba de humo.
	root := helpers.RepoRoot(t)
	for _, o := range []struct{ dir, key string }{
		{"stages/3-workloads/envs/dev", "lb_ip_address"},
		{"stages/2-networks", "onprem_sim_network_name"},
		{"stages/2-networks", "onprem_dns_vm"},
	} {
		if ok, err := declaresOutput(filepath.Join(root, o.dir), o.key); err != nil || !ok {
			t.Errorf("%s debía declarar %s: %v, %v", o.dir, o.key, ok, err)
		}
	}
}

// TestEvaluateOnpremTarget prueba sin GCP cómo la prueba dev → on-premises elige su destino con
// la salida onprem_dns_vm del hub (onpremDNSVMFromOutputs y onpremChecks) y cómo se evalúa el
// resultado en los tres casos de la VM DNS de onprem-sim:
//   - con VM DNS y REACHABLE: pasa;
//   - con VM DNS y descarte del firewall de onprem-sim (UNREACHABLE, FIREWALL_RULE): falla;
//   - sin VM DNS y UNKNOWN_IP después del túnel: pasa, como hoy (pendientes-apply.md, punto 50).
//
// Corre en `go test -run Eval ./e2e/`.
func TestEvaluateOnpremTarget(t *testing.T) {
	dir := t.TempDir()
	tf := "output \"onprem_dns_vm\" {\n  value = null\n}\n\noutput \"onprem_sim_network_name\" {\n  value = null\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "outputs.tf"), []byte(tf), 0o600); err != nil {
		t.Fatal(err)
	}
	vmOut := map[string]any{"name": "bnt-common-net-dns-usc1", "zone": "us-central1-b", "ip": "192.168.0.10", "record": "dns.corp.example.com"}
	const sim = "bnt-common-net-onprem-sim"

	// Lectura de la salida onprem_dns_vm: null o ausente (declarada) es "sin VM DNS"; lo demás
	// que no sea un objeto con una IPv4 es un error, nunca "sin VM DNS".
	parse := []struct {
		name   string
		all    map[string]any
		wantIP string
		ok     bool
	}{
		{"con VM DNS", map[string]any{"onprem_sim_network_name": sim, "onprem_dns_vm": vmOut}, "192.168.0.10", true},
		{"null explícito", map[string]any{"onprem_sim_network_name": sim, "onprem_dns_vm": nil}, "", true},
		{"ausente y declarada", map[string]any{"onprem_sim_network_name": sim}, "", true},
		{"estado vacío", map[string]any{}, "", false},
		{"no es objeto", map[string]any{"onprem_dns_vm": "192.168.0.10"}, "", false},
		{"sin ip", map[string]any{"onprem_dns_vm": map[string]any{"name": "x"}}, "", false},
		{"ip no IPv4", map[string]any{"onprem_dns_vm": map[string]any{"ip": "fd00::10"}}, "", false},
	}
	for _, c := range parse {
		vm, err := onpremDNSVMFromOutputs(c.all, dir)
		gotIP := ""
		if vm != nil {
			gotIP = vm.ip
		}
		if gotIP != c.wantIP || (err == nil) != c.ok {
			t.Errorf("%s: onpremDNSVMFromOutputs = %+v, %v; se esperaba ip %q (ok %v)", c.name, vm, err, c.wantIP, c.ok)
		}
	}

	src := []string{"--source-ip-address=10.10.0.10", "--source-network=projects/example-project/global/networks/bnt-dev-net-spoke", "--source-project=example-project"}
	vm, err := onpremDNSVMFromOutputs(map[string]any{"onprem_dns_vm": vmOut}, dir)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name      string
		vm        *onpremDNSVM
		fixture   string
		wantArgs  [][]string // argumentos de destino de cada prueba, en orden
		wantNames []string
		expect    string
		ok        bool
		// Textos que debe llevar el mensaje de error (error + rationale) cuando falla.
		wantInError []string
	}{
		{
			name: "VM DNS con REACHABLE", vm: vm, fixture: "onprem_dns_reachable",
			wantArgs: [][]string{
				{"--destination-ip-address=192.168.0.10", "--destination-port=53", "--protocol=TCP"},
				{"--destination-ip-address=192.168.0.10", "--destination-port=53", "--protocol=UDP"},
			},
			wantNames: []string{"e2e-x-dev-dns-tcp", "e2e-x-dev-dns-udp"},
			expect:    expectReachable, ok: true,
		},
		{
			name: "VM DNS con descarte del firewall", vm: vm, fixture: "onprem_dns_dropped",
			wantArgs: [][]string{
				{"--destination-ip-address=192.168.0.10", "--destination-port=53", "--protocol=TCP"},
				{"--destination-ip-address=192.168.0.10", "--destination-port=53", "--protocol=UDP"},
			},
			wantNames: []string{"e2e-x-dev-dns-tcp", "e2e-x-dev-dns-udp"},
			expect:    expectReachable, ok: false,
			wantInError: []string{
				"DROP por FIREWALL_RULE",
				"regla default-deny-ingress (prioridad 65000) de la política bnt-common-net-fw-onprem-sim, INGRESS",
				"falta una regla allow",
				"stages/2-networks/firewall.tf",
			},
		},
		{
			name: "sin VM DNS con UNKNOWN_IP", vm: nil, fixture: "routed_unknown_ip",
			wantArgs:  [][]string{{"--destination-ip-address=192.168.0.10", "--destination-port=22", "--protocol=TCP"}},
			wantNames: []string{"e2e-x-dev-onprem"},
			expect:    expectRouted, ok: true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			checks := onpremChecks("x", "example-project", src, sim, c.vm, "192.168.0.10")
			if len(checks) != len(c.wantArgs) {
				t.Fatalf("%d pruebas; se esperaban %d", len(checks), len(c.wantArgs))
			}
			raw, err := os.ReadFile(filepath.Join("testdata", "connectivity", c.fixture+".json"))
			if err != nil {
				t.Fatal(err)
			}
			var result map[string]any
			if err := json.Unmarshal(raw, &result); err != nil {
				t.Fatal(err)
			}
			for i, check := range checks {
				want := append(append(append([]string{}, src...), c.wantArgs[i]...),
					"--destination-network=projects/example-project/global/networks/"+sim,
					"--destination-project=example-project")
				if strings.Join(check.args, " ") != strings.Join(want, " ") {
					t.Errorf("argumentos de %s:\n  %v\nse esperaban\n  %v", check.name, check.args, want)
				}
				if check.name != c.wantNames[i] || check.project != "example-project" || check.expect != c.expect {
					t.Errorf("prueba %d: %s en %s con %s; se esperaba %s con %s", i, check.name, check.project, check.expect, c.wantNames[i], c.expect)
				}
				err := evaluateConnectivity(check.expect, result)
				if c.ok && err != nil {
					t.Errorf("%s debía pasar y falló: %v", check.name, err)
				}
				if !c.ok && err == nil {
					t.Errorf("%s debía fallar y pasó", check.name)
				}
				// El error que imprime runConnectivityCheck (error + rationale) debe decir que lo
				// descartó el firewall, con qué regla y dónde se arregla.
				if !c.ok && err != nil {
					msg := err.Error() + ": " + check.rationale
					for _, want := range c.wantInError {
						if !strings.Contains(msg, want) {
							t.Errorf("%s: el error no dice %q:\n  %s", check.name, want, msg)
						}
					}
				}
			}
		})
	}

	// testId de connectivityTests.create: de 1 a 40 caracteres. apply.yml usa
	// TEST_E2E_RUN_ID = smoke-<github.run_id> (11 dígitos el 2026-12-02; aquí 12 de margen).
	for _, v := range []*onpremDNSVM{vm, nil} {
		for _, check := range onpremChecks("smoke-123456789012", "example-project", src, sim, v, "192.168.0.10") {
			if len(check.name) > 40 {
				t.Errorf("%s: %d caracteres; testId admite hasta 40", check.name, len(check.name))
			}
		}
	}
}
