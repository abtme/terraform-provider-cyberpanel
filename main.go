package main

import (
	"context"
	"flag"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/abtme/terraform-provider-cyberpanel/internal/provider"
)

//go:generate go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs

var version string = "dev"

func main() {
	var debug bool
	flag.BoolVar(&debug, "debug", false, "start provider in debug mode for use with delve")
	flag.Parse()

	err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{
		Address: "registry.terraform.io/abtme/cyberpanel",
		Debug:   debug,
	})
	if err != nil {
		log.Fatal(err.Error())
	}
}
