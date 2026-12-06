package minectl

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"charm.land/huh/v2"
	"github.com/dirien/minectl-sdk/common"
	"github.com/dirien/minectl-sdk/model"
	"github.com/dirien/minectl-sdk/template"
	"github.com/dirien/minectl/internal/ui"
	"github.com/spf13/cobra"
)

var wizardCmd = &cobra.Command{
	Use:           "wizard",
	Short:         "Calls the minectl wizard to create interactively a minectl config",
	Example:       `mincetl wizard`,
	RunE:          RunFunc(runWizard),
	SilenceUsage:  true,
	SilenceErrors: true,
}

func init() {
	wizardCmd.Flags().StringP("output", "o", "", "output folder for the configuration file for minectl (default: ~/.minectl)")
	_ = wizardCmd.Flags().SetAnnotation("output", cobra.BashCompSubdirsInDir, []string{})
}

// Provider options for the wizard
var providerOptions = []huh.Option[string]{
	huh.NewOption("DigitalOcean", "DigitalOcean"),
	huh.NewOption("Civo", "Civo"),
	huh.NewOption("Scaleway", "Scaleway"),
	huh.NewOption("Hetzner", "Hetzner"),
	huh.NewOption("Akamai Connected Cloud", "Akamai Connected Cloud"),
	huh.NewOption("OVHcloud", "OVHcloud"),
	huh.NewOption("Google Compute Engine", "Google Compute Engine"),
	huh.NewOption("vultr", "vultr"),
	huh.NewOption("Azure", "Azure"),
	huh.NewOption("Oracle Cloud Infrastructure", "Oracle Cloud Infrastructure"),
	huh.NewOption("Amazon Web Services", "Amazon Web Services"),
	huh.NewOption("Exoscale", "Exoscale"),
	huh.NewOption("Fuga Cloud", "Fuga Cloud"),
}

var javaVersionOptions = []huh.Option[string]{
	huh.NewOption("Java 8", "8"),
	huh.NewOption("Java 16", "16"),
	huh.NewOption("Java 17", "17"),
	huh.NewOption("Java 21", "21"),
	huh.NewOption("Java 25", "25"),
}

var editionOptions = []huh.Option[string]{
	huh.NewOption("Bedrock", "bedrock"),
	huh.NewOption("Nukkit", "nukkit"),
	huh.NewOption("PowerNukkit", "powernukkit"),
	huh.NewOption("CraftBukkit", "craftbukkit"),
	huh.NewOption("Fabric", "fabric"),
	huh.NewOption("Forge", "forge"),
	huh.NewOption("Java (Vanilla)", "java"),
	huh.NewOption("PaperMC", "papermc"),
	huh.NewOption("Spigot", "spigot"),
	huh.NewOption("Purpur", "purpur"),
}

var featureOptions = []huh.Option[string]{
	huh.NewOption("Monitoring", "Monitoring"),
	huh.NewOption("RCON", "RCON"),
}

// isBedrockEdition returns true for editions that don't use Java.
func isBedrockEdition(edition string) bool {
	return edition == "bedrock" || edition == "nukkit" || edition == "powernukkit"
}

// bedrockServerPort is the server port that the wizard config template uses for Bedrock.
const bedrockServerPort = 19132

// bedrockDefaultProperties are the server.properties defaults that Bedrock 1.26.x needs
// so players can join. NetherNet is the only transport that Bedrock supports: the server
// takes the signaling handshake on TCP server-port and then runs gameplay over UDP.
// server-udp-ports pins gameplay UDP to the server port instead of random ephemeral
// ports, so one TCP+UDP firewall rule on that port is enough. The <public_ip> prefix
// makes the server advertise its public IP for gameplay UDP, so clients can join on
// clouds that NAT the public IP. minectl-sdk resolves the placeholder on the server
// before every start.
var bedrockDefaultProperties = []struct{ key, value string }{
	{"transport", "nethernet"},
	{"server-udp-ports", bedrockUDPPorts},
}

// bedrockUDPPorts is the default server-udp-ports value: <public_ip>:<port>:<port>.
var bedrockUDPPorts = "<public_ip>:" + strconv.Itoa(bedrockServerPort) + ":" + strconv.Itoa(bedrockServerPort)

// withEditionDefaultProperties adds server.properties defaults that an edition
// needs to accept connections. It keeps any value the user already set.
func withEditionDefaultProperties(edition, properties string) string {
	if edition != "bedrock" {
		return properties
	}
	set := map[string]bool{}
	for line := range strings.SplitSeq(properties, "\n") {
		key, _, _ := strings.Cut(strings.TrimSpace(line), "=")
		set[strings.TrimSpace(key)] = true
	}
	lines := []string{}
	if trimmed := strings.TrimRight(properties, "\n"); trimmed != "" {
		lines = append(lines, trimmed)
	}
	for _, p := range bedrockDefaultProperties {
		if !set[p.key] {
			lines = append(lines, p.key+"="+p.value)
		}
	}
	return strings.Join(lines, "\n")
}

