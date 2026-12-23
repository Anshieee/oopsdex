---
title: A Python variable is put into a system command
files: '*.py'
match:
  - 'os\.(system|popen)\(\s*([fF][''"]|[a-zA-Z_][\w.]*\s*[)+%]|("[^"]*"|''[^'']*'')\s*(%|\+|\.format))'
  - 'subprocess\.\w+\(\s*([fF][''"]|[a-zA-Z_][\w.]*\s*[,+%]|("[^"]*"|''[^'']*'')\s*(%|\+|\.format)).*shell\s*=\s*True'
unsafe:
  - 'os.system(f"convert {path} out.png")'
  - 'subprocess.run("ping " + host, shell=True)'
  - 'subprocess.check_output(command, shell=True)'
safe:
  - 'subprocess.run(["convert", path, "out.png"], check=True)'
  - 'os.system("clear")'
links: https://docs.python.org/3/library/subprocess.html#security-considerations
---

## Risk
If the variable comes from a visitor, they can add their own command, like
`photo.png; rm -rf .`, and it runs on your server.

## Fix
1. Pass the parts as a list, without `shell=True`. No shell reads them then:
   `subprocess.run(["convert", path, "out.png"], check=True)`
2. If you really need a shell, wrap every variable: `shlex.quote(path)`
