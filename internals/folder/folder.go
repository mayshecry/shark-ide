package folder

import (
	"os"
	"path/filepath"
	"sort"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/lipgloss"
)

type Item struct {
	title, desc string
	Path        string
	IsDir       bool
}

func (i Item) Title() string       { return i.title }
func (i Item) Description() string { return i.desc }
func (i Item) FilterValue() string { return i.title }

type Model struct {
	List list.Model
	Dir  string
}

func New(dir string) Model {
	entries, _ := os.ReadDir(dir)
	var items []list.Item

	folderStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("33"))
	fileStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("252"))

	abs, _ := filepath.Abs(dir)
	if abs != "/" {
		items = append(items, Item{
			title: folderStyle.Render("   .."),
			desc:  "Go up one level",
			Path:  filepath.Dir(abs),
			IsDir: true,
		})
	}

	for _, entry := range entries {
		icon := "  "
		style := fileStyle
		if entry.IsDir() {
			icon = "  "
			style = folderStyle
		}
		items = append(items, Item{
			title: style.Render(icon + " " + entry.Name()),
			desc:  filepath.Join(dir, entry.Name()),
			Path:  filepath.Join(dir, entry.Name()),
			IsDir: entry.IsDir(),
		})
	}

	sort.Slice(items, func(i, j int) bool {
		itI, itJ := items[i].(Item), items[j].(Item)
		if itI.title == "   .." {
			return true
		}
		if itJ.title == "   .." {
			return false
		}
		if itI.IsDir != itJ.IsDir {
			return itI.IsDir
		}
		return itI.title < itJ.title
	})

	d := list.NewDefaultDelegate()
	d.ShowDescription = false
	d.SetHeight(1)
	d.Styles.NormalTitle = lipgloss.NewStyle()
	d.Styles.SelectedTitle = d.Styles.SelectedTitle.Foreground(lipgloss.Color("33")).BorderLeft(true).BorderForeground(lipgloss.Color("33")).Padding(0, 0, 0, 1)

	l := list.New(items, d, 20, 20)
	l.Title = ""
	l.SetShowTitle(false)
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)

	return Model{List: l, Dir: dir}
}
