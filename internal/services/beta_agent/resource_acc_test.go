// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance tests for anthropic_beta_agent. Run with:
//
//	TF_ACC=1 ANTHROPIC_PROFILE=<scratch-org-profile> go test ./internal/services/beta_agent/ -run TestAccAgent -v
//
// Each test creates real agents in the organization the credentials point at
// and destroys (archives) them at the end of the run, so every test but
// TestAccAgent_deletionProtection creates them with deletion protection off.
package beta_agent_test

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

// A create followed by an unchanged apply must plan clean: the definition
// of "no perpetual diffs" — server-populated defaults (model.speed, the
// version token, empty collections) must not read back as drift.
func TestAccAgent_basic(t *testing.T) {
	name := "tf-acc-" + acctest.RandString(8)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + configBasic(name),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("anthropic_beta_agent.test", "name", name),
					resource.TestCheckResourceAttr("anthropic_beta_agent.test", "model.id", "claude-sonnet-5"),
					resource.TestCheckResourceAttrSet("anthropic_beta_agent.test", "id"),
					resource.TestCheckResourceAttrSet("anthropic_beta_agent.test", "version"),
				),
			},
			{
				// Re-applying the identical config must be a no-op.
				Config: tacc.ProviderConfig(t) + configBasic(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// Switching a tool from one union variant to another is an in-place update
// with no same-variant prior state to diff against — the case that once sent
// an empty variant body. It must apply cleanly and converge.
func TestAccAgent_switchToolArm(t *testing.T) {
	name := "tf-acc-" + acctest.RandString(8)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + configWithAgentToolset(name),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("anthropic_beta_agent.test", "tools.0.agent_toolset_20260401.default_config.enabled", "true"),
					resource.TestCheckResourceAttr("anthropic_beta_agent.test", "tools.0.agent_toolset_20260401.configs.1.web_fetch.allowed_domains.0", "docs.anthropic.com"),
					resource.TestCheckNoResourceAttr("anthropic_beta_agent.test", "tools.0.agent_toolset_20260401.configs.0.web_fetch"),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					expectPolicy(firstTool.AtMapKey("agent_toolset_20260401").AtMapKey("configs").AtSliceIndex(0).AtMapKey("bash"), "always_ask"),
				},
			},
			{
				Config: tacc.ProviderConfig(t) + configWithCustomTool(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_beta_agent.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.TestCheckResourceAttr(
					"anthropic_beta_agent.test", "tools.0.custom.name", "get_weather"),
			},
			{
				Config: tacc.ProviderConfig(t) + configWithCustomTool(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// A custom tool's permission policy must reach the API, read back as written,
// and change in place. State straight after an apply holds the planned values,
// so each apply is followed by a step that plans the same config again: its
// refresh reads the agent back from the API, and the same check then runs on
// what was read.
func TestAccAgent_customToolPolicy(t *testing.T) {
	name := "tf-acc-" + acctest.RandString(8)

	ask := configWithCustomToolPolicy(name, `{ always_ask = {} }`)
	asks := []statecheck.StateCheck{expectPolicy(firstTool.AtMapKey("custom"), "always_ask")}
	auto := configWithCustomToolPolicy(name, `{ auto = {} }`)
	autos := []statecheck.StateCheck{expectPolicy(firstTool.AtMapKey("custom"), "auto")}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:            tacc.ProviderConfig(t) + ask,
				ConfigStateChecks: asks,
			},
			{
				Config: tacc.ProviderConfig(t) + ask,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: asks,
			},
			{
				Config: tacc.ProviderConfig(t) + auto,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_beta_agent.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: autos,
			},
			{
				Config: tacc.ProviderConfig(t) + auto,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: autos,
			},
		},
	})
}

