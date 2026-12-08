// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package internal_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/anthropics/terraform-provider-anthropic/internal"
)

const skillManifest = "---\nname: notes\ndescription: Field notes.\n---\nTake notes.\n"

var (
	skillTypes = []string{"anthropic_skill", "anthropic_beta_skill"}
	// notText is not valid UTF-8, so no Terraform string can hold it.
	notText    = []byte{0x50, 0x4b, 0xff, 0xfe, 0x00, 0x80}
	textFiles  = map[string][]byte{"SKILL.md": []byte(skillManifest), "ref/deep/table.txt": []byte("a\tb\n")}
	mixedFiles = map[string][]byte{"SKILL.md": []byte(skillManifest), "ref/deep/table.txt": []byte("a\tb\n"), "data.bin": notText}
)

// skillAPI holds one skill, named "notes". Every upload makes a new version, and
// download answers a request for a version's files.
type skillAPI struct {
	*httptest.Server
	download  func(http.ResponseWriter)
	workspace string // the one the credentials act in

	mu       sync.Mutex
	version  int
	requests []string
	betas    []string // the anthropic-beta header of each download
}

func newSkillAPI(t *testing.T, download func(http.ResponseWriter)) *skillAPI {
	t.Helper()
	f := &skillAPI{download: download, workspace: testWorkspace, version: 1}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		w.Header().Set("content-type", "application/json")
		w.Header().Set("anthropic-organization-id", testOrg)
		w.Header().Set("anthropic-workspace-id", f.workspace)
		if r.URL.Path == "/v1/models" {
			_, _ = w.Write([]byte(`{"data":[],"has_more":false}`))
			return
		}
		f.requests = append(f.requests, r.Method+" "+r.URL.Path)
		switch r.Method + " " + r.URL.Path {
		case "GET /v1/skills/skill_1", "POST /v1/skills":
			_, _ = fmt.Fprintf(w, `{"id":"skill_1","type":"skill","display_name":"notes","latest_version_id":"skver_%d","source":{"type":"custom"},
				"created_at":"2026-09-03T12:00:00Z","updated_at":"2026-09-03T12:00:0%[1]dZ"}`, f.version)
		case fmt.Sprintf("GET /v1/skills/skill_1/versions/skver_%d/content", f.version):
			f.betas = append(f.betas, r.Header.Get("anthropic-beta"))
			f.download(w)
		case "POST /v1/skills/skill_1/versions":
			f.version++
			_, _ = fmt.Fprintf(w, `{"id":"skver_%d","type":"skill_version","skill_id":"skill_1","name":"notes","created_at":"2026-09-03T12:00:0%[1]dZ"}`, f.version)
		default:
			refuse(http.StatusNotFound)(w)
		}
	}))
	t.Cleanup(f.Close)
	return f
}

