package core

type ColorMapping struct {
    SubStr    string
    ColorCode string
}

type RenderOptions struct {
	Mappings      []ColorMapping
	BannerName    string
	InputString   string
	OutputPath    string
	ReversePath    string
	IsReverse      bool
	HasGlobalColor bool
	HasOutput      bool
}