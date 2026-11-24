package winassoc

import "strings"

// URLProgIDs returns the user's default and the ProgIDs registered for scheme.
func URLProgIDs(r Registry, scheme string) (string, []string) {
	const registered = `Software\RegisteredApplications`
	const associations = `Software\Microsoft\Windows\Shell\Associations\UrlAssociations\`
	def, _ := r.String("HKCU", associations+scheme+`\UserChoice`, "ProgId")
	var ids []string
	for _, root := range []string{"HKCU", "HKLM"} {
		names, _ := r.ValueNames(root, registered)
		for _, name := range names {
			path, err := r.String(root, registered, name)
			if err != nil || path == "" {
				continue
			}
			id, err := r.String(root, path+`\URLAssociations`, scheme)
			if err == nil && id != "" {
				ids = append(ids, id)
			}
		}
	}
	return def, ids
}

// interpreters are programs that run their arguments as a command or script,
// so a URL handler registered through one is refused. The list covers the
// shells and script hosts that ship with Windows; it cannot name every
// interpreter a person may have installed.
var interpreters = map[string]bool{
	"cmd.exe": true, "conhost.exe": true, "wt.exe": true, "forfiles.exe": true,
	"powershell.exe": true, "powershell_ise.exe": true, "pwsh.exe": true,
	"wscript.exe": true, "cscript.exe": true, "mshta.exe": true,
	"rundll32.exe": true, "regsvr32.exe": true, "msiexec.exe": true,
	"wsl.exe": true, "bash.exe": true, "sh.exe": true,
}

// URLCommand parses the registered template before substituting the address.
// Go's os/exec quotes the resulting argv when it creates the Windows process.
func URLCommand(r Registry, progID, address string, split func(string) ([]string, error)) ([]string, bool) {
	if progID == "" || strings.ContainsAny(progID, `\/`+"\x00") {
		return nil, false
	}
	line, err := r.String("HKCR", progID+`\shell\open\command`, "")
	if err != nil || line == "" {
		return nil, false
	}
	args, err := split(line)
	if err != nil || len(args) < 2 {
		return nil, false
	}
	exe := args[0]
	base := strings.ToLower(exe[strings.LastIndexAny(exe, `:\/`)+1:])
	if !isExe(base) || strings.Contains(exe, "%") {
		return nil, false
	}
	if interpreters[base] {
		return nil, false
	}
	slot := -1
	for i, arg := range args[1:] {
		switch strings.ToLower(arg) {
		case "%1", "%l", "%u":
			if slot != -1 {
				return nil, false
			}
			slot = i + 1
		default:
			if strings.Contains(arg, "%") {
				return nil, false
			}
		}
	}
	if slot == -1 {
		return nil, false
	}
	args[slot] = address
	return args, true
}