// A custom tool's policy that the configuration leaves out is planned and saved
// as the default, whether or not the API returns the default. Each apply is
// followed by a step whose refresh reads the agent back from the API.
func TestAccAgent_customToolPolicyDefaults(t *testing.T) {
	name := "tf-acc-" + acctest.RandString(8)

	auto := configWithCustomToolPolicy(name, `{ auto = {} }`)
	autos := []statecheck.StateCheck{expectPolicy(firstTool.AtMapKey("custom"), "auto")}
	allows := []statecheck.StateCheck{expectPolicy(firstTool.AtMapKey("custom"), "always_allow")}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:            tacc.ProviderConfig(t) + auto,
				ConfigStateChecks: autos,
			},
			{
				Config: tacc.ProviderConfig(t) + auto,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: autos,
			},
			{
				Config: tacc.ProviderConfig(t) + configWithCustomTool(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_beta_agent.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: allows,
			},
			{
				Config: tacc.ProviderConfig(t) + configWithCustomTool(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: allows,
			},
		},
	})
}

// A policy set outside Terraform, on a custom tool whose configuration writes
// none, is drift like any other: the next plan shows the default coming back,
// and the apply sends it.
func TestAccAgent_customToolPolicySetOutsideTerraform(t *testing.T) {
	name := "tf-acc-" + acctest.RandString(8)
	const addr = "anthropic_beta_agent.test"
	plansTheDefault := plancheck.ExpectKnownValue(addr, firstTool.AtMapKey("custom").AtMapKey("permission_policy"), knownvalue.ObjectExact(map[string]knownvalue.Check{
		"always_allow": knownvalue.ObjectExact(nil),
		"always_ask":   knownvalue.Null(),
		"auto":         knownvalue.Null(),
	}))
	allows := []statecheck.StateCheck{expectPolicy(firstTool.AtMapKey("custom"), "always_allow")}
	var agentID string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			if os.Getenv("TF_ACC_PROVIDER_SETTINGS") != "" {
				t.Skip("this test needs TF_ACC_PROVIDER_SETTINGS unset: it sets the policy with the credentials in the " +
					"ANTHROPIC_* variables, which may not reach an agent created under those settings")
			}
			tacc.PreCheck(t)
		},
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:            tacc.ProviderConfig(t) + configWithCustomTool(name),
				ConfigPlanChecks:  resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plansTheDefault}},
				ConfigStateChecks: allows,
				Check: resource.TestCheckResourceAttrWith(addr, "id", func(v string) error {
					agentID = v
					return nil
				}),
			},
			{
				PreConfig: func() {
					client := anthropic.NewClient()
					_, err := client.Beta.Agents.Update(context.Background(), agentID, anthropic.BetaAgentUpdateParams{
						Tools: []anthropic.BetaAgentUpdateParamsToolUnion{{OfCustom: &anthropic.BetaManagedAgentsCustomToolParams{
							Name:        "get_weather",
							Description: "Look up the weather for a city.",
							InputSchema: anthropic.BetaManagedAgentsCustomToolInputSchemaParam{
								Properties: map[string]any{"city": map[string]any{"type": "string"}},
							},
							PermissionPolicy: anthropic.BetaManagedAgentsCustomToolParamsPermissionPolicyUnion{
								OfAlwaysAsk: &anthropic.BetaManagedAgentsAlwaysAskPolicyParam{},
							},
						}}},
					})
					if err != nil {
						t.Fatalf("set the policy outside Terraform: %v", err)
					}
				},
				Config: tacc.ProviderConfig(t) + configWithCustomTool(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate),
						plansTheDefault,
					},
				},
				ConfigStateChecks: allows,
				Check: func(*terraform.State) error {
					client := anthropic.NewClient()
					agent, err := client.Beta.Agents.Get(context.Background(), agentID, anthropic.BetaAgentGetParams{})
					if err != nil {
						return err
					}
					for _, tool := range agent.Tools {
						// The API may leave the default out.
						if policy := tool.PermissionPolicy.Type; policy != "always_allow" && policy != "" {
							return fmt.Errorf("after the apply the API holds the policy %q", policy)
						}
					}
					return nil
				},
			},
			{
				Config: tacc.ProviderConfig(t) + configWithCustomTool(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: allows,
			},
		},
	})
}

// A toolset's policy that is taken out of the configuration goes back to its
// default, and the plan says so: whether only the line goes, or the whole
// `default_config`. Where the whole `configs` goes, its tools stay listed and keep
// their policies. Each apply is followed by a plan whose refresh reads the agent
// back from the API.
func TestAccAgent_toolsetPolicyDefaults(t *testing.T) {
	name := "tf-acc-" + acctest.RandString(8)
	const addr = "anthropic_beta_agent.test"

	written := configWithToolsets(name, `{ always_ask = {} }`, `{ always_allow = {} }`)
	update := plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + configWithBareToolsets(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					planPolicy(builtInToolset.AtMapKey("default_config"), "always_allow"),
					planPolicy(mcpToolset.AtMapKey("default_config"), "always_ask"),
				}},
			},
			{
				Config:            tacc.ProviderConfig(t) + written,
				ConfigStateChecks: toolsetPolicies(expectPolicy, "always_ask", "always_allow"),
			},
			{
				Config:            tacc.ProviderConfig(t) + configWithToolsets(name, "", ""),
				ConfigPlanChecks:  resource.ConfigPlanChecks{PreApply: append(toolsetPolicies(planPolicy, "always_allow", "always_ask"), update)},
				ConfigStateChecks: toolsetPolicies(expectPolicy, "always_allow", "always_ask"),
			},
			{
				Config:            tacc.ProviderConfig(t) + configWithToolsets(name, "", ""),
				ConfigPlanChecks:  resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
				ConfigStateChecks: toolsetPolicies(expectPolicy, "always_allow", "always_ask"),
			},
			{
				Config:            tacc.ProviderConfig(t) + written,
				ConfigStateChecks: toolsetPolicies(expectPolicy, "always_ask", "always_allow"),
			},
			{
				Config: tacc.ProviderConfig(t) + configWithBareToolsets(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: append(append(
					defaultConfigPolicies(planPolicy, "always_allow", "always_ask"), listedToolPolicies(planPolicy, "always_ask", "always_allow")...), update)},
			},
			{
				Config:            tacc.ProviderConfig(t) + configWithBareToolsets(name),
				ConfigPlanChecks:  resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
				ConfigStateChecks: append(defaultConfigPolicies(expectPolicy, "always_allow", "always_ask"), listedToolPolicies(expectPolicy, "always_ask", "always_allow")...),
			},
		},
	})
}

// A policy set outside Terraform, in a toolset whose configuration writes none,
// is drift like any other: the next plan shows the default coming back, and the
// apply sends it.
func TestAccAgent_toolsetPolicySetOutsideTerraform(t *testing.T) {
	name := "tf-acc-" + acctest.RandString(8)
	const addr = "anthropic_beta_agent.test"
	config := configWithToolsets(name, "", "")
	plansTheDefaults := toolsetPolicies(planPolicy, "always_allow", "always_ask")
	defaults := toolsetPolicies(expectPolicy, "always_allow", "always_ask")
	var agentID string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			if os.Getenv("TF_ACC_PROVIDER_SETTINGS") != "" {
				t.Skip("this test needs TF_ACC_PROVIDER_SETTINGS unset: it sets the policies with the credentials in the " +
					"ANTHROPIC_* variables, which may not reach an agent created under those settings")
			}
			tacc.PreCheck(t)
		},
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:            tacc.ProviderConfig(t) + config,
				ConfigPlanChecks:  resource.ConfigPlanChecks{PreApply: plansTheDefaults},
				ConfigStateChecks: defaults,
				Check: resource.TestCheckResourceAttrWith(addr, "id", func(v string) error {
					agentID = v
					return nil
				}),
			},
			{
				PreConfig: func() {
					client := anthropic.NewClient()
					_, err := client.Beta.Agents.Update(context.Background(), agentID, anthropic.BetaAgentUpdateParams{}, option.WithRequestBody("application/json", []byte(`{"tools": [
						{"type": "agent_toolset_20260401", "default_config": {"permission_policy": {"type": "always_ask"}},
							"configs": [{"type": "bash", "name": "bash", "permission_policy": {"type": "always_ask"}}]},
						{"type": "mcp_toolset", "mcp_server_name": "docs", "default_config": {"permission_policy": {"type": "always_allow"}},
							"configs": [{"name": "search", "permission_policy": {"type": "always_allow"}}]}
					]}`)))
					if err != nil {
						t.Fatalf("set the policies outside Terraform: %v", err)
					}
				},
				Config:            tacc.ProviderConfig(t) + config,
				ConfigPlanChecks:  resource.ConfigPlanChecks{PreApply: append(plansTheDefaults, plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate))},
				ConfigStateChecks: defaults,
			},
			{
				Config:            tacc.ProviderConfig(t) + config,
				ConfigPlanChecks:  resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
				ConfigStateChecks: defaults,
			},
		},
	})
}

