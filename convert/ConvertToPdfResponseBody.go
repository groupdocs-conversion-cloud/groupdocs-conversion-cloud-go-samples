package convert

import (
	"fmt"

	"github.com/groupdocs-conversion-cloud/groupdocs-conversion-cloud-go-samples/config"
	"github.com/groupdocs-conversion-cloud/groupdocs-conversion-cloud-go/models"
)

func ConvertToPdfResponseBody() {

	settings := models.ConvertSettings{
		Format:   "pdf",
		FilePath: "WordProcessing/four-pages.docx",
		LoadOptions: &models.WordProcessingLoadOptions{
			Password: "password",
		},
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
			PageSize:             models.PageSizeEnumA4,
		},
	}

	result, _, err := config.Client.ConvertApi.ConvertDocumentDownload(config.Ctx, settings)

	if err != nil {
		fmt.Printf("ConvertToPdfResponseBody error: %v\n", err)
		return
	}

	fi, _ := result.Stat()

	fmt.Printf("Document converted successfully: %v\n", fi.Size())
}
