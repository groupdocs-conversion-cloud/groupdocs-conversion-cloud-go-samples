package async

import (
	"fmt"
	"time"

	"github.com/groupdocs-conversion-cloud/groupdocs-conversion-cloud-go-samples/config"
	"github.com/groupdocs-conversion-cloud/groupdocs-conversion-cloud-go/models"
)

func ConvertToPdfAsync() {

	settings := models.ConvertSettings{
		Format:     "pdf",
		FilePath:   "WordProcessing/password-protected.docx",
		OutputPath: "converted",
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
		},
	}

	operationId, _, err := config.Client.AsyncApi.StartConvertAndSave(config.Ctx, settings)

	if err != nil {
		fmt.Printf("ConvertToPdfAsync error: %v\n", err)
		return
	}

	fmt.Printf("Operation ID: %v\n", operationId)

	for {
		time.Sleep(1 * time.Second)
		result, _, err := config.Client.AsyncApi.GetOperationStatus(config.Ctx, operationId)
		if err != nil {
			fmt.Printf("ConvertToPdfAsync error: %v\n", err)
			return
		}
		if result.Status == models.StatusEnumFinished {
			fmt.Printf("Document converted successfully: %v\n", result.Result[0].Url)
			break
		}
		if result.Status == models.StatusEnumFailed {
			fmt.Printf("Document converted failed: %v\n", result.Error_)
			break
		}
		fmt.Printf("Operation status: %v\n", result.Status)
	}
}
