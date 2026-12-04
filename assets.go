package minecraftservers

import _ "embed"

// ServerCompose is the Compose template shared by the scripts and standalone binary.
//
//go:embed docker-compose.yml
var ServerCompose string

// RouterCompose is the Compose template for the shared Minecraft entry point.
//
//go:embed docker-compose.router.yml
var RouterCompose string

// PanelCompose is the Compose template for the self-hosted web panel container.
//
//go:embed docker-compose.panel.yml
var PanelCompose string
