package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/LeviathanXCDN/leviathan-x-toolkit/pkg/leviathan"
)

type pageInfo struct {
	previous bool
	next     bool
}

func formatAPIResponse(op leviathan.Operation, response leviathan.Response, page int) (string, pageInfo) {
	var report strings.Builder
	report.WriteString(op.Label + "\n")
	if response.QuotaTier != "" || response.QuotaRemaining != "" || response.QuotaLimit != "" {
		fmt.Fprintf(&report, "Tier %s  ·  %s/%s credits remaining\n",
			quotaValue(response.QuotaTier), quotaValue(response.QuotaRemaining), quotaValue(response.QuotaLimit))
	}

	decoder := json.NewDecoder(bytes.NewReader(response.Data))
	decoder.UseNumber()
	var body any
	if err := decoder.Decode(&body); err != nil {
		return report.String() + "\nResponse could not be displayed.", pageInfo{}
	}
	object, _ := body.(map[string]any)
	pagination := pageInfo{}
	if op.Paged {
		total, hasTotal := intField(object, "total")
		cap, _ := intField(object, "max_pages")
		limit, _ := intField(object, "limit")
		if limit <= 0 {
			limit = 24
		}
		results, _ := assetRows(object)
		pagination.previous = page > 1
		pagination.next = len(results) == limit
		if hasTotal {
			pagination.next = page <= (total-1)/limit && total > 0
		}
		if cap > 0 {
			pagination.next = pagination.next && page < cap
		}
		fmt.Fprintf(&report, "Page %d", page)
		if hasTotal {
			fmt.Fprintf(&report, "  ·  %d indexed hosts", total)
		}
		if cap > 0 {
			fmt.Fprintf(&report, "  ·  tier cap %d pages", cap)
		}
		report.WriteByte('\n')
	}
	switch op.Group {
	case "Exposure":
		report.WriteString("Indexed observations are point-in-time UTC evidence. Verify version-correlated CVEs with the asset owner.\n")
	}
	report.WriteByte('\n')
	if op.Input == leviathan.DomainOrIP {
		report.WriteString("Domain results can include CDN or shared-IP observations.\n\n")
		if writeTechnology(&report, body, "") == 0 {
			report.WriteString("The response contains no indexed product or service records.\n")
		}
		report.WriteString("\nAPI evidence\n")
	}
	switch {
	case op.Paged:
		writeAssetPage(&report, object, body)
	case op.Name == "summary" && object["totals"] != nil:
		writeSummary(&report, object)
	default:
		writeAPIValue(&report, body, "")
	}
	return strings.TrimSpace(report.String()), pagination
}

func assetRows(object map[string]any) ([]any, string) {
	for _, key := range []string{"results", "assets", "hosts"} {
		if rows, ok := object[key].([]any); ok {
			return rows, key
		}
	}
	return nil, ""
}

func writeAssetPage(out *strings.Builder, object map[string]any, body any) {
	rows, rowKey := assetRows(object)
	if rowKey == "" {
		writeAPIValue(out, body, "")
		return
	}
	if query := fieldText(object, "query"); query != "" {
		fmt.Fprintf(out, "Query  %s\n\n", query)
	}
	if len(rows) == 0 {
		out.WriteString("No indexed assets on this page.\n")
	}
	for _, row := range rows {
		host, ok := row.(map[string]any)
		if !ok {
			writeAPIValue(out, row, "")
			continue
		}
		heading := strings.Join(nonempty(
			fieldText(host, "ip"), fieldText(host, "product", "primary_product"),
			fieldText(host, "asn"), fieldText(host, "country"),
		), "  ·  ")
		if heading != "" {
			fmt.Fprintln(out, heading)
		}
		if ports, ok := host["ports"].([]any); ok && len(ports) > 0 {
			values := make([]string, 0, len(ports))
			for _, port := range ports {
				if value, ok := scalar(port); ok {
					values = append(values, value)
				}
			}
			fmt.Fprintf(out, "  Ports  %s\n", strings.Join(values, ", "))
		}
		if seen := fieldText(host, "last_seen"); seen != "" {
			fmt.Fprintf(out, "  Observed  %s\n", seen)
		}
		fields := make(map[string]any, len(host))
		for key, value := range host {
			switch key {
			case "ip", "product", "primary_product", "asn", "country", "ports", "last_seen":
			default:
				fields[key] = value
			}
		}
		if len(fields) > 0 {
			writeAPIValue(out, fields, "  ")
		}
		out.WriteByte('\n')
	}
	if facets, ok := object["facets"]; ok && facets != nil {
		out.WriteString("Facets\n")
		writeAPIValue(out, facets, "  ")
	}
}