// Removing user-owned collections from config must clear them on the API.
// The update endpoint is merge-style (omission does not clear), so the
// provider has to send the clear itself; this exercises exactly that.
func TestAccAgent_clearCollections(t *testing.T) {
	name := "tf-acc-" + acctest.RandString(8)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + configWithMCPServer(name),
				Check:  resource.TestCheckResourceAttr("anthropic_beta_agent.test", "mcp_servers.#", "1"),
			},
			{
				// Drop mcp_servers and the mcp_toolset that referenced it in
				// one apply; the API rejects it unless the servers are cleared.
				Config: tacc.ProviderConfig(t) + configWithCustomTool(name),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("anthropic_beta_agent.test", "tools.0.custom.name", "get_weather"),
					resource.TestCheckNoResourceAttr("anthropic_beta_agent.test", "mcp_servers.0"),
				),
			},
			{
				Config: tacc.ProviderConfig(t) + configWithCustomTool(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// Removing one metadata key, the whole metadata argument, or an optional
// string from config must clear it on the API. The update endpoint keeps
// whatever a request leaves out, so the provider has to send each null itself.
// State straight after an update cannot show that it did: it holds the planned
// values, not the response. So each update is followed by a step that plans
// the same config again: its refresh reads the agent back from the API, where
// anything the server kept would be a change to plan, and the same checks then
// run on what was read.
func TestAccAgent_clearMetadataAndScalars(t *testing.T) {
	name := "tf-acc-" + acctest.RandString(8)
	const addr = "anthropic_beta_agent.test"

	twoKeys := configWithOptionals(name, `
  description         = "Summarizes incident reports."
  system              = "You are a careful summarizer."
  metadata            = { a = "1", b = "2" }`)
	oneKey := configWithOptionals(name, `
  description         = "Summarizes incident reports."
  system              = "You are a careful summarizer."
  metadata            = { a = "1" }`)
	bare := configWithOptionals(name, "")

	oneKeyLeft := resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr(addr, "metadata.%", "1"),
		resource.TestCheckResourceAttr(addr, "metadata.a", "1"),
		resource.TestCheckNoResourceAttr(addr, "metadata.b"),
		resource.TestCheckResourceAttr(addr, "description", "Summarizes incident reports."),
		resource.TestCheckResourceAttr(addr, "system", "You are a careful summarizer."),
	)
	cleared := resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckNoResourceAttr(addr, "metadata.%"),
		resource.TestCheckNoResourceAttr(addr, "description"),
		resource.TestCheckNoResourceAttr(addr, "system"),
	)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + twoKeys,
				Check:  resource.TestCheckResourceAttr(addr, "metadata.%", "2"),
			},
			{
				// Drop one key: it alone goes, its sibling and the strings stay.
				Config: tacc.ProviderConfig(t) + oneKey,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate),
					},
				},
				Check: oneKeyLeft,
			},
			{
				// Read back from the API: nothing to plan, and the same state.
				Config: tacc.ProviderConfig(t) + oneKey,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: oneKeyLeft,
			},
			{
				// Drop the metadata argument and both strings.
				Config: tacc.ProviderConfig(t) + bare,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate),
					},
				},
				Check: cleared,
			},
			{
				Config: tacc.ProviderConfig(t) + bare,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: cleared,
			},
		},
	})
}

// An existing agent must be importable by ID with state matching config.
func TestAccAgent_import(t *testing.T) {
	name := "tf-acc-" + acctest.RandString(8)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: tacc.ProviderConfig(t) + configBasic(name)},
			{
				Config:            tacc.ProviderConfig(t) + configBasic(name),
				ResourceName:      "anthropic_beta_agent.test",
				ImportState:       true,
				ImportStateVerify: true,
				// The concurrency token increments on the server between the
				// create and this fresh read; it is not user-visible config.
				// deletion_protection is the provider's own setting, which an
				// import starts at its default whatever the configuration says.
				ImportStateVerifyIgnore: []string{"version", "updated_at", "deletion_protection"},
			},
		},
	})
}

