package werf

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

// secretsDir has one <env>.yaml for each environment.
const secretsDir = ".helm/secrets"
