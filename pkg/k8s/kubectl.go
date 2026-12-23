package k8s

import (
	"os"
	"os/exec"
	"time"

	"charm.land/log/v2"
)

// Target is the namespace of an environment. With an empty Context, kubectl
// uses the current one.
type Target struct {
	Context, Namespace string
}

func (t Target) args(verb ...string) []string {
	args := append(verb, "--namespace", t.Namespace)
	if t.Context != "" {
		args = append(args, "--context", t.Context)
	}
	return args
}

// RestartArgs restarts one Deployment, or all of them when name is empty.
func RestartArgs(t Target, name string) []string {
	args := t.args("rollout", "restart", "deployment")
	if name != "" {
		args = append(args, name)
	}
	return args
}

// LogsArgs prints the logs of one pod of a Deployment. kubectl selects the pod.
func LogsArgs(t Target, name string, since time.Duration) []string {
	return t.args("logs", "deployment/"+name, "--all-containers", "--since", since.String())
}

// Kubectl runs kubectl with the terminal of the caller.
func Kubectl(args []string) error {
	log.Info("Kubectl command", "cmd", append([]string{"kubectl"}, args...))
	cmd := exec.Command("kubectl", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