// A coordinator's roster is rewritten by the server (a `self` entry and bare
// ids resolve to concrete `{type: agent, id, version}` references, `self`
// re-pinned to the version each update mints); the plan must still be a no-op
// after apply, and dropping the block must clear it (multiagent is optional,
// null clears server-side).
func TestAccAgent_multiagent(t *testing.T) {
	name := "tf-acc-" + acctest.RandString(8)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.PreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + configCoordinator(name),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("anthropic_beta_agent.coordinator", "multiagent.coordinator.agents.#", "2"),
					resource.TestCheckResourceAttrPair("anthropic_beta_agent.coordinator", "multiagent.coordinator.agents.0.agent.id", "anthropic_beta_agent.worker", "id"),
				),
			},
			{
				Config: tacc.ProviderConfig(t) + configCoordinator(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// Removing the block clears the topology in place.
				Config: tacc.ProviderConfig(t) + configCoordinatorWithoutRoster(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_beta_agent.coordinator", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.TestCheckNoResourceAttr("anthropic_beta_agent.coordinator", "multiagent.coordinator.agents.#"),
			},
			{
				Config: tacc.ProviderConfig(t) + configCoordinatorWithoutRoster(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// An agent is protected unless its configuration says otherwise: a plan to
// destroy it fails and the agent stays. Turning protection off on its own
// updates the agent in place and writes nothing to it, so it makes no new
// version. After that the harness can destroy the agent.
func TestAccAgent_deletionProtection(t *testing.T) {
	name := "tf-acc-protected-" + acctest.RandString(8)
	const addr = "anthropic_beta_agent.test"
	// A refusal at apply has the same summary, so the pattern also matches how
	// the refusal of a plan begins.
	refused := regexp.MustCompile(`Agent is protected from deletion[\s\S]+This\s+plan\s+destroys\s+the\s+agent`)
	config := func(protection string) string {
		return tacc.ProviderConfig(t) + `
resource "anthropic_beta_agent" "test" {
  name  = "` + name + `"
  model = { id = "claude-sonnet-5" }
  ` + protection + `
}
`
	}
	var agentID, version, updatedAt string
	// The harness cannot destroy an agent that is still protected, so a step
	// that fails before protection is turned off would leave it behind.
	t.Cleanup(func() {
		if agentID != "" {
			client := anthropic.NewClient()
			_, _ = client.Beta.Agents.Archive(context.Background(), agentID, anthropic.BetaAgentArchiveParams{})
		}
	})

	// Protection is off, and the agent is otherwise as it was.
	unprotected := resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr(addr, "deletion_protection", "false"),
		resource.TestCheckResourceAttrPtr(addr, "id", &agentID),
		resource.TestCheckResourceAttrPtr(addr, "version", &version),
		resource.TestCheckResourceAttrPtr(addr, "updated_at", &updatedAt),
	)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			// The cleanup above has only the ANTHROPIC_* variables to go by.
			if os.Getenv("TF_ACC_PROVIDER_SETTINGS") != "" {
				t.Skip("this test needs TF_ACC_PROVIDER_SETTINGS unset: after a failed step it removes the protected agent with the " +
					"credentials in the ANTHROPIC_* variables, which may not reach an agent created under those settings")
			}
			tacc.PreCheck(t)
		},
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "deletion_protection", "true"),
					resource.TestCheckResourceAttrWith(addr, "id", func(v string) error {
						agentID = v
						return nil
					}),
				),
			},
			{
				Config:      config(""),
				Destroy:     true,
				ExpectError: refused,
			},
			{
				// The plan starts by reading the agent from the API, and would
				// create an agent that is archived.
				Config: config(""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPtr(addr, "id", &agentID),
					resource.TestCheckResourceAttrWith(addr, "version", func(v string) error {
						version = v
						return nil
					}),
					resource.TestCheckResourceAttrWith(addr, "updated_at", func(v string) error {
						updatedAt = v
						return nil
					}),
				),
			},
			{
				Config: config("deletion_protection = false"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate),
					},
				},
				Check: unprotected,
			},
			{
				// Read back from the API, where a write would show.
				Config: config("deletion_protection = false"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: unprotected,
			},
		},
	})
}

