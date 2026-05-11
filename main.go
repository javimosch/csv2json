package main
import ("encoding/csv";"encoding/json";"fmt";"os")
func main() {
	r := csv.NewReader(os.Stdin)
	rows, err := r.ReadAll()
	if err != nil { fmt.Fprintln(os.Stderr, "Error:", err); os.Exit(1) }
	if len(rows) < 2 { os.Exit(0) }
	headers := rows[0]
	var result []map[string]string
	for _, row := range rows[1:] {
		m := make(map[string]string)
		for i, h := range headers {
			if i < len(row) { m[h] = row[i] } else { m[h]="" }
		}
		result = append(result, m)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.Encode(result)
}
