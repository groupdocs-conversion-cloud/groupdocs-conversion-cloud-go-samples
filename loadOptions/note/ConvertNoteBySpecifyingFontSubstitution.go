package note

import (
	"fmt"

	"github.com/groupdocs-conversion-cloud/groupdocs-conversion-cloud-go-samples/config"
	"github.com/groupdocs-conversion-cloud/groupdocs-conversion-cloud-go/models"
)

func ConvertNoteBySpecifyingFontSubstitution() {

	settings := models.ConvertSettings{
		Format:     "pdf",
		FilePath:   "Note/sample.one",
		OutputPath: "converted",
		LoadOptions: &models.NoteLoadOptions{
			Format: "one",
			FontSubstitutes: map[string]string{
				"Tahoma":          "Arial",
				"Times New Roman": "Arial",
			},
		},
	}

	result, _, err := config.Client.ConvertApi.ConvertDocument(config.Ctx, settings)

	if err != nil {
		fmt.Printf("ConvertNoteBySpecifyingFontSubstitution error: %v\n", err)
		return
	}

	fmt.Printf("Document converted successfully: %v\n", result[0].Url)
}
