package assets

//go:generate powershell -NoProfile -Command "[Linq.Enumerable]::OrderBy([string[]](md5deep64 -rl * | ForEach-Object { (Get-Variable _ -ValueOnly).Replace([char]92, [char]47) }), [Func[string,string]]{ ((Get-Variable args -ValueOnly)[0] -split '[ ]+', 2)[1] }, [StringComparer]::Ordinal) | Out-File -Encoding ascii ../md5sums.txt"
