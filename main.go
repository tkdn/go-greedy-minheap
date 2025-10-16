package main

import (
	"container/heap"
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Row struct {
	ID         string
	TotalCount int
}

type Group struct {
	Total int
	Idx   int
	Items []Row
}

type GroupHeap []Group

var _ heap.Interface = (*GroupHeap)(nil)

func (h GroupHeap) Len() int           { return len(h) }
func (h GroupHeap) Less(i, j int) bool { return h[i].Total < h[j].Total } // 合計が小さいグループを優先
func (h GroupHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *GroupHeap) Push(x any) {
	*h = append(*h, x.(Group))
}

func (h *GroupHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

func main() {
	file, err := os.Open("data.csv")
	if err != nil {
		log.Fatalf("failed to open CSV: %v", err)
	}
	defer file.Close()

	r := csv.NewReader(file)
	records, err := r.ReadAll()
	if err != nil {
		log.Fatalf("failed to read CSV: %v", err)
	}

	var rows []Row
	for i, rec := range records {
		if i == 0 {
			continue // skip header
		}
		count, err := strconv.Atoi(rec[1])
		if err != nil {
			log.Fatalf("invalid number in row %d: %v", i, err)
		}
		rows = append(rows, Row{
			ID:         rec[0],
			TotalCount: count,
		})
	}

	// total_count の降順にソート
	sort.Slice(rows, func(i, j int) bool {
		return rows[i].TotalCount > rows[j].TotalCount
	})

	const groupCount = 20

	// グループ用ヒープを初期化
	h := &GroupHeap{}
	for i := range groupCount {
		heap.Push(h, Group{Idx: i})
	}

	// Greedy法で割り当て
	for _, row := range rows {
		g := heap.Pop(h).(Group)
		g.Items = append(g.Items, row)
		g.Total += row.TotalCount
		heap.Push(h, g)
	}

	// 結果をTotalの昇順に並べ替え（任意）
	sort.Slice(*h, func(i, j int) bool {
		return (*h)[i].Idx < (*h)[j].Idx
	})

	// 出力ファイルを作成
	outFile, err := os.Create("groups.txt")
	if err != nil {
		log.Fatalf("failed to create output file: %v", err)
	}
	defer outFile.Close()

	for _, g := range *h {
		var ids []string
		for _, item := range g.Items {
			ids = append(ids, item.ID)
		}
		line := fmt.Sprintf("[%s]\n", strings.Join(ids, "/"))
		if _, err := outFile.WriteString(line); err != nil {
			log.Fatalf("failed to write output: %v", err)
		}
		fmt.Print(line)
	}

	// 合算値がいくつになるかを標準出力する
	fmt.Println("\n# === Group Totals ===")
	for _, g := range *h {
		totalLine := fmt.Sprintf("# Group %02d total=%d\n", g.Idx+1, g.Total)
		fmt.Print(totalLine)
	}
	fmt.Println("✅ 出力完了: groups.txt")
}
