package main

import "html/template"

var Tmpl = template.Must(
	template.ParseGlob("template/*.html"),
)
