package werf

// Commands lists the werf commands that ops can run.
var Commands = []string{
	"build",
	"converge",
	"dismiss",
	"export",
	"plan",
	"render",
}

var DefaultSecretKey = ".werf_secret_key"
var DefaultSecretValuesFile = ".helm/secret-values.yaml"

// secretsDir has one secret file for each environment, <env>.yaml. "ops
// secrets" and the check for the files of other environments use it.
const secretsDir = ".helm/secrets"
