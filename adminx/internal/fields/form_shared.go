package fields

func ensureCropperProps(props map[string]any) map[string]any {
	cropper, ok := props["cropper"].(map[string]any)
	if !ok {
		cropper = map[string]any{}
		props["cropper"] = cropper
	}
	return cropper
}
