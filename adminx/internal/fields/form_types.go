package fields

type FormText struct{ field FormField }
type FormTextarea struct{ field FormField }
type FormNumber struct{ field FormField }
type FormSelect struct{ field FormField }
type FormTransfer struct{ field FormField }
type FormArea struct{ field FormField }
type FormTag struct{ field FormField }
type FormOptions struct{ field FormField }
type FormImage struct{ field FormField }
type FormImages struct{ field FormField }
type FormFile struct{ field FormField }
type FormFiles struct{ field FormField }
type FormDate struct{ field FormField }
type FormSwitch struct{ field FormField }
type FormGeneric struct{ field FormField }

func NewFormText(field FormField) *FormText         { return &FormText{field: field} }
func NewFormTextarea(field FormField) *FormTextarea { return &FormTextarea{field: field} }
func NewFormNumber(field FormField) *FormNumber     { return &FormNumber{field: field} }
func NewFormSelect(field FormField) *FormSelect     { return &FormSelect{field: field} }
func NewFormTransfer(field FormField) *FormTransfer { return &FormTransfer{field: field} }
func NewFormArea(field FormField) *FormArea         { return &FormArea{field: field} }
func NewFormTag(field FormField) *FormTag           { return &FormTag{field: field} }
func NewFormOptions(field FormField) *FormOptions   { return &FormOptions{field: field} }
func NewFormImage(field FormField) *FormImage       { return &FormImage{field: field} }
func NewFormImages(field FormField) *FormImages     { return &FormImages{field: field} }
func NewFormFile(field FormField) *FormFile         { return &FormFile{field: field} }
func NewFormFiles(field FormField) *FormFiles       { return &FormFiles{field: field} }
func NewFormDate(field FormField) *FormDate         { return &FormDate{field: field} }
func NewFormSwitch(field FormField) *FormSwitch     { return &FormSwitch{field: field} }
func NewFormGeneric(field FormField) *FormGeneric   { return &FormGeneric{field: field} }
