package main
import ("bufio"; "encoding/json"; "flag"; "fmt"; "net/netip"; "os")
func main() {
	quiet := flag.Bool("q", false, "quiet"); flag.Parse()
	seen, out := map[string]bool{}, []string{}
	for s := bufio.NewScanner(os.Stdin); s.Scan(); {
		if p, err := netip.ParsePrefix(s.Text()); err == nil && !seen[p.String()] {
			seen[p.String()] = true; out = append(out, p.String())
		} else if err != nil && !*quiet { fmt.Fprintln(os.Stderr, err) }
	}
	b, _ := json.Marshal(out); fmt.Println(string(b))
}