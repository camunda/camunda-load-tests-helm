// Copyright 2026 Camunda Services GmbH
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/helm"
	"github.com/gruntwork-io/terratest/modules/k8s"
	"github.com/gruntwork-io/terratest/modules/random"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
)

const (
	loadTestConfigFile = "load-test-config.yaml"
	loadTestConfigPath = "/usr/local/camunda/config/load-test-config.yaml"
)

func renderTemplate(t *testing.T, values map[string]string, template string) string {
	output, err := renderTemplateE(t, values, template)
	require.NoError(t, err)
	return output
}

func renderTemplateE(t *testing.T, values map[string]string, template string) (string, error) {
	chartPath, err := filepath.Abs("../")
	require.NoError(t, err)

	options := &helm.Options{
		KubectlOptions: k8s.NewKubectlOptions("", "", "load-test-"+strings.ToLower(random.UniqueId())),
		SetValues:      values,
	}
	return helm.RenderTemplateE(t, options, chartPath, "load-test", []string{template})
}

// renderLoadTestConfig renders the load-test-config ConfigMap and parses the YAML it carries,
// which is what the load tester reads through SPRING_CONFIG_ADDITIONALLOCATION.
func renderLoadTestConfig(t *testing.T, values map[string]string) map[string]interface{} {
	output := renderTemplate(t, values, "templates/load-test-config.yaml")

	var configMap corev1.ConfigMap
	helm.UnmarshalK8SYaml(t, output, &configMap)
	require.Contains(t, configMap.Data, loadTestConfigFile)

	var config map[string]interface{}
	helm.UnmarshalK8SYaml(t, configMap.Data[loadTestConfigFile], &config)
	return config
}

func renderStarter(t *testing.T, values map[string]string) appsv1.Deployment {
	output := renderTemplate(t, values, "templates/starter.yaml")

	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, output, &deployment)
	return deployment
}

func hasLoadTestConfigWiring(pod corev1.PodSpec) (env bool, mount bool, volume bool) {
	container := pod.Containers[0]
	for _, e := range container.Env {
		if e.Name == "SPRING_CONFIG_ADDITIONALLOCATION" && e.Value == loadTestConfigPath {
			env = true
		}
	}
	for _, m := range container.VolumeMounts {
		if m.Name == "load-test-config" && m.MountPath == loadTestConfigPath && m.SubPath == loadTestConfigFile {
			mount = true
		}
	}
	for _, v := range pod.Volumes {
		if v.Name == "load-test-config" && v.ConfigMap != nil && v.ConfigMap.Name == "load-test-config" {
			volume = true
		}
	}
	return env, mount, volume
}

func TestExtraResourcesAreWrittenToLoadTestConfig(t *testing.T) {
	config := renderLoadTestConfig(t, map[string]string{
		"starter.extraResources[0]": "bpmn/extra.bpmn",
		"starter.extraResources[1]": "bpmn/extra.dmn",
	})

	starter := config["load-tester"].(map[string]interface{})["starter"].(map[string]interface{})
	assert.Equal(t, []interface{}{"bpmn/extra.bpmn", "bpmn/extra.dmn"}, starter["extra-bpmn-models"])
}

func TestExtraResourcesPathWithCommaStaysOneEntry(t *testing.T) {
	// A delimited env var could not express this path, a YAML list can.
	config := renderLoadTestConfig(t, map[string]string{
		"starter.extraResources[0]": `bpmn/a\,b.bpmn`,
		"starter.extraResources[1]": "bpmn/extra.dmn",
	})

	starter := config["load-tester"].(map[string]interface{})["starter"].(map[string]interface{})
	assert.Equal(t, []interface{}{"bpmn/a,b.bpmn", "bpmn/extra.dmn"}, starter["extra-bpmn-models"])
}

func TestExtraResourcesKeepExtraConfig(t *testing.T) {
	config := renderLoadTestConfig(t, map[string]string{
		"global.extraConfig.app.monitorDataAvailability":       "false",
		"global.extraConfig.load-tester.starter.process-id":    "foo",
		"starter.extraResources[0]":                            "bpmn/extra.bpmn",
		"global.extraConfig.load-tester.starter.bpmn-xml-path": "bpmn/real.bpmn",
	})

	assert.Equal(t, false, config["app"].(map[string]interface{})["monitorDataAvailability"])
	starter := config["load-tester"].(map[string]interface{})["starter"].(map[string]interface{})
	assert.Equal(t, "foo", starter["process-id"])
	assert.Equal(t, "bpmn/real.bpmn", starter["bpmn-xml-path"])
	assert.Equal(t, []interface{}{"bpmn/extra.bpmn"}, starter["extra-bpmn-models"])
}

func TestExtraResourcesDoNotChangeExtraConfigValues(t *testing.T) {
	// Without extra resources the ConfigMap carries exactly what global.extraConfig holds.
	config := renderLoadTestConfig(t, map[string]string{
		"global.extraConfig.app.monitorDataAvailability": "true",
	})

	assert.Equal(t, map[string]interface{}{
		"app": map[string]interface{}{"monitorDataAvailability": true},
	}, config)
}

func TestNoLoadTestConfigByDefault(t *testing.T) {
	_, err := renderTemplateE(t, map[string]string{}, "templates/load-test-config.yaml")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "could not find template")

	env, mount, volume := hasLoadTestConfigWiring(renderStarter(t, map[string]string{}).Spec.Template.Spec)
	assert.False(t, env, "SPRING_CONFIG_ADDITIONALLOCATION should not be set by default")
	assert.False(t, mount, "the load-test-config file should not be mounted by default")
	assert.False(t, volume, "the load-test-config volume should not exist by default")
}

func TestStarterLoadsLoadTestConfigForExtraResources(t *testing.T) {
	deployment := renderStarter(t, map[string]string{
		"starter.extraResources[0]": "bpmn/extra.bpmn",
		"starter.extraResources[1]": "bpmn/extra.dmn",
	})

	env, mount, volume := hasLoadTestConfigWiring(deployment.Spec.Template.Spec)
	assert.True(t, env, "SPRING_CONFIG_ADDITIONALLOCATION should point at the load-test-config file")
	assert.True(t, mount, "the load-test-config file should be mounted into the starter")
	assert.True(t, volume, "the load-test-config volume should exist")

	for _, e := range deployment.Spec.Template.Spec.Containers[0].Env {
		assert.False(t, strings.HasPrefix(e.Name, "LOAD_TESTER_STARTER_EXTRA_BPMN_MODELS"),
			"extra resources should not be passed as env var, found %s", e.Name)
	}
}

func TestWorkersDoNotLoadLoadTestConfigForExtraResourcesOnly(t *testing.T) {
	deployments := renderWorkerDeployments(t, &helm.Options{
		SetValues: map[string]string{"starter.extraResources[0]": "bpmn/extra.bpmn"},
	})
	require.NotEmpty(t, deployments)

	for name, deployment := range deployments {
		env, mount, volume := hasLoadTestConfigWiring(deployment.Spec.Template.Spec)
		assert.False(t, env || mount || volume, "worker %s should not load the starter's resources", name)
	}
}
