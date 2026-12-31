package main

import (
	"context"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// startRun is any function that can start a red-team run with the given id.
// The server uses Kubernetes. The tests use a fake, so they need no cluster.
type startRun func(ctx context.Context, runID string) error

// startInKubernetes returns a startRun that creates a Job. It does the same as:
// kubectl create job --from=cronjob/runner
func startInKubernetes(client kubernetes.Interface, namespace string) startRun {
	return func(ctx context.Context, runID string) error {
		cronJob, err := client.BatchV1().CronJobs(namespace).Get(ctx, "runner", metav1.GetOptions{})
		if err != nil {
			return err
		}

		// Copy the template, then tell the runner which id to use.
		spec := cronJob.Spec.JobTemplate.Spec
		runner := &spec.Template.Spec.Containers[0]
		runner.Env = append(runner.Env, corev1.EnvVar{Name: "RUN_ID", Value: runID})

		job := &batchv1.Job{
			ObjectMeta: metav1.ObjectMeta{Name: "run-" + runID},
			Spec:       spec,
		}
		_, err = client.BatchV1().Jobs(namespace).Create(ctx, job, metav1.CreateOptions{})
		return err
	}
}
