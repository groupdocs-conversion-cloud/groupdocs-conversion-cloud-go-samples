package email

import (
	"fmt"

	"github.com/groupdocs-conversion-cloud/groupdocs-conversion-cloud-go-samples/config"
	"github.com/groupdocs-conversion-cloud/groupdocs-conversion-cloud-go/models"
)

func ConvertEmailWithAlteringFieldsVisibility() {

	settings := models.ConvertSettings{
		Format:     "pdf",
		FilePath:   "Email/sample.msg",
		OutputPath: "converted",
		LoadOptions: &models.EmailLoadOptions{
			Format:                  "msg",
			DisplayHeader:           models.PtrBool(false),
			DisplayFromEmailAddress: models.PtrBool(false),
			DisplayToEmailAddress:   models.PtrBool(false),
			DisplayCcEmailAddress:   models.PtrBool(false),
			DisplayBccEmailAddress:  models.PtrBool(false),
		},
	}

	result, _, err := config.Client.ConvertApi.ConvertDocument(config.Ctx, settings)

	if err != nil {
		fmt.Printf("ConvertEmailWithAlteringFieldsVisibility error: %v\n", err)
		return
	}

	fmt.Printf("Document converted successfully: %v\n", result[0].Url)
}