func configBasic(name string) string {
	return fmt.Sprintf(`
resource "anthropic_beta_agent" "test" {
  name                = %q
  model               = { id = "claude-sonnet-5" }
  deletion_protection = false
}
`, name)
}

func configWithAgentToolset(name string) string {
	return fmt.Sprintf(`
resource "anthropic_beta_agent" "test" {
  name                = %q
  model               = { id = "claude-sonnet-5" }
  deletion_protection = false
  tools = [{
    agent_toolset_20260401 = {
      default_config = { enabled = true, permission_policy = { always_allow = {} } }
      # Per-tool overrides are a union keyed by tool: choosing the arm fixes
      # the wire discriminator(s), so nothing but the settings is written.
      configs = [
        { bash = { permission_policy = { always_ask = {} } } },
        { web_fetch = { allowed_domains = ["docs.anthropic.com"] } },
      ]
    }
  }]
}
`, name)
}

func configWithCustomTool(name string) string {
	return fmt.Sprintf(`
resource "anthropic_beta_agent" "test" {
  name                = %q
  model               = { id = "claude-sonnet-5" }
  deletion_protection = false
  tools = [{
    custom = {
      name         = "get_weather"
      description  = "Look up the weather for a city."
      input_schema = jsonencode({ type = "object", properties = { city = { type = "string" } } })
    }
  }]
}
`, name)
}

// configWithCustomToolPolicy is configWithCustomTool plus a permission policy.
func configWithCustomToolPolicy(name, policy string) string {
	return fmt.Sprintf(`
		resource "anthropic_beta_agent" "test" {
		  name                = %q
		  model               = { id = "claude-sonnet-5" }
		  deletion_protection = false
		  tools = [{
		    custom = {
		      name              = "get_weather"
		      description       = "Look up the weather for a city."
		      input_schema      = jsonencode({ type = "object", properties = { city = { type = "string" } } })
		      permission_policy = %s
		    }
		  }]
		}
	`, name, policy)
}

// configWithToolsets has both kinds of toolset, each with a `default_config` and
// a tool in `configs`. Both of those have the toolset's policy. An empty policy
// is left out.
func configWithToolsets(name, builtInPolicy, mcpPolicy string) string {
	line := func(policy string) string {
		if policy == "" {
			return ""
		}
		return ", permission_policy = " + policy
	}
	return fmt.Sprintf(`
resource "anthropic_beta_agent" "test" {
  name                = %[1]q
  model               = { id = "claude-sonnet-5" }
  deletion_protection = false
  mcp_servers         = [{ url = { name = "docs", url = "https://example-server.modelcontextprotocol.io/sse" } }]
  tools = [
    {
      agent_toolset_20260401 = {
        default_config = { enabled = true%[2]s }
        configs        = [{ bash = { enabled = true%[2]s } }]
      }
    },
    {
      mcp_toolset = {
        mcp_server_name = "docs"
        default_config  = { enabled = true%[3]s }
        configs         = [{ name = "search", enabled = true%[3]s }]
      }
    },
  ]
}
`, name, line(builtInPolicy), line(mcpPolicy))
}

// configWithBareToolsets is configWithToolsets without any `default_config` or
// `configs`.
func configWithBareToolsets(name string) string {
	return fmt.Sprintf(`
resource "anthropic_beta_agent" "test" {
  name                = %q
  model               = { id = "claude-sonnet-5" }
  deletion_protection = false
  mcp_servers         = [{ url = { name = "docs", url = "https://example-server.modelcontextprotocol.io/sse" } }]
  tools               = [{ agent_toolset_20260401 = {} }, { mcp_toolset = { mcp_server_name = "docs" } }]
}
`, name)
}

var (
	firstTool = tfjsonpath.New("tools").AtSliceIndex(0)
	// The toolsets of configWithToolsets.
	builtInToolset = firstTool.AtMapKey("agent_toolset_20260401")
	mcpToolset     = tfjsonpath.New("tools").AtSliceIndex(1).AtMapKey("mcp_toolset")
)

