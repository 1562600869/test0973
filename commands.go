package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
)

func escapeCSVField(field string) string {
	if !strings.ContainsAny(field, ",\"") {
		return field
	}
	escaped := strings.ReplaceAll(field, "\"", "\"\"")
	return "\"" + escaped + "\""
}

func AddSighting(species, location, date string, count int, behavior, habitat string) error {
	sighting := &Sighting{
		Species:  species,
		Location: location,
		Date:     date,
		Count:    count,
		Behavior: behavior,
		Habitat:  habitat,
	}

	if err := sighting.Validate(); err != nil {
		return fmt.Errorf("验证失败: %w", err)
	}

	storage := NewStorage()
	if err := storage.AddSighting(sighting); err != nil {
		return fmt.Errorf("添加记录失败: %w", err)
	}

	fmt.Printf("✅ 成功添加观测记录:\n")
	fmt.Printf("   鸟种: %s\n", sighting.Species)
	fmt.Printf("   地点: %s\n", sighting.Location)
	fmt.Printf("   日期: %s\n", sighting.Date)
	fmt.Printf("   数量: %d\n", sighting.Count)
	fmt.Printf("   行为: %s\n", sighting.Behavior)
	fmt.Printf("   栖息地: %s\n", sighting.Habitat)
	fmt.Printf("   记录ID: #%d\n", sighting.ID)

	return nil
}

func SpeciesList() error {
	storage := NewStorage()
	speciesList, err := storage.GetSpeciesList()
	if err != nil {
		return fmt.Errorf("获取鸟种列表失败: %w", err)
	}

	if len(speciesList) == 0 {
		fmt.Println("暂无观测记录")
		return nil
	}

	fmt.Printf("📋 已观测鸟种列表（共 %d 种）:\n\n", len(speciesList))

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "序号\t鸟种\t累计数量\t观测次数")
	fmt.Fprintln(w, "----\t----\t--------\t--------")

	for i, sc := range speciesList {
		fmt.Fprintf(w, "%d\t%s\t%d\t%d\n", i+1, sc.Species, sc.TotalCount, sc.SightingNum)
	}

	w.Flush()
	return nil
}

func TopLocation() error {
	storage := NewStorage()
	locations, err := storage.GetTopLocations(5)
	if err != nil {
		return fmt.Errorf("获取热门地点失败: %w", err)
	}

	if len(locations) == 0 {
		fmt.Println("暂无观测记录")
		return nil
	}

	fmt.Println("🏆 Top 5 观测地点（按观测记录数量）:\n")

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "排名\t地点\t观测记录数")
	fmt.Fprintln(w, "----\t----\t----------")

	for i, lc := range locations {
		fmt.Fprintf(w, "%d\t%s\t%d\n", i+1, lc.Location, lc.Count)
	}

	w.Flush()
	return nil
}

func ExportCSV(filename string) error {
	storage := NewStorage()
	sightings, err := storage.Load()
	if err != nil {
		return fmt.Errorf("加载数据失败: %w", err)
	}

	if len(sightings) == 0 {
		return fmt.Errorf("暂无数据可导出")
	}

	if filename == "" {
		filename = "sightings_export.csv"
	}

	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("创建CSV文件失败: %w", err)
	}
	defer file.Close()

	header := []string{"ID", "鸟种", "地点", "日期", "数量", "行为", "栖息地", "创建时间"}
	var escapedHeader []string
	for _, h := range header {
		escapedHeader = append(escapedHeader, escapeCSVField(h))
	}
	if _, err := file.WriteString(strings.Join(escapedHeader, ",") + "\n"); err != nil {
		return fmt.Errorf("写入CSV表头失败: %w", err)
	}

	for _, s := range sightings {
		row := []string{
			escapeCSVField(strconv.Itoa(s.ID)),
			escapeCSVField(s.Species),
			escapeCSVField(s.Location),
			escapeCSVField(s.Date),
			escapeCSVField(strconv.Itoa(s.Count)),
			escapeCSVField(s.Behavior),
			escapeCSVField(s.Habitat),
			escapeCSVField(s.CreatedAt),
		}
		if _, err := file.WriteString(strings.Join(row, ",") + "\n"); err != nil {
			return fmt.Errorf("写入CSV行失败: %w", err)
		}
	}

	fmt.Printf("✅ 成功导出 %d 条记录到 %s\n", len(sightings), filename)
	return nil
}

func RareSpecies(threshold int) error {
	storage := NewStorage()
	rareSpecies, err := storage.GetRareSpecies(threshold)
	if err != nil {
		return fmt.Errorf("获取稀有鸟种失败: %w", err)
	}

	if len(rareSpecies) == 0 {
		fmt.Printf("没有观测次数≤%d的鸟种\n", threshold)
		return nil
	}

	fmt.Printf("🔍 观测次数≤%d的稀有鸟种（共 %d 种）:\n\n", threshold, len(rareSpecies))

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "鸟种\t累计数量\t观测次数")
	fmt.Fprintln(w, "----\t--------\t--------")

	for _, sc := range rareSpecies {
		fmt.Fprintf(w, "%s\t%d\t%d\n", sc.Species, sc.TotalCount, sc.SightingNum)
	}

	w.Flush()
	return nil
}

func PrintHelp() {
	fmt.Println("🐦 鸟类观测管理工具")
	fmt.Println()
	fmt.Println("用法:")
	fmt.Println("  go run main.go <command> [arguments]")
	fmt.Println()
	fmt.Println("命令:")
	fmt.Println("  add-sighting <鸟种> [flags]   添加观测记录")
	fmt.Println("    --location <地点>           观测地点")
	fmt.Println("    --date <YYYY-MM-DD>         观测日期")
	fmt.Println("    --count <数量>              观测数量")
	fmt.Println("    --behavior <行为>           行为：觅食/飞行/停栖/鸣叫/梳羽")
	fmt.Println("    --habitat <栖息地>          栖息地：湿地/森林/农田/城市/海岸/山地")
	fmt.Println()
	fmt.Println("  species-list                  显示已观测鸟种列表（去重）")
	fmt.Println("  top-location                  显示Top5观测地点")
	fmt.Println("  export --format csv           导出数据为CSV格式")
	fmt.Println("  rare --count <N>              显示观测次数≤N的稀有鸟种")
	fmt.Println()
	fmt.Println("示例:")
	fmt.Println("  go run main.go add-sighting '白鹭' --location '西溪湿地' --date 2024-03-20 --count 12 --behavior 觅食 --habitat 湿地")
	fmt.Println("  go run main.go species-list")
	fmt.Println("  go run main.go top-location")
	fmt.Println("  go run main.go export --format csv")
	fmt.Println("  go run main.go rare --count 1")
}