func runWizard(cmd *cobra.Command, _ []string) error {
	minectlUI.Info("minectl configuration file wizard")

	wizard := model.Wizard{
		SSHPort:  "22",
		BanTime:  "600",
		MaxRetry: "6",
		Java:     "25",
		Heap:     "2G",
		Edition:  "java",
	}
	var features []string

	// Validation functions
	nameValidator := func(s string) error {
		if s == "" {
			return errors.New("please enter the name of your Minecraft server")
		}
		match, _ := regexp.MatchString(common.NameRegex, s)
		if !match {
			return errors.New("the name must consist of lower case alphanumeric characters or '-'")
		}
		return nil
	}

	requiredValidator := func(s string) error {
		if s == "" {
			return errors.New("this field is required")
		}
		return nil
	}

	portValidator := func(s string) error {
		if s == "" {
			return errors.New("this field is required")
		}
		port, err := strconv.Atoi(s)
		if err != nil || port < 1 || port > 65535 {
			return errors.New("enter a valid port number (1-65535)")
		}
		return nil
	}

	heapValidator := func(s string) error {
		if s == "" {
			return errors.New("this field is required")
		}
		if !strings.Contains(s, "G") {
			return errors.New("enter the Java heap size in following notation <size>G, eg 2G")
		}
		return nil
	}

	// Group 1: Server basics
	basicGroup := huh.NewGroup(
		huh.NewInput().
			Title("Server Name").
			Description("Enter the name of your Minecraft server").
			Value(&wizard.Name).
			Validate(nameValidator),
		huh.NewSelect[string]().
			Title("Cloud Provider").
			Description("Choose a cloud provider").
			Options(providerOptions...).
			Value(&wizard.Provider),
		huh.NewInput().
			Title("Plan/Size").
			Description("Enter the plan/size for the server (e.g., s-4vcpu-8gb, e2-standard-2)").
			Value(&wizard.Plan).
			Validate(requiredValidator),
		huh.NewInput().
			Title("Region/Datacenter").
			Description("Enter the region/datacenter (e.g., fra1, europe-west6-a)").
			Value(&wizard.Region).
			Validate(requiredValidator),
	)

	// Group 2: SSH configuration
	sshGroup := huh.NewGroup(
		huh.NewInput().
			Title("SSH Public Key Path").
			Description("Enter the full path to your SSH public key (e.g., /home/user/.ssh/id_rsa.pub)").
			Value(&wizard.SSH).
			Validate(requiredValidator),
		huh.NewInput().
			Title("SSH Port").
			Description("Enter the SSH port").
			Value(&wizard.SSHPort).
			Validate(portValidator),
	)

	// Group 3: Security (fail2ban)
	securityGroup := huh.NewGroup(
		huh.NewInput().
			Title("Fail2ban Ban Time").
			Description("Enter the fail2ban ban time in seconds").
			Value(&wizard.BanTime).
			Validate(requiredValidator),
		huh.NewInput().
			Title("Fail2ban Max Retry").
			Description("Enter the fail2ban max retry count").
			Value(&wizard.MaxRetry).
			Validate(requiredValidator),
	)

	// Group 4: Features and edition selection
	featuresGroup := huh.NewGroup(
		huh.NewMultiSelect[string]().
			Title("Additional Features").
			Description("Select additional features for your server").
			Options(featureOptions...).
			Value(&features),
		huh.NewSelect[string]().
			Title("Minecraft Edition").
			Description("Select a Minecraft edition").
			Options(editionOptions...).
			Value(&wizard.Edition),
	)

	// Group 5: Java configuration (hidden for Bedrock-based editions)
	javaGroup := huh.NewGroup(
		huh.NewSelect[string]().
			Title("Java Version").
			Description("Choose the Java version").
			Options(javaVersionOptions...).
			Value(&wizard.Java),
		huh.NewInput().
			Title("Java Heap Size").
			Description("Enter the Java heap size (rule of thumb: half of available RAM)").
			Value(&wizard.Heap).
			Validate(heapValidator),
		huh.NewInput().
			Title("RCON Password").
			Description("Enter a RCON password (if you selected that feature)").
			Value(&wizard.RconPw),
	).WithHideFunc(func() bool {
		return isBedrockEdition(wizard.Edition)
	})

	// Group 6: Minecraft version and properties
	minecraftGroup := huh.NewGroup(
		huh.NewInput().
			Title("Minecraft Version").
			Description("Enter the Minecraft version number").
			Value(&wizard.Version).
			Validate(requiredValidator),
		huh.NewText().
			Title("Additional Properties").
			Description("Add additional Minecraft server properties (key=value, one per line)").
			Value(&wizard.Properties).
			CharLimit(1000),
	)

	// Create the form
	form := huh.NewForm(
		basicGroup,
		sshGroup,
		securityGroup,
		featuresGroup,
		javaGroup,
		minecraftGroup,
	)

	// Run the form with headless support
	err := ui.RunForm(form, headless)
	if err != nil {
		return err
	}

	// Set features
	wizard.Features = features
	wizard.Properties = withEditionDefaultProperties(wizard.Edition, wizard.Properties)

	config, err := template.NewTemplateConfig(wizard)
	if err != nil {
		return err
	}

	outputFolder := GetHomeFolder()
	output, err := cmd.Flags().GetString("output")
	if err == nil {
		if output != "" {
			outputFolder = output
		}
	}

	filename := fmt.Sprintf("%s/config-%s.yaml", outputFolder, wizard.Name)
	minectlUI.Info("Writing configuration file to " + filename)
	err = os.WriteFile(filename, []byte(config), 0o600)
	if err != nil {
		return err
	}
	minectlUI.Info("To create the server:\n\n  minectl create -f " + filename)
	return nil
}
