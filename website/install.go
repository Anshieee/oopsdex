package main

// system is one kind of computer on the install page.
type system struct {
	ID       string
	Name     string
	Terminal string // where people paste the commands
	Files    []download
	After    string // what the system may say about a file from the browser
}

// download is one file of a release.
type download struct {
	Label   string
	File    string
	Install string // downloads and installs it
	Move    string // installs the file that the browser downloaded
}

// newest always has the files of the newest release.
const newest = "https://github.com/ultradevx/oopsdex/releases/latest/download/"

// URL is where the download starts.
func (d download) URL() string { return newest + d.File }

// windows puts the program into a folder that is in the PATH of every Windows user, so
// nobody has to change settings or be an administrator.
func windows(label, file string) download {
	const place = `"$env:LOCALAPPDATA\Microsoft\WindowsApps\oopsdex.exe"`
	return download{label, file, "curl.exe -fL -o " + place + " " + newest + file, `mv -Force ~\Downloads\` + file + " " + place}
}

func unix(label, file string) download {
	const place = "sudo mkdir -p /usr/local/bin && sudo install "
	return download{label, file, "curl -fL -o /tmp/oopsdex " + newest + file + " && " + place + "/tmp/oopsdex /usr/local/bin/oopsdex",
		place + "~/Downloads/" + file + " /usr/local/bin/oopsdex"}
}

var systems = []system{
	{"windows", "Windows", "PowerShell", []download{
		windows("Most computers", "oopsdex_windows_amd64.exe"),
		windows("ARM computers", "oopsdex_windows_arm64.exe"),
	}, "Oopsdex isn't signed yet, so Windows may warn you the first time. Choose More info, then Run anyway."},
	{"macos", "macOS", "Terminal", []download{
		unix("Apple chip (M1 or newer)", "oopsdex_darwin_arm64"),
		unix("Intel chip", "oopsdex_darwin_amd64"),
	}, "Oopsdex isn't signed yet, so macOS may block it the first time. Allow it in System Settings, under Privacy & Security."},
	{"linux", "Linux", "a terminal", []download{
		unix("Most computers", "oopsdex_linux_amd64"),
		unix("ARM computers", "oopsdex_linux_arm64"),
	}, ""},
}
