package convert

import (
	"fmt"

	"github.com/groupdocs-conversion-cloud/groupdocs-conversion-cloud-go-samples/config"
	"github.com/groupdocs-conversion-cloud/groupdocs-conversion-cloud-go/models"
)

func ConvertToPdf() {

	settings := models.ConvertSettings{
		Format:     "pdf",
		FilePath:   "WordProcessing/four-pages.docx",
		OutputPath: "converted",
		ConvertOptions: &models.PdfConvertOptions{
			CenterWindow:         models.PtrBool(true),
			CompressImages:       models.PtrBool(false),
			DisplayDocTitle:      models.PtrBool(true),
			Dpi:                  models.PtrInt32(1024),
			FitWindow:            models.PtrBool(false),
			FromPage:             models.PtrInt32(1),
			Grayscale:            models.PtrBool(false),
			ImageQuality:         models.PtrInt32(100),
			Linearize:            models.PtrBool(false),
			MarginTop:            models.PtrInt32(5),
			MarginLeft:           models.PtrInt32(5),
			Password:             "password",
			UnembedFonts:         models.PtrBool(true),
			RemoveUnusedStreams:  models.PtrBool(true),
			RemoveUnusedObjects:  models.PtrBool(true),
			RemovePdfaCompliance: models.PtrBool(false),
		},
	}

	result, _, err := config.Client.ConvertApi.ConvertDocument(config.Ctx, settings)

	if err != nil {
		fmt.Printf("ConvertToPdf error: %v\n", err)
		return
	}

	fmt.Printf("Document converted successfully: %v\n", result[0].Url)
}
