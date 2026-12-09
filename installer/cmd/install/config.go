package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// CLI parameters

var (
	action          string
	authMethod      string
	aapArn          string
	endpoint        string
	regionId        string
	tokenPath       string
	idaasConfigPath string
	installDir      string
	caFilePath      string
)

func parseArgs() {
	args := os.Args[1:]
	i := 0
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		action = args[0]
		i = 1
	}

	for i < len(args) {
		arg := args[i]
		val := ""
		hasEq := false
		if idx := strings.Index(arg, "="); idx > 0 && strings.HasPrefix(arg, "--") {
			val = arg[idx+1:]
			arg = arg[:idx]
			hasEq = true
		}

		switch arg {
		case "--install":
			action = "--install"
			i++
		case "--uninstall":
			action = "--uninstall"
			i++
		case "--start":
			action = "--start"
			i++
		case "--stop":
			action = "--stop"
			i++
		case "--restart":
			action = "--restart"
			i++
		case "--status":
			action = "--status"
			i++
		case "--upgrade":
			action = "--upgrade"
			i++
		case "--help":
			action = "--help"
			i++
		case "--AuthMethod":
			if hasEq {
				authMethod = val
				i++
			} else {
				authMethod = nextArg(args, &i, "--AuthMethod")
			}
		case "--AapArn":
			if hasEq {
				aapArn = val
				i++
			} else {
				aapArn = nextArg(args, &i, "--AapArn")
			}
		case "--Endpoint":
			if hasEq {
				endpoint = val
				i++
			} else {
				endpoint = nextArg(args, &i, "--Endpoint")
			}
		case "--RegionId":
			if hasEq {
				regionId = val
				i++
			} else {
				regionId = nextArg(args, &i, "--RegionId")
			}
		case "--TokenPath":
			if hasEq {
				tokenPath = val
				i++
			} else {
				tokenPath = nextArg(args, &i, "--TokenPath")
			}
		case "--IdaasConfigPath":
			if hasEq {
				idaasConfigPath = val
				i++
			} else {
				idaasConfigPath = nextArg(args, &i, "--IdaasConfigPath")
			}
		case "--InstallDir":
			if hasEq {
				installDir = val
				i++
			} else {
				installDir = nextArg(args, &i, "--InstallDir")
			}
		case "--CaFilePath":
			if hasEq {
				caFilePath = val
				i++
			} else {
				caFilePath = nextArg(args, &i, "--CaFilePath")
			}
		default:
			exit(1, "Unknown parameter: "+args[i])
		}
	}
}

func nextArg(args []string, i *int, name string) string {
	if *i+1 >= len(args) {
		exit(1, name+" requires a value")
	}
	val := args[*i+1]
	*i += 2
	return val
}

func validateInstallParams() (err error) {
	switch authMethod {
	case "":
		// default credential chain (ECS RAM Role, AK/SK env vars, etc.)
	case "ACKOidcJwt":
		if tokenPath == "" {
			return errors.New("--TokenPath is required when --AuthMethod=ACKOidcJwt")
		}
		if aapArn == "" {
			return errors.New("--AapArn is required when --AuthMethod=ACKOidcJwt")
		}
	case "ECSInstanceIdentity":
		if aapArn == "" {
			return errors.New("--AapArn is required when --AuthMethod=ECSInstanceIdentity")
		}
	case "AwsEc2PKCS7", "AwsEksOIDC", "GcpVmOIDC", "GcpGkeOIDC", "AzureVmOIDC", "AzureAksOIDC", "GenericKubernetesOIDC":
		if aapArn == "" {
			return errors.New("--AapArn is required")
		}
		if idaasConfigPath == "" {
			return fmt.Errorf("--IdaasConfigPath is required when --AuthMethod=%s", authMethod)
		}
	default:
		return fmt.Errorf("unsupported --AuthMethod: %s", authMethod)
	}
	return nil
}

func exit(code int, msg string) {
	if msg != "" {
		fmt.Fprintln(os.Stderr, msg)
	}
	os.Exit(code)
}