// toolsetPolicies checks, with expectPolicy or planPolicy, all four policies of
// configWithToolsets.
func toolsetPolicies[C any](check func(tfjsonpath.Path, string) C, builtInArm, mcpArm string) []C {
	return append(defaultConfigPolicies(check, builtInArm, mcpArm), listedToolPolicies(check, builtInArm, mcpArm)...)
}

// defaultConfigPolicies checks the two in `default_config`.
func defaultConfigPolicies[C any](check func(tfjsonpath.Path, string) C, builtInArm, mcpArm string) []C {
	return []C{check(builtInToolset.AtMapKey("default_config"), builtInArm), check(mcpToolset.AtMapKey("default_config"), mcpArm)}
}

// listedToolPolicies checks the two in `configs`.
func listedToolPolicies[C any](check func(tfjsonpath.Path, string) C, builtInArm, mcpArm string) []C {
	return []C{check(builtInToolset.AtMapKey("configs").AtSliceIndex(0).AtMapKey("bash"), builtInArm), check(mcpToolset.AtMapKey("configs").AtSliceIndex(0), mcpArm)}
}

// chosen is a `permission_policy` that has chosen arm and no other.
func chosen(arm string) knownvalue.Check {
	arms := map[string]knownvalue.Check{
		"always_allow": knownvalue.Null(),
		"always_ask":   knownvalue.Null(),
		"auto":         knownvalue.Null(),
	}
	arms[arm] = knownvalue.ObjectExact(nil)
	return knownvalue.ObjectExact(arms)
}

// expectPolicy checks that the `permission_policy` under holder has chosen arm.
func expectPolicy(holder tfjsonpath.Path, arm string) statecheck.StateCheck {
	return statecheck.ExpectKnownValue("anthropic_beta_agent.test", holder.AtMapKey("permission_policy"), chosen(arm))
}

// planPolicy is expectPolicy for a plan, which has to know the policy.
func planPolicy(holder tfjsonpath.Path, arm string) plancheck.PlanCheck {
	return plancheck.ExpectKnownValue("anthropic_beta_agent.test", holder.AtMapKey("permission_policy"), chosen(arm))
}

func configWithMCPServer(name string) string {
	return fmt.Sprintf(`
resource "anthropic_beta_agent" "test" {
  name                = %q
  model               = { id = "claude-sonnet-5" }
  deletion_protection = false
  mcp_servers = [{
    url = {
      name = "docs"
      url  = "https://example-server.modelcontextprotocol.io/sse"
    }
  }]
  tools = [{ mcp_toolset = { mcp_server_name = "docs" } }]
}
`, name)
}

// configWithOptionals is configBasic plus the given optional arguments.
func configWithOptionals(name, optionals string) string {
	return fmt.Sprintf(`
resource "anthropic_beta_agent" "test" {
  name                = %q
  model               = { id = "claude-sonnet-5" }
  deletion_protection = false%s
}
`, name, optionals)
}

func configCoordinator(name string) string {
	return fmt.Sprintf(`
resource "anthropic_beta_agent" "worker" {
  name                = "%[1]s-worker"
  model               = { id = "claude-sonnet-5" }
  deletion_protection = false
}

resource "anthropic_beta_agent" "coordinator" {
  name                = %[1]q
  model               = { id = "claude-sonnet-5" }
  deletion_protection = false
  multiagent = {
    coordinator = {
      agents = [
        { agent = { id = anthropic_beta_agent.worker.id, version = anthropic_beta_agent.worker.version } },
        { self = {} },
      ]
    }
  }
}
`, name)
}

func configCoordinatorWithoutRoster(name string) string {
	return fmt.Sprintf(`
resource "anthropic_beta_agent" "worker" {
  name                = "%[1]s-worker"
  model               = { id = "claude-sonnet-5" }
  deletion_protection = false
}

resource "anthropic_beta_agent" "coordinator" {
  name                = %[1]q
  model               = { id = "claude-sonnet-5" }
  deletion_protection = false
}
`, name)
}