func writeSummary(out *strings.Builder, object map[string]any) {
	if updated := fieldText(object, "updated_at"); updated != "" {
		fmt.Fprintf(out, "Index synced  %s\n\n", updated)
	}
	out.WriteString("Index totals\n")
	writeAPIValue(out, object["totals"], "  ")
	if tiers := object["tiers"]; tiers != nil {
		out.WriteString("\nSeverity tiers\n")
		writeAPIValue(out, tiers, "  ")
	}
}

func quotaValue(value string) string {
	if value == "" {
		return "—"
	}
	return safeReportText(value)
}

func intField(object map[string]any, name string) (int, bool) {
	number, ok := object[name].(json.Number)
	if !ok {
		return 0, false
	}
	value, err := strconv.Atoi(string(number))
	return value, err == nil
}

func sortedKeys(object map[string]any) []string {
	keys := make([]string, 0, len(object))
	for key := range object {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func scalar(value any) (string, bool) {
	switch value := value.(type) {
	case string:
		return safeReportText(strings.Join(strings.Fields(value), " ")), true
	case json.Number:
		return string(value), true
	case bool:
		return strconv.FormatBool(value), true
	case nil:
		return "—", true
	default:
		return "", false
	}
}

func writeAPIValue(out *strings.Builder, value any, indent string) {
	switch value := value.(type) {
	case map[string]any:
		if len(value) == 0 {
			fmt.Fprintln(out, indent+"No fields reported")
		}
		for _, key := range sortedKeys(value) {
			child := value[key]
			label := safeReportText(strings.ReplaceAll(key, "_", " "))
			if text, ok := scalar(child); ok {
				fmt.Fprintf(out, "%s%s  %s\n", indent, label, text)
			} else {
				fmt.Fprintf(out, "%s%s\n", indent, label)
				writeAPIValue(out, child, indent+"  ")
			}
		}
	case []any:
		if len(value) == 0 {
			fmt.Fprintln(out, indent+"None reported")
			return
		}
		for i, child := range value {
			if text, ok := scalar(child); ok {
				fmt.Fprintln(out, indent+"• "+text)
			} else {
				if i > 0 {
					out.WriteByte('\n')
				}
				writeAPIValue(out, child, indent)
			}
		}
	default:
		if text, ok := scalar(value); ok {
			fmt.Fprintln(out, indent+text)
		}
	}
}

func writeTechnology(out *strings.Builder, value any, inheritedIP string) int {
	count := 0
	switch value := value.(type) {
	case map[string]any:
		ip := fieldText(value, "ip")
		if ip == "" {
			ip = inheritedIP
		}
		product := fieldText(value, "product", "primary_product")
		service := fieldText(value, "service")
		port := fieldText(value, "port")
		if product != "" || service != "" {
			fmt.Fprintf(out, "• %s\n", strings.Join(nonempty(product, service), "  /  "))
			version := fieldText(value, "version", "product_version")
			seen := fieldText(value, "last_seen")
			fmt.Fprintf(out, "  %s\n", strings.Join(nonempty(ip, labeled("port", port), labeled("version", version), labeled("observed", seen)), "  ·  "))
			count++
		}
		for _, key := range sortedKeys(value) {
			count += writeTechnology(out, value[key], ip)
		}
	case []any:
		for _, item := range value {
			count += writeTechnology(out, item, inheritedIP)
		}
	}
	return count
}

func fieldText(object map[string]any, keys ...string) string {
	for _, key := range keys {
		if value, ok := scalar(object[key]); ok && value != "" && value != "—" {
			return value
		}
	}
	return ""
}

func labeled(label, value string) string {
	if value == "" {
		return ""
	}
	return label + " " + value
}

func nonempty(values ...string) []string {
	kept := values[:0]
	for _, value := range values {
		if value != "" {
			kept = append(kept, value)
		}
	}
	return kept
}
