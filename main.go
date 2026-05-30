package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Args struct {
	Command  string
	Position []string
	Flags    map[string]string
}

func parseArgs(args []string) *Args {
	result := &Args{
		Flags: make(map[string]string),
	}

	i := 0
	for i < len(args) {
		arg := args[i]

		if strings.HasPrefix(arg, "--") {
			key := strings.TrimPrefix(arg, "--")
			if i+1 < len(args) && !strings.HasPrefix(args[i+1], "--") {
				result.Flags[key] = args[i+1]
				i += 2
			} else {
				result.Flags[key] = "true"
				i++
			}
		} else {
			if result.Command == "" {
				result.Command = arg
			} else {
				result.Position = append(result.Position, arg)
			}
			i++
		}
	}

	return result
}

func (a *Args) GetFlag(name string) (string, bool) {
	val, ok := a.Flags[name]
	return val, ok
}

func (a *Args) GetFlagInt(name string) (int, bool, error) {
	val, ok := a.Flags[name]
	if !ok {
		return 0, false, nil
	}
	n, err := strconv.Atoi(val)
	if err != nil {
		return 0, true, fmt.Errorf("%s 必须是整数", name)
	}
	return n, true, nil
}

func main() {
	if len(os.Args) < 2 {
		PrintHelp()
		os.Exit(1)
	}

	args := parseArgs(os.Args[1:])

	var err error

	switch args.Command {
	case "add-sighting":
		if len(args.Position) < 1 {
			fmt.Println("❌ 请指定鸟种名称")
			fmt.Println("示例: go run main.go add-sighting '白鹭' --location '西溪湿地' --date 2024-03-20 --count 12 --behavior 觅食 --habitat 湿地")
			os.Exit(1)
		}

		species := args.Position[0]
		location, _ := args.GetFlag("location")
		date, _ := args.GetFlag("date")
		count, countProvided, countErr := args.GetFlagInt("count")
		behavior, _ := args.GetFlag("behavior")
		habitat, _ := args.GetFlag("habitat")

		if location == "" {
			fmt.Println("❌ 请使用 --location 指定观测地点")
			os.Exit(1)
		}
		if date == "" {
			fmt.Println("❌ 请使用 --date 指定观测日期")
			os.Exit(1)
		}
		if !countProvided {
			fmt.Println("❌ 请使用 --count 指定观测数量")
			os.Exit(1)
		}
		if countErr != nil {
			fmt.Printf("❌ %s\n", countErr)
			os.Exit(1)
		}
		if count <= 0 {
			fmt.Println("❌ 观测数量必须是正整数")
			os.Exit(1)
		}
		if behavior == "" {
			fmt.Println("❌ 请使用 --behavior 指定行为")
			os.Exit(1)
		}
		if err := ValidateBehavior(behavior); err != nil {
			fmt.Printf("❌ %s\n", err)
			os.Exit(1)
		}
		if habitat == "" {
			fmt.Println("❌ 请使用 --habitat 指定栖息地")
			os.Exit(1)
		}
		if err := ValidateHabitat(habitat); err != nil {
			fmt.Printf("❌ %s\n", err)
			os.Exit(1)
		}

		err = AddSighting(species, location, date, count, behavior, habitat)

	case "species-list":
		err = SpeciesList()

	case "top-location":
		err = TopLocation()

	case "export":
		format, _ := args.GetFlag("format")
		if format != "csv" {
			fmt.Println("❌ 目前只支持 csv 格式导出")
			fmt.Println("示例: go run main.go export --format csv")
			os.Exit(1)
		}
		filename, _ := args.GetFlag("output")
		err = ExportCSV(filename)

	case "rare":
		threshold, ok, thresholdErr := args.GetFlagInt("count")
		if !ok {
			fmt.Println("❌ 请使用 --count 指定稀有阈值")
			fmt.Println("示例: go run main.go rare --count 1")
			os.Exit(1)
		}
		if thresholdErr != nil {
			fmt.Printf("❌ %s\n", thresholdErr)
			os.Exit(1)
		}
		if threshold <= 0 {
			fmt.Println("❌ --count 必须是正整数")
			os.Exit(1)
		}
		err = RareSpecies(threshold)

	case "help", "--help", "-h":
		PrintHelp()

	default:
		fmt.Printf("❌ 未知命令: %s\n\n", args.Command)
		PrintHelp()
		os.Exit(1)
	}

	if err != nil {
		fmt.Printf("❌ 错误: %v\n", err)
		os.Exit(1)
	}
}