// archive answers a download as the API does: a zip whose one top-level
// directory is the skill's name, whatever directory the upload used.
func archive(t *testing.T, files map[string][]byte) func(http.ResponseWriter) {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, p := range slices.Sorted(maps.Keys(files)) {
		entry, err := zw.Create("notes/" + p)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write(files[p]); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return func(w http.ResponseWriter) {
		w.Header().Set("content-type", "application/zip")
		_, _ = w.Write(buf.Bytes())
	}
}

// refuse answers with an error status, and asks for no wait before a retry.
func refuse(status int) func(http.ResponseWriter) {
	return func(w http.ResponseWriter) {
		w.Header().Set("retry-after", "0")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"type":"error","error":{"type":"api_error","message":"the API's own words"}}`))
	}
}

// publish makes a new version, as someone outside Terraform would.
func (f *skillAPI) publish() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.version++
}

// take returns the requests made since the last call, but for the provider's own.
func (f *skillAPI) take() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	requests := f.requests
	f.requests = nil
	return requests
}

// skillRun drives one skill resource through the real provider, guards
// included, the way Terraform does.
type skillRun struct {
	t        *testing.T
	srv      tfprotov6.ProviderServer
	typeName string
	typ      tftypes.Type
	state    *tfprotov6.DynamicValue
	private  []byte
	config   map[string]tftypes.Value // of the latest plan
}

func (f *skillAPI) run(t *testing.T, typeName string, block map[string]tftypes.Value) *skillRun {
	t.Helper()
	ctx := context.Background()
	srv := providerserver.NewProtocol6(internal.NewProvider("test")())()
	objType := internal.ProviderSchema(ctx).Type().TerraformType(ctx).(tftypes.Object)
	vals := map[string]tftypes.Value{}
	for name, typ := range objType.AttributeTypes {
		vals[name] = tftypes.NewValue(typ, nil)
	}
	vals["organization_id"] = tftypes.NewValue(tftypes.String, testOrg)
	vals["base_url"] = tftypes.NewValue(tftypes.String, f.URL)
	vals["api_key"] = tftypes.NewValue(tftypes.String, "key")
	maps.Copy(vals, block)
	config, err := tfprotov6.NewDynamicValue(objType, tftypes.NewValue(objType, vals))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := srv.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{Config: &config})
	if err != nil || len(protoErrors(resp.Diagnostics)) != 0 {
		t.Fatalf("configure: %v %v", err, protoErrors(resp.Diagnostics))
	}
	return &skillRun{t: t, srv: srv, typeName: typeName, typ: resourceType(t, srv, typeName)}
}

// imported runs `terraform import`, which reads the skill after importing its
// id, and returns the read's diagnostics.
func (s *skillRun) imported() []*tfprotov6.Diagnostic {
	s.t.Helper()
	resp, err := s.srv.ImportResourceState(context.Background(), &tfprotov6.ImportResourceStateRequest{TypeName: s.typeName, ID: "skill_1"})
	if err != nil || len(protoErrors(resp.Diagnostics)) != 0 {
		s.t.Fatalf("import: %v %v", err, protoErrors(resp.Diagnostics))
	}
	s.state, s.private = resp.ImportedResources[0].State, resp.ImportedResources[0].Private
	return s.refresh()
}

func (s *skillRun) refresh() []*tfprotov6.Diagnostic {
	s.t.Helper()
	resp, err := s.srv.ReadResource(context.Background(), &tfprotov6.ReadResourceRequest{TypeName: s.typeName, CurrentState: s.state, Private: s.private})
	if err != nil {
		s.t.Fatal(err)
	}
	s.state, s.private = resp.NewState, resp.Private
	return resp.Diagnostics
}

// files is a set of `file` blocks. A value that starts with "source:" gives the
// file's source, and any other value its content.
func (s *skillRun) files(files map[string]string) tftypes.Value {
	setT := s.typ.(tftypes.Object).AttributeTypes["file"].(tftypes.Set)
	items := []tftypes.Value{}
	for p, c := range files {
		content, source := tftypes.NewValue(tftypes.String, c), tftypes.NewValue(tftypes.String, nil)
		if rest, ok := strings.CutPrefix(c, "source:"); ok {
			content, source = source, tftypes.NewValue(tftypes.String, rest)
		}
		items = append(items, tftypes.NewValue(setT.ElementType, map[string]tftypes.Value{
			"path": tftypes.NewValue(tftypes.String, p), "content": content, "source": source,
		}))
	}
	return tftypes.NewValue(setT, items)
}

// plan plans a configuration that sets these files and, if any, these other
// arguments. A run with no state yet plans a create.
func (s *skillRun) plan(files map[string]string, others ...map[string]tftypes.Value) *tfprotov6.PlanResourceChangeResponse {
	s.t.Helper()
	s.config = map[string]tftypes.Value{"file": s.files(files)}
	for _, other := range others {
		maps.Copy(s.config, other)
	}
	prior := s.state
	if prior == nil {
		prior = null(s.t, s.typ)
	}
	resp, err := s.srv.PlanResourceChange(context.Background(), &tfprotov6.PlanResourceChangeRequest{
		TypeName: s.typeName, PriorState: prior, PriorPrivate: s.private,
		Config: with(s.t, s.typ, nil, s.config), ProposedNewState: with(s.t, s.typ, s.state, s.config),
	})
	if err != nil {
		s.t.Fatal(err)
	}
	return resp
}

// apply applies the latest plan.
func (s *skillRun) apply(planned *tfprotov6.PlanResourceChangeResponse) []*tfprotov6.Diagnostic {
	s.t.Helper()
	prior := s.state
	if prior == nil {
		prior = null(s.t, s.typ)
	}
	resp, err := s.srv.ApplyResourceChange(context.Background(), &tfprotov6.ApplyResourceChangeRequest{
		TypeName: s.typeName, PriorState: prior, PlannedState: planned.PlannedState, PlannedPrivate: planned.PlannedPrivate,
		Config: with(s.t, s.typ, nil, s.config),
	})
	if err != nil {
		s.t.Fatal(err)
	}
	s.state, s.private = resp.NewState, resp.Private
	return resp.Diagnostics
}

// publishes plans and applies these files, which must make a new version.
func (s *skillRun) publishes(api *skillAPI, files map[string]string) {
	s.t.Helper()
	api.take()
	planned := s.plan(files)
	if len(planned.Diagnostics) != 0 || len(planned.RequiresReplace) != 0 || s.version(planned.PlannedState) != "" {
		s.t.Fatalf("the plan must leave latest_version_id unknown, got %q (%v, replacing %v)", s.version(planned.PlannedState), planned.Diagnostics, planned.RequiresReplace)
	}
	if diags := s.apply(planned); len(diags) != 0 {
		s.t.Fatalf("apply: %v", diags)
	}
	if got, want := api.take(), []string{"POST /v1/skills/skill_1/versions"}; !slices.Equal(got, want) {
		s.t.Errorf("the apply asked %v, want %v", got, want)
	}
	if got, want := s.version(s.state), fmt.Sprintf("skver_%d", api.version); got != want {
		s.t.Errorf("latest_version_id = %q, want the new version %q", got, want)
	}
}

// keepsTheVersion plans and applies these files, which must update the blocks in
// state and publish nothing.
func (s *skillRun) keepsTheVersion(api *skillAPI, files map[string]string) {
	s.t.Helper()
	api.take()
	before := s.attributes(s.state)
	planned := s.plan(files)
	if len(planned.Diagnostics) != 0 || len(planned.RequiresReplace) != 0 {
		s.t.Fatalf("plan: %v, replacing %v", planned.Diagnostics, planned.RequiresReplace)
	}
	for _, name := range []string{"latest_version_id", "updated_at"} {
		if got := s.attributes(planned.PlannedState)[name]; !got.Equal(before[name]) {
			s.t.Errorf("the plan changes %s to %s", name, got)
		}
	}
	if diags := s.apply(planned); len(diags) != 0 {
		s.t.Fatalf("apply: %v", diags)
	}
	if got, want := api.take(), []string{"GET /v1/skills/skill_1"}; !slices.Equal(got, want) {
		s.t.Errorf("the apply asked %v, want %v", got, want)
	}
	if !s.same(s.state, planned.PlannedState) {
		s.t.Error("the applied state differs from the plan")
	}
	if got := s.recorded(); !maps.Equal(got, files) {
		s.t.Errorf("state records %q, want %q", got, files)
	}
	if again := s.plan(files); len(again.Diagnostics) != 0 || !s.same(again.PlannedState, s.state) {
		s.t.Errorf("the next plan changes the skill, or says %v", again.Diagnostics)
	}
}

func (s *skillRun) decode(value *tfprotov6.DynamicValue) tftypes.Value {
	s.t.Helper()
	val, err := value.Unmarshal(s.typ)
	if err != nil {
		s.t.Fatal(err)
	}
	return val
}

func (s *skillRun) same(a, b *tfprotov6.DynamicValue) bool {
	s.t.Helper()
	return s.decode(a).Equal(s.decode(b))
}

func (s *skillRun) attributes(value *tfprotov6.DynamicValue) map[string]tftypes.Value {
	s.t.Helper()
	attrs := map[string]tftypes.Value{}
	if err := s.decode(value).As(&attrs); err != nil {
		s.t.Fatal(err)
	}
	return attrs
}

// version is the latest_version_id in value, or "" if it is not known.
func (s *skillRun) version(value *tfprotov6.DynamicValue) string {
	s.t.Helper()
	var version string
	if v := s.attributes(value)["latest_version_id"]; v.IsKnown() {
		if err := v.As(&version); err != nil {
			s.t.Fatal(err)
		}
	}
	return version
}

// recorded is what state holds of the skill's files, written as files takes them.
func (s *skillRun) recorded() map[string]string {
	s.t.Helper()
	var blocks []tftypes.Value
	if err := s.attributes(s.state)["file"].As(&blocks); err != nil {
		s.t.Fatal(err)
	}
	text := func(v tftypes.Value) (got string) {
		if err := v.As(&got); err != nil {
			s.t.Fatal(err)
		}
		return got
	}
	files := map[string]string{}
	for _, block := range blocks {
		f := map[string]tftypes.Value{}
		if err := block.As(&f); err != nil {
			s.t.Fatal(err)
		}
		if f["source"].IsNull() {
			files[text(f["path"])] = text(f["content"])
		} else {
			files[text(f["path"])] = "source:" + text(f["source"])
		}
	}
	return files
}

// workspace is the workspace that private state records for the skill, or "" if
// it records none.
func (s *skillRun) workspace() string {
	s.t.Helper()
	var private map[string][]byte
	var record struct {
		WorkspaceID string `json:"workspace_id"`
	}
	if len(s.private) != 0 {
		if err := json.Unmarshal(s.private, &private); err != nil {
			s.t.Fatal(err)
		}
	}
	if raw := private["platform"]; len(raw) != 0 {
		if err := json.Unmarshal(raw, &record); err != nil {
			s.t.Fatal(err)
		}
	}
	return record.WorkspaceID
}

func warnings(diags []*tfprotov6.Diagnostic) []string {
	var out []string
	for _, d := range diags {
		if d.Severity == tfprotov6.DiagnosticSeverityWarning {
			out = append(out, d.Summary)
		}
	}
	return out
}

// onDisk writes files under a new directory and returns, for each, the `file`
// block that uploads it from there as a file of the directory dir.
func onDisk(t *testing.T, dir string, files map[string][]byte) map[string]string {
	t.Helper()
	root := t.TempDir()
	blocks := map[string]string{}
	for p, b := range files {
		at := filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(at), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(at, b, 0o600); err != nil {
			t.Fatal(err)
		}
		blocks[dir+"/"+p] = "source:" + at
	}
	return blocks
}

// asContent is the `file` blocks that give files as text, in the directory dir.
func asContent(dir string, files map[string][]byte) map[string]string {
	blocks := map[string]string{}
	for p, b := range files {
		blocks[dir+"/"+p] = string(b)
	}
	return blocks
}

// What a user sees of an imported skill must not depend on whether their
// organization and credential may download its files.
func TestAnImportRecordsNoFilesWhetherOrNotItReadThem(t *testing.T) {
	isolateEnv(t)
	for _, typeName := range skillTypes {
		t.Run(typeName, func(t *testing.T) {
			api := newSkillAPI(t, archive(t, mixedFiles))
			s := api.run(t, typeName, nil)
			if diags := s.imported(); len(diags) != 0 {
				t.Fatalf("import: %v", diags)
			}
			if got, want := api.take(), []string{"GET /v1/skills/skill_1", "GET /v1/skills/skill_1/versions/skver_1/content"}; !slices.Equal(got, want) {
				t.Errorf("requests = %v, want %v", got, want)
			}
			if got := s.recorded(); len(got) != 0 || !s.attributes(s.state)["source_sha256"].IsNull() {
				t.Errorf("state records %q and the hashes %s", got, s.attributes(s.state)["source_sha256"])
			}
			refused := newSkillAPI(t, refuse(http.StatusNotFound)).run(t, typeName, nil)
			refused.imported()
			if !s.same(s.state, refused.state) {
				t.Errorf("state differs from that of an import that read no files:\n%s\n%s", s.decode(s.state), s.decode(refused.state))
			}

			// Only the import downloads.
			state, private := s.state, s.private
			if diags := s.refresh(); len(diags) != 0 || !s.same(s.state, state) || !bytes.Equal(s.private, private) {
				t.Errorf("the refresh changed the state or the private state, or said %v", diags)
			}
			if got, want := api.take(), []string{"GET /v1/skills/skill_1"}; !slices.Equal(got, want) {
				t.Errorf("the refresh asked %v, want %v", got, want)
			}
		})
	}
}

// The provider's `betas` go to the resources that have a `betas` attribute.
func TestTheDownloadSendsTheProvidersBetasForTheBetaResourceOnly(t *testing.T) {
	isolateEnv(t)
	betas := map[string]tftypes.Value{"betas": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{tftypes.NewValue(tftypes.String, "some-beta")})}
	for typeName, want := range map[string]string{"anthropic_skill": "", "anthropic_beta_skill": "some-beta"} {
		api := newSkillAPI(t, archive(t, textFiles))
		if diags := api.run(t, typeName, betas).imported(); len(diags) != 0 {
			t.Fatalf("%s: %v", typeName, diags)
		}
		if !slices.Equal(api.betas, []string{want}) {
			t.Errorf("%s: the download sent anthropic-beta %q, want %q", typeName, api.betas, want)
		}
	}
}

// An upload would make a new version of the files that the skill already has.
func TestTheFilesThatTheImportFoundAreNotPublishedAgain(t *testing.T) {
	isolateEnv(t)
	for name, tc := range map[string]struct {
		published map[string][]byte
		blocks    func(t *testing.T) map[string]string
	}{
		"as content":        {textFiles, func(*testing.T) map[string]string { return asContent("notes", textFiles) }},
		"from source":       {mixedFiles, func(t *testing.T) map[string]string { return onDisk(t, "notes", mixedFiles) }},
		"another directory": {textFiles, func(*testing.T) map[string]string { return asContent("my-folder", textFiles) }},
		"content and source": {mixedFiles, func(t *testing.T) map[string]string {
			blocks := asContent("notes", textFiles)
			maps.Copy(blocks, onDisk(t, "notes", map[string][]byte{"data.bin": notText}))
			return blocks
		}},
	} {
		for _, typeName := range skillTypes {
			t.Run(name+"/"+typeName, func(t *testing.T) {
				api := newSkillAPI(t, archive(t, tc.published))
				s := api.run(t, typeName, nil)
				s.imported()
				s.keepsTheVersion(api, tc.blocks(t))
			})
		}
	}
}

func TestFilesThatDifferFromTheImportedOnesArePublished(t *testing.T) {
	isolateEnv(t)
	after := func(change func(map[string][]byte)) map[string][]byte {
		files := maps.Clone(textFiles)
		change(files)
		return files
	}
	for name, files := range map[string]map[string][]byte{
		"one byte changed": after(func(f map[string][]byte) { f["ref/deep/table.txt"] = []byte("a\tc\n") }),
		"a file added":     after(func(f map[string][]byte) { f["more.md"] = []byte("more\n") }),
		"a file removed":   after(func(f map[string][]byte) { delete(f, "ref/deep/table.txt") }),
		"a file moved": after(func(f map[string][]byte) {
			f["ref/table.txt"] = f["ref/deep/table.txt"]
			delete(f, "ref/deep/table.txt")
		}),
	} {
		for _, typeName := range skillTypes {
			for way, blocks := range map[string]map[string]string{"content": asContent("notes", files), "source": onDisk(t, "notes", files)} {
				t.Run(name+"/"+typeName+"/"+way, func(t *testing.T) {
					api := newSkillAPI(t, archive(t, textFiles))
					s := api.run(t, typeName, nil)
					s.imported()
					s.publishes(api, blocks)
				})
			}
		}
	}
}

// Only an import's first files are compared. State that records files plans a
// change to them as a new version, whatever their bytes.
func TestTheSameBytesWrittenAnotherWayArePublishedOnceStateRecordsFiles(t *testing.T) {
	isolateEnv(t)
	for _, typeName := range skillTypes {
		t.Run("created/"+typeName, func(t *testing.T) {
			api := newSkillAPI(t, archive(t, textFiles))
			s := api.run(t, typeName, nil)
			if diags := s.apply(s.plan(asContent("notes", textFiles))); len(diags) != 0 {
				t.Fatalf("create: %v", diags)
			}
			s.publishes(api, onDisk(t, "notes", textFiles))
		})
		t.Run("imported and applied/"+typeName, func(t *testing.T) {
			api := newSkillAPI(t, archive(t, textFiles))
			s := api.run(t, typeName, nil)
			s.imported()
			s.keepsTheVersion(api, asContent("notes", textFiles))
			s.publishes(api, onDisk(t, "notes", textFiles))
		})
	}
}

// The hashes describe the version that the import found, not the one that
// someone has published since.
func TestAVersionPublishedElsewhereAfterTheImportIsReplaced(t *testing.T) {
	isolateEnv(t)
	for _, typeName := range skillTypes {
		api := newSkillAPI(t, archive(t, textFiles))
		s := api.run(t, typeName, nil)
		s.imported()
		api.publish()
		if diags := s.refresh(); len(diags) != 1 || !slices.Equal(warnings(diags), []string{"Skill changed outside Terraform"}) {
			t.Fatalf("%s: refresh: %v", typeName, diags)
		}
		s.publishes(api, asContent("notes", textFiles))
	}
}

// A saved plan, or `-refresh=false`, applies with no refresh to notice the new
// version. Succeeding would leave someone else's files live.
func TestAVersionPublishedElsewhereFailsAnApplyThatWouldPublishNothing(t *testing.T) {
	isolateEnv(t)
	for _, typeName := range skillTypes {
		api := newSkillAPI(t, archive(t, textFiles))
		s := api.run(t, typeName, nil)
		s.imported()
		api.publish()
		planned := s.plan(asContent("notes", textFiles))
		if s.version(planned.PlannedState) != "skver_1" {
			t.Fatalf("%s: this test is about a plan that publishes nothing", typeName)
		}
		api.take()
		before := s.state
		diags := s.apply(planned)
		if len(diags) != 1 || !slices.Equal(protoErrors(diags), []string{"Skill changed outside Terraform"}) {
			t.Fatalf("%s: apply: %v", typeName, diags)
		}
		if want := "Skill skill_1 is at version skver_2, but this plan was made when it was at version skver_1. Nothing was published. Run the plan again."; diags[0].Detail != want {
			t.Errorf("%s: the error says %q, want %q", typeName, diags[0].Detail, want)
		}
		if got, want := api.take(), []string{"GET /v1/skills/skill_1"}; !slices.Equal(got, want) || !s.same(s.state, before) {
			t.Errorf("%s: the apply must leave the skill and its state alone, but asked %v", typeName, got)
		}
		s.publishes(api, asContent("notes", textFiles))
	}
}

// The download is the last request of the read, and the guards go by the last
// answer. A refusal there says nothing about the skill, which the API has just
// returned: the skill stays in state, the read is not an error, and nothing but
// the Go SDK, on a server error, asks again.
func TestAnImportThatCannotReadTheFilesWarnsAndThenPublishes(t *testing.T) {
	isolateEnv(t)
	for name, tc := range map[string]struct {
		download func(http.ResponseWriter)
		asked    int
		says     string
	}{
		"404":       {refuse(http.StatusNotFound), 1, "404 Not Found\n  the API's own words"},
		"403":       {refuse(http.StatusForbidden), 1, "403 Forbidden\n  the API's own words"},
		"500":       {refuse(http.StatusInternalServerError), 3, "500 Internal Server Error\n  the API's own words"},
		"not a zip": {func(w http.ResponseWriter) { _, _ = w.Write([]byte("<html>")) }, 1, "not a valid zip file"},
	} {
		for _, typeName := range skillTypes {
			t.Run(name+"/"+typeName, func(t *testing.T) {
				api := newSkillAPI(t, tc.download)
				s := api.run(t, typeName, nil)
				diags := s.imported()
				if len(diags) != 1 || !slices.Equal(warnings(diags), []string{"Skill files were not read"}) {
					t.Fatalf("want one warning, got %v", diags)
				}
				if detail := diags[0].Detail; !strings.Contains(detail, "the next apply publishes the configured files as a new version") || !strings.Contains(detail, tc.says) {
					t.Errorf("the warning must say what follows, and %q: %s", tc.says, detail)
				}
				want := append([]string{"GET /v1/skills/skill_1"}, slices.Repeat([]string{"GET /v1/skills/skill_1/versions/skver_1/content"}, tc.asked)...)
				if got := api.take(); !slices.Equal(got, want) {
					t.Errorf("requests = %v, want %v", got, want)
				}
				if s.version(s.state) != "skver_1" {
					t.Fatalf("want the skill at skver_1, got %q", s.version(s.state))
				}
				s.publishes(api, asContent("notes", textFiles))
			})
		}
	}
}

// Recording a stopped import would leave a skill whose files get published again.
func TestAnImportStoppedDuringTheDownloadFails(t *testing.T) {
	isolateEnv(t)
	for _, typeName := range skillTypes {
		ctx, stop := context.WithCancel(context.Background())
		defer stop()
		s := newSkillAPI(t, func(http.ResponseWriter) { stop() }).run(t, typeName, nil)
		imported, err := s.srv.ImportResourceState(ctx, &tfprotov6.ImportResourceStateRequest{TypeName: typeName, ID: "skill_1"})
		if err != nil || len(protoErrors(imported.Diagnostics)) != 0 {
			t.Fatalf("%s: import: %v %v", typeName, err, imported.Diagnostics)
		}
		read, err := s.srv.ReadResource(ctx, &tfprotov6.ReadResourceRequest{
			TypeName: typeName, CurrentState: imported.ImportedResources[0].State, Private: imported.ImportedResources[0].Private,
		})
		if err != nil {
			t.Fatal(err)
		}
		if errs := protoErrors(read.Diagnostics); !slices.Equal(errs, []string{"Request cancelled"}) || len(warnings(read.Diagnostics)) != 0 {
			t.Errorf("%s: want one error and no warning, got %v", typeName, read.Diagnostics)
		}
	}
}

// The plan promised that the version stays, which the file on disk no longer allows.
func TestASourceFileEditedAfterAPlanThatPublishesNothingFailsTheApply(t *testing.T) {
	isolateEnv(t)
	for _, typeName := range skillTypes {
		api := newSkillAPI(t, archive(t, textFiles))
		s := api.run(t, typeName, nil)
		s.imported()
		blocks := onDisk(t, "notes", textFiles)
		planned := s.plan(blocks)
		if s.version(planned.PlannedState) != "skver_1" {
			t.Fatalf("%s: this test is about a plan that publishes nothing", typeName)
		}
		if err := os.WriteFile(strings.TrimPrefix(blocks["notes/ref/deep/table.txt"], "source:"), []byte("edited"), 0o600); err != nil {
			t.Fatal(err)
		}
		api.take()
		before := s.state
		if errs := protoErrors(s.apply(planned)); !slices.Equal(errs, []string{"A skill file changed after the plan"}) {
			t.Errorf("%s: errors = %v", typeName, errs)
		}
		if got := api.take(); len(got) != 0 || !s.same(s.state, before) {
			t.Errorf("%s: the apply must leave the skill and its state alone, but asked %v", typeName, got)
		}
	}
}

// `terraform import` needs a resource block, which may still be empty, and a
// skill must be unprotected in an apply of its own. Neither publishes, so the
// files that follow are still the first.
func TestAnEmptyBlockPlansNothingAndKeepsTheHashes(t *testing.T) {
	isolateEnv(t)
	unprotected := map[string]tftypes.Value{"deletion_protection": tftypes.NewValue(tftypes.Bool, false)}
	for _, typeName := range skillTypes {
		api := newSkillAPI(t, archive(t, textFiles))
		s := api.run(t, typeName, nil)
		s.imported()
		api.take()
		if planned := s.plan(nil); len(planned.Diagnostics) != 0 || !s.same(planned.PlannedState, s.state) {
			t.Errorf("%s: an empty block plans a change, or says %v", typeName, planned.Diagnostics)
		}
		if diags := s.apply(s.plan(nil, unprotected)); len(diags) != 0 {
			t.Fatalf("%s: apply: %v", typeName, diags)
		}
		if got := api.take(); len(got) != 0 {
			t.Errorf("%s: the apply asked %v", typeName, got)
		}

		// A replacement creates a skill, and the API refuses one with no files.
		renamed := map[string]tftypes.Value{"display_name": tftypes.NewValue(tftypes.String, "Field notes")}
		if errs := protoErrors(s.plan(nil, unprotected, renamed).Diagnostics); !slices.Equal(errs, []string{"Invalid skill file layout"}) {
			t.Errorf("%s: a replacement with no files: errors = %v", typeName, errs)
		}

		planned := s.plan(asContent("notes", textFiles), unprotected)
		if len(planned.Diagnostics) != 0 || s.version(planned.PlannedState) != "skver_1" {
			t.Errorf("%s: the plan must keep the version, got %q (%v)", typeName, s.version(planned.PlannedState), planned.Diagnostics)
		}
	}
}

// An update that publishes nothing still asks for the skill, and must fail if the
// credentials cannot reach it. For state that names no workspace yet, the guard
// would otherwise record the wrong one, and refuse the skill's own credentials
// from then on.
func TestAnUpdateThatPublishesNothingFailsIfTheSkillIsOutOfReach(t *testing.T) {
	isolateEnv(t)
	elsewhere := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")
		w.Header().Set("anthropic-organization-id", testOrg)
		w.Header().Set("anthropic-workspace-id", workspaceB)
		if r.URL.Path == "/v1/models" {
			_, _ = w.Write([]byte(`{"data":[],"has_more":false}`))
			return
		}
		refuse(http.StatusNotFound)(w)
	}))
	t.Cleanup(elsewhere.Close)
	for _, typeName := range skillTypes {
		api := newSkillAPI(t, archive(t, textFiles))
		api.workspace = ""
		s := api.run(t, typeName, nil)
		s.imported()
		if got := s.workspace(); got != "" {
			t.Fatalf("%s: this test is about state that names no workspace: %q", typeName, got)
		}
		planned := s.plan(asContent("notes", textFiles))
		if s.version(planned.PlannedState) != "skver_1" {
			t.Fatalf("%s: this test is about a plan that publishes nothing", typeName)
		}

		s.srv = (&skillAPI{Server: elsewhere}).run(t, typeName, nil).srv
		if errs := protoErrors(s.apply(planned)); !slices.Equal(errs, []string{"Anthropic API error: 404 Not Found"}) {
			t.Errorf("%s: errors = %v", typeName, errs)
		}
		if got := s.workspace(); got != "" {
			t.Errorf("%s: the failed update recorded a workspace: %q", typeName, got)
		}
	}
}

// The body `null` does not say which version is live.
func TestAnUpdateThatPublishesNothingFailsOnANullAnswer(t *testing.T) {
	isolateEnv(t)
	nullAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")
		w.Header().Set("anthropic-organization-id", testOrg)
		w.Header().Set("anthropic-workspace-id", testWorkspace)
		if r.URL.Path == "/v1/models" {
			_, _ = w.Write([]byte(`{"data":[],"has_more":false}`))
			return
		}
		_, _ = w.Write([]byte(`null`))
	}))
	t.Cleanup(nullAPI.Close)
	for _, typeName := range skillTypes {
		s := newSkillAPI(t, archive(t, textFiles)).run(t, typeName, nil)
		s.imported()
		planned := s.plan(asContent("notes", textFiles))
		if s.version(planned.PlannedState) != "skver_1" {
			t.Fatalf("%s: this test is about a plan that publishes nothing", typeName)
		}
		s.srv = (&skillAPI{Server: nullAPI}).run(t, typeName, nil).srv
		before := s.state
		if errs := protoErrors(s.apply(planned)); !slices.Equal(errs, []string{"Unexpected response from the Anthropic API"}) || !s.same(s.state, before) {
			t.Errorf("%s: want one error and the state as it was, got %v", typeName, errs)
		}
	}
}

// State that version 0.1.0 wrote for an imported skill comes with no hashes.
// Nothing says what its version holds, so the files are published.
func TestASkillImportedWithoutHashesIsNotDownloadedLater(t *testing.T) {
	isolateEnv(t)
	for _, typeName := range skillTypes {
		api := newSkillAPI(t, archive(t, textFiles))
		s := api.run(t, typeName, nil)
		s.state = with(t, s.typ, nil, map[string]tftypes.Value{
			"id":                  tftypes.NewValue(tftypes.String, "skill_1"),
			"file":                s.files(nil),
			"display_name":        tftypes.NewValue(tftypes.String, "notes"),
			"deletion_protection": tftypes.NewValue(tftypes.Bool, true),
			"latest_version_id":   tftypes.NewValue(tftypes.String, "skver_1"),
			"source":              tftypes.NewValue(tftypes.String, "custom"),
			"type":                tftypes.NewValue(tftypes.String, "skill"),
			"created_at":          tftypes.NewValue(tftypes.String, "2026-09-03T12:00:00Z"),
			"updated_at":          tftypes.NewValue(tftypes.String, "2026-09-03T12:00:01Z"),
		})
		before := s.state
		if diags := s.refresh(); len(diags) != 0 || !s.same(s.state, before) {
			t.Errorf("%s: the refresh changed the state, or said %v", typeName, diags)
		}
		if got, want := api.take(), []string{"GET /v1/skills/skill_1"}; !slices.Equal(got, want) {
			t.Errorf("%s: the refresh asked %v, want %v", typeName, got, want)
		}
		s.publishes(api, asContent("notes", textFiles))
	}
}
