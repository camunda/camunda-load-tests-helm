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
)

func TestSpringBootEnvVarsStarter(t *testing.T) {
	// Verify that Spring Boot env vars are correctly set alongside old HOCON vars
	chartPath, err := filepath.Abs("../")
	require.NoError(t, err)

	options := &helm.Options{
		KubectlOptions: k8s.NewKubectlOptions("", "", "load-test-"+strings.ToLower(random.UniqueId())),
		SetValues: map[string]string{
			"starter.rate":      "200",
			"starter.processId": "my-process",
		},
	}

	output := helm.RenderTemplate(t, options, chartPath, "load-test", []string{"templates/starter.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, output, &deployment)

	envVars := make(map[string]string)
	for _, env := range deployment.Spec.Template.Spec.Containers[0].Env {
		envVars[env.Name] = env.Value
	}

	// Spring Boot env vars
	assert.Equal(t, "200", envVars["LOAD_TESTER_STARTER_RATE"])
	assert.Equal(t, "my-process", envVars["LOAD_TESTER_STARTER_PROCESS_ID"])
	_, durationLimitSet := envVars["LOAD_TESTER_STARTER_DURATION_LIMIT"]
	assert.False(t, durationLimitSet, "LOAD_TESTER_STARTER_DURATION_LIMIT should not be set by default")
	assert.Equal(t, "true", envVars["CAMUNDA_CLIENT_PREFER_REST_OVER_GRPC"])
	assert.Equal(t, "false", envVars["LOAD_TESTER_PERFORM_READ_BENCHMARKS"])
	assert.Equal(t, "http://camunda-gateway:26500", envVars["CAMUNDA_CLIENT_GRPC_ADDRESS"])
	assert.Equal(t, "http://camunda-gateway:8080", envVars["CAMUNDA_CLIENT_REST_ADDRESS"])
}

func TestSpringBootEnvVarsStarterRateDuration(t *testing.T) {
	// Verify that rateDuration is correctly set in both HOCON and Spring Boot env vars
	chartPath, err := filepath.Abs("../")
	require.NoError(t, err)

	options := &helm.Options{
		KubectlOptions: k8s.NewKubectlOptions("", "", "load-test-"+strings.ToLower(random.UniqueId())),
		SetValues: map[string]string{
			"starter.rate":         "10",
			"starter.rateDuration": "1m",
		},
	}

	output := helm.RenderTemplate(t, options, chartPath, "load-test", []string{"templates/starter.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, output, &deployment)

	envVars := make(map[string]string)
	for _, env := range deployment.Spec.Template.Spec.Containers[0].Env {
		envVars[env.Name] = env.Value
	}

	// Spring Boot env var
	assert.Equal(t, "1m", envVars["LOAD_TESTER_STARTER_RATE_DURATION"])
}

func TestSpringBootEnvVarsStarterRateDurationNotSetByDefault(t *testing.T) {
	// Verify that rateDuration is NOT set when not configured (app default is used)
	chartPath, err := filepath.Abs("../")
	require.NoError(t, err)

	options := &helm.Options{
		KubectlOptions: k8s.NewKubectlOptions("", "", "load-test-"+strings.ToLower(random.UniqueId())),
	}

	output := helm.RenderTemplate(t, options, chartPath, "load-test", []string{"templates/starter.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, output, &deployment)

	envVars := make(map[string]string)
	for _, env := range deployment.Spec.Template.Spec.Containers[0].Env {
		envVars[env.Name] = env.Value
	}

	// Should NOT be present when not configured
	_, exists := envVars["LOAD_TESTER_STARTER_RATE_DURATION"]
	assert.False(t, exists, "LOAD_TESTER_STARTER_RATE_DURATION should not be set by default")
}

func TestSpringBootEnvVarsStarterDurationLimit(t *testing.T) {
	// Verify that durationLimit is correctly set in both HOCON and Spring Boot env vars
	chartPath, err := filepath.Abs("../")
	require.NoError(t, err)

	options := &helm.Options{
		KubectlOptions: k8s.NewKubectlOptions("", "", "load-test-"+strings.ToLower(random.UniqueId())),
		SetValues: map[string]string{
			"starter.rate":          "10",
			"starter.durationLimit": "300",
		},
	}

	output := helm.RenderTemplate(t, options, chartPath, "load-test", []string{"templates/starter.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, output, &deployment)

	envVars := make(map[string]string)
	for _, env := range deployment.Spec.Template.Spec.Containers[0].Env {
		envVars[env.Name] = env.Value
	}

	// Spring Boot env var
	assert.Equal(t, "300", envVars["LOAD_TESTER_STARTER_DURATION_LIMIT"])
}

func TestSpringBootEnvVarsStarterDurationLimitNotSetByDefault(t *testing.T) {
	// Verify that durationLimit is NOT set when not configured (app default is used)
	chartPath, err := filepath.Abs("../")
	require.NoError(t, err)

	options := &helm.Options{
		KubectlOptions: k8s.NewKubectlOptions("", "", "load-test-"+strings.ToLower(random.UniqueId())),
	}

	output := helm.RenderTemplate(t, options, chartPath, "load-test", []string{"templates/starter.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, output, &deployment)

	envVars := make(map[string]string)
	for _, env := range deployment.Spec.Template.Spec.Containers[0].Env {
		envVars[env.Name] = env.Value
	}

	// Should NOT be present when not configured
	_, exists := envVars["LOAD_TESTER_STARTER_DURATION_LIMIT"]
	assert.False(t, exists, "LOAD_TESTER_STARTER_DURATION_LIMIT should not be set by default")
}

func TestSpringBootEnvVarsStarterExtraResources(t *testing.T) {
	// Verify that the extra resources are passed as ONE comma-separated variable. The starter
	// cannot bind indexed variables (LOAD_TESTER_STARTER_EXTRA_BPMN_MODELS_0_), a gap in the
	// indices would silently drop every resource after it.
	chartPath, err := filepath.Abs("../")
	require.NoError(t, err)

	options := &helm.Options{
		KubectlOptions: k8s.NewKubectlOptions("", "", "load-test-"+strings.ToLower(random.UniqueId())),
		SetValues: map[string]string{
			"starter.extraResources": "{bpmn/refundingProcess.bpmn,bpmn/determineFraudRatingConfidence.dmn}",
		},
	}

	output := helm.RenderTemplate(t, options, chartPath, "load-test", []string{"templates/starter.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, output, &deployment)

	envVars := make(map[string]string)
	for _, env := range deployment.Spec.Template.Spec.Containers[0].Env {
		envVars[env.Name] = env.Value
	}

	assert.Equal(t,
		"bpmn/refundingProcess.bpmn,bpmn/determineFraudRatingConfidence.dmn",
		envVars["LOAD_TESTER_STARTER_EXTRA_BPMN_MODELS"])
	for name := range envVars {
		assert.False(t, strings.HasPrefix(name, "LOAD_TESTER_STARTER_EXTRA_BPMN_MODELS_"),
			"indexed variable %s should not be set", name)
	}
}

func TestSpringBootEnvVarsStarterExtraResourcesNotSetByDefault(t *testing.T) {
	// Verify that the variable is NOT set when no extra resources are configured
	chartPath, err := filepath.Abs("../")
	require.NoError(t, err)

	options := &helm.Options{
		KubectlOptions: k8s.NewKubectlOptions("", "", "load-test-"+strings.ToLower(random.UniqueId())),
	}

	output := helm.RenderTemplate(t, options, chartPath, "load-test", []string{"templates/starter.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, output, &deployment)

	envVars := make(map[string]string)
	for _, env := range deployment.Spec.Template.Spec.Containers[0].Env {
		envVars[env.Name] = env.Value
	}

	_, exists := envVars["LOAD_TESTER_STARTER_EXTRA_BPMN_MODELS"]
	assert.False(t, exists, "LOAD_TESTER_STARTER_EXTRA_BPMN_MODELS should not be set by default")
}

func TestSpringBootEnvVarsWorker(t *testing.T) {
	// Verify that Spring Boot env vars are correctly set for workers
	chartPath, err := filepath.Abs("../")
	require.NoError(t, err)

	options := &helm.Options{
		KubectlOptions: k8s.NewKubectlOptions("", "", "load-test-"+strings.ToLower(random.UniqueId())),
		SetValues: map[string]string{
			"workers.myWorker.replicas":        "1",
			"workers.myWorker.capacity":        "50",
			"workers.myWorker.threads":         "5",
			"workers.myWorker.jobType":         "my-job",
			"workers.myWorker.completionDelay": "200ms",
		},
	}

	output := helm.RenderTemplate(t, options, chartPath, "load-test", []string{"templates/workers.yaml"})

	// Split output to find the myWorker deployment (there may be multiple)
	docs := strings.Split(output, "---")
	var myWorkerOutput string
	for _, doc := range docs {
		if strings.Contains(doc, "name: myWorker") {
			myWorkerOutput = doc
			break
		}
	}
	require.NotEmpty(t, myWorkerOutput, "myWorker deployment not found")

	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, myWorkerOutput, &deployment)

	envVars := make(map[string]string)
	for _, env := range deployment.Spec.Template.Spec.Containers[0].Env {
		envVars[env.Name] = env.Value
	}

	// Spring Boot env vars
	assert.Equal(t, "50", envVars["LOAD_TESTER_WORKER_CAPACITY"])
	assert.Equal(t, "5", envVars["LOAD_TESTER_WORKER_THREADS"])
	assert.Equal(t, "my-job", envVars["LOAD_TESTER_WORKER_JOB_TYPE"])
	assert.Equal(t, "200ms", envVars["LOAD_TESTER_WORKER_COMPLETION_DELAY"])
	assert.Equal(t, "myWorker", envVars["LOAD_TESTER_WORKER_WORKER_NAME"])
	assert.Equal(t, "http://camunda-gateway:26500", envVars["CAMUNDA_CLIENT_GRPC_ADDRESS"])

	// performReadBenchmarks defaults to false
	assert.Equal(t, "false", envVars["LOAD_TESTER_PERFORM_READ_BENCHMARKS"])
}

func TestSpringBootPerformReadBenchmarks(t *testing.T) {
	// Verify that performReadBenchmarks maps to both HOCON and Spring Boot env vars
	chartPath, err := filepath.Abs("../")
	require.NoError(t, err)

	options := &helm.Options{
		KubectlOptions: k8s.NewKubectlOptions("", "", "load-test-"+strings.ToLower(random.UniqueId())),
		SetValues: map[string]string{
			"global.performReadBenchmarks": "true",
		},
	}

	// Test starter
	starterOutput := helm.RenderTemplate(t, options, chartPath, "load-test", []string{"templates/starter.yaml"})
	var starterDeployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, starterOutput, &starterDeployment)

	starterEnv := make(map[string]string)
	for _, env := range starterDeployment.Spec.Template.Spec.Containers[0].Env {
		starterEnv[env.Name] = env.Value
	}

	assert.Equal(t, "true", starterEnv["LOAD_TESTER_PERFORM_READ_BENCHMARKS"])

	// Test worker
	workerOutput := helm.RenderTemplate(t, options, chartPath, "load-test", []string{"templates/workers.yaml"})
	docs := strings.Split(workerOutput, "---")
	var workerDoc string
	for _, doc := range docs {
		if strings.Contains(doc, "kind: Deployment") {
			workerDoc = doc
			break
		}
	}
	require.NotEmpty(t, workerDoc)

	var workerDeployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, workerDoc, &workerDeployment)

	workerEnv := make(map[string]string)
	for _, env := range workerDeployment.Spec.Template.Spec.Containers[0].Env {
		workerEnv[env.Name] = env.Value
	}

	assert.Equal(t, "true", workerEnv["LOAD_TESTER_PERFORM_READ_BENCHMARKS"])
}

func TestSpringBootEnvVarsSaaSMode(t *testing.T) {
	// Verify SaaS mode sets CAMUNDA_CLIENT_MODE and CAMUNDA_CLIENT_AUTH_METHOD
	chartPath, err := filepath.Abs("../")
	require.NoError(t, err)

	options := &helm.Options{
		KubectlOptions: k8s.NewKubectlOptions("", "", "load-test-"+strings.ToLower(random.UniqueId())),
		SetValues: map[string]string{
			"oidc.enabled":                    "true",
			"oidc.credentials.existingSecret": "my-secret",
		},
	}

	// Test starter
	starterOutput := helm.RenderTemplate(t, options, chartPath, "load-test", []string{"templates/starter.yaml"})
	var starterDeployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, starterOutput, &starterDeployment)

	starterEnv := make(map[string]string)
	for _, env := range starterDeployment.Spec.Template.Spec.Containers[0].Env {
		starterEnv[env.Name] = env.Value
	}

	assert.Equal(t, "saas", starterEnv["CAMUNDA_CLIENT_MODE"])
	assert.Equal(t, "oidc", starterEnv["CAMUNDA_CLIENT_AUTH_METHOD"])
	assert.Empty(t, starterEnv["CAMUNDA_CLIENT_GRPC_ADDRESS"], "Should not set GRPC address in SaaS mode")
	assert.Empty(t, starterEnv["CAMUNDA_CLIENT_REST_ADDRESS"], "Should not set REST address in SaaS mode")

	// Test worker
	workerOutput := helm.RenderTemplate(t, options, chartPath, "load-test", []string{"templates/workers.yaml"})

	docs := strings.Split(workerOutput, "---")
	var workerDoc string
	for _, doc := range docs {
		if strings.Contains(doc, "kind: Deployment") {
			workerDoc = doc
			break
		}
	}
	require.NotEmpty(t, workerDoc)

	var workerDeployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, workerDoc, &workerDeployment)

	workerEnv := make(map[string]string)
	for _, env := range workerDeployment.Spec.Template.Spec.Containers[0].Env {
		workerEnv[env.Name] = env.Value
	}

	assert.Equal(t, "saas", workerEnv["CAMUNDA_CLIENT_MODE"])
	assert.Equal(t, "oidc", workerEnv["CAMUNDA_CLIENT_AUTH_METHOD"])
}

func TestStarterProbesEnabledByDefault(t *testing.T) {
	chartPath, err := filepath.Abs("../")
	require.NoError(t, err)

	options := &helm.Options{
		KubectlOptions: k8s.NewKubectlOptions("", "", "load-test-"+strings.ToLower(random.UniqueId())),
	}

	output := helm.RenderTemplate(t, options, chartPath, "load-test", []string{"templates/starter.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, output, &deployment)

	container := deployment.Spec.Template.Spec.Containers[0]
	require.NotNil(t, container.StartupProbe)
	require.NotNil(t, container.LivenessProbe)
	require.NotNil(t, container.ReadinessProbe)
	assert.Equal(t, "/health/readiness", container.StartupProbe.HTTPGet.Path)
	assert.Equal(t, "/health/liveness", container.LivenessProbe.HTTPGet.Path)
	assert.Equal(t, "/health/readiness", container.ReadinessProbe.HTTPGet.Path)
}

func TestStarterProbesDisabled(t *testing.T) {
	chartPath, err := filepath.Abs("../")
	require.NoError(t, err)

	options := &helm.Options{
		SetValues: map[string]string{
			"starter.startupProbe.enabled":   "false",
			"starter.livenessProbe.enabled":  "false",
			"starter.readinessProbe.enabled": "false",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", "load-test-"+strings.ToLower(random.UniqueId())),
	}

	output := helm.RenderTemplate(t, options, chartPath, "load-test", []string{"templates/starter.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, output, &deployment)

	container := deployment.Spec.Template.Spec.Containers[0]
	assert.Nil(t, container.StartupProbe)
	assert.Nil(t, container.LivenessProbe)
	assert.Nil(t, container.ReadinessProbe)
}

func TestWorkerProbesEnabledByDefault(t *testing.T) {
	chartPath, err := filepath.Abs("../")
	require.NoError(t, err)

	options := &helm.Options{
		KubectlOptions: k8s.NewKubectlOptions("", "", "load-test-"+strings.ToLower(random.UniqueId())),
	}

	output := helm.RenderTemplate(t, options, chartPath, "load-test", []string{"templates/workers.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, output, &deployment)

	container := deployment.Spec.Template.Spec.Containers[0]
	require.NotNil(t, container.StartupProbe)
	require.NotNil(t, container.ReadinessProbe)
	assert.Equal(t, "/health/readiness", container.StartupProbe.HTTPGet.Path)
	assert.Equal(t, "/health/readiness", container.ReadinessProbe.HTTPGet.Path)
	assert.Nil(t, container.LivenessProbe)
}

func TestWorkerProbesDisabled(t *testing.T) {
	chartPath, err := filepath.Abs("../")
	require.NoError(t, err)

	options := &helm.Options{
		SetValues: map[string]string{
			"workers.worker.startupProbe.enabled":   "false",
			"workers.worker.readinessProbe.enabled": "false",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", "load-test-"+strings.ToLower(random.UniqueId())),
	}

	output := helm.RenderTemplate(t, options, chartPath, "load-test", []string{"templates/workers.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, output, &deployment)

	container := deployment.Spec.Template.Spec.Containers[0]
	assert.Nil(t, container.StartupProbe)
	assert.Nil(t, container.ReadinessProbe)
	assert.Nil(t, container.LivenessProbe)
}

func renderWorkerDeployments(t *testing.T, options *helm.Options) map[string]appsv1.Deployment {
	chartPath, err := filepath.Abs("../")
	require.NoError(t, err)

	options.KubectlOptions = k8s.NewKubectlOptions("", "", "load-test-"+strings.ToLower(random.UniqueId()))
	output := helm.RenderTemplate(t, options, chartPath, "load-test", []string{"templates/workers.yaml"})

	deployments := make(map[string]appsv1.Deployment)
	for _, document := range strings.Split(output, "\n---\n") {
		if !strings.Contains(document, "kind: Deployment") {
			continue
		}
		var deployment appsv1.Deployment
		helm.UnmarshalK8SYaml(t, document, &deployment)
		deployments[deployment.Name] = deployment
	}
	return deployments
}

func TestWorkerProbesEnabledByDefaultOnWorkersAddedByValues(t *testing.T) {
	// given a realistic benchmark setup that replaces the default worker by several named workers
	options := &helm.Options{
		ValuesFiles: []string{"../values-realistic-benchmark.yaml"},
	}

	// when
	deployments := renderWorkerDeployments(t, options)

	// then every worker has the default probes
	require.Contains(t, deployments, "customer-notification")
	require.NotContains(t, deployments, "worker")
	for name, deployment := range deployments {
		container := deployment.Spec.Template.Spec.Containers[0]
		require.NotNil(t, container.StartupProbe, name)
		require.NotNil(t, container.ReadinessProbe, name)
		assert.Equal(t, "/health/readiness", container.StartupProbe.HTTPGet.Path, name)
		assert.Equal(t, "/health/readiness", container.ReadinessProbe.HTTPGet.Path, name)
		assert.Equal(t, int32(30), container.StartupProbe.FailureThreshold, name)
		assert.Nil(t, container.LivenessProbe, name)
	}
}

func TestWorkerProbeOverrideKeepsOtherDefaults(t *testing.T) {
	// given one worker that changes a single key of the readiness probe
	options := &helm.Options{
		SetValues: map[string]string{
			"workers.otherWorker.jobType":                       "other-job",
			"workers.otherWorker.readinessProbe.periodSeconds":  "3",
			"workers.worker.readinessProbe.initialDelaySeconds": "20",
		},
	}

	// when
	deployments := renderWorkerDeployments(t, options)

	// then the changed key applies to that worker only and the other keys stay at the defaults
	other := deployments["otherWorker"].Spec.Template.Spec.Containers[0]
	require.NotNil(t, other.ReadinessProbe)
	assert.Equal(t, int32(3), other.ReadinessProbe.PeriodSeconds)
	assert.Equal(t, int32(10), other.ReadinessProbe.InitialDelaySeconds)
	assert.Equal(t, "/health/readiness", other.ReadinessProbe.HTTPGet.Path)

	defaultWorker := deployments["worker"].Spec.Template.Spec.Containers[0]
	require.NotNil(t, defaultWorker.ReadinessProbe)
	assert.Equal(t, int32(10), defaultWorker.ReadinessProbe.PeriodSeconds)
	assert.Equal(t, int32(20), defaultWorker.ReadinessProbe.InitialDelaySeconds)
}

func TestWorkerProbesDisabledOnOneWorkerOnly(t *testing.T) {
	// given a second worker that disables its probes
	options := &helm.Options{
		SetValues: map[string]string{
			"workers.otherWorker.jobType":                "other-job",
			"workers.otherWorker.startupProbe.enabled":   "false",
			"workers.otherWorker.readinessProbe.enabled": "false",
		},
	}

	// when
	deployments := renderWorkerDeployments(t, options)

	// then only that worker has no probes
	other := deployments["otherWorker"].Spec.Template.Spec.Containers[0]
	assert.Nil(t, other.StartupProbe)
	assert.Nil(t, other.ReadinessProbe)

	defaultWorker := deployments["worker"].Spec.Template.Spec.Containers[0]
	assert.NotNil(t, defaultWorker.StartupProbe)
	assert.NotNil(t, defaultWorker.ReadinessProbe)
}
