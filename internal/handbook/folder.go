package handbook

import "strings"

// Folders whose name isn't just the word with a capital letter.
var folderNames = map[string]string{
	"js": "JavaScript", "http": "HTTP", "node": "Node.js", "npm": "npm", "php": "PHP", "dotnet": ".NET", "csharp": "C#",
	"nextjs": "Next.js", "vue": "Vue", "ts": "TypeScript", "fastapi": "FastAPI",
	"react-native": "React Native", "maui": ".NET MAUI", "ios": "iOS", "nestjs": "NestJS", "mysql": "MySQL", "mongodb": "MongoDB",
}

// FolderName returns the name of a language, framework or tool that has a folder in the
// handbook: "PHP" for "php".
func FolderName(folder string) string {
	if name, ok := folderNames[folder]; ok {
		return name
	}
	return strings.ToUpper(folder[:1]) + folder[1:]
}
