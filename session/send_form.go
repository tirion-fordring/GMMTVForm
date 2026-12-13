package session

import (
	"GMMTVForm/common"
	"GMMTVForm/model"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/wangluozhe/requests/url"
)

// SendFormParams is the JSON body submitted to the event form endpoint.
type SendFormParams struct {
	CaptchaToken   string `json:"captcha_token"`
	EventID        int    `json:"event_id"`
	IdentityTypeID int    `json:"identity_type_id"`
	IdentityValue  string `json:"identity_value"`
	InputFirstName string `json:"input_first_name"`
	InputLastName  string `json:"input_last_name"`
	Phone          string `json:"phone"`
	RoundID        int    `json:"round_id"`
	TicketRef      string `json:"ticket_ref"`
}

// SendForm submits the event form for every user concurrently.
func SendForm(ctx context.Context, usersInfo *model.UsersInfo, captchaToken string) error {
	if usersInfo == nil {
		return fmt.Errorf("users info is nil")
	}

	template := common.GetHeader("form")
	if template == nil {
		return fmt.Errorf("读取表单请求头配置失败")
	}

	params := SendFormParams{
		CaptchaToken:   captchaToken,
		EventID:        5,
		IdentityTypeID: 2,
		IdentityValue:  "E1231231",
		InputFirstName: "Dannie",
		InputLastName:  "Zhang",
		Phone:          "13311041345",
		RoundID:        9,
		TicketRef:      "1212312",
	}

	params1 := SendFormParams{
		CaptchaToken:   captchaToken,
		EventID:        5,
		IdentityTypeID: 2,
		IdentityValue:  "E4378461",
		InputFirstName: "Dannie1",
		InputLastName:  "Zhang",
		Phone:          "14325344368",
		RoundID:        9,
		TicketRef:      "907765354",
	}
	errs := make([]error, len(usersInfo.Users))
	var wg sync.WaitGroup
	for i, user := range usersInfo.Users {
		wg.Add(1)
		go func(i int, user *model.User) {
			defer wg.Done()
			if i == 0 {
				errs[i] = sendFormForUser(ctx, user, template, params)
			} else {
				errs[i] = sendFormForUser(ctx, user, template, params1)
			}

		}(i, user)
	}
	wg.Wait()

	return errors.Join(errs...)
}

func sendFormForUser(ctx context.Context, user *model.User, template map[string]string, params SendFormParams) error {
	if user == nil || user.Session == nil {
		return fmt.Errorf("用户 Session 未初始化")
	}
	if user.AccessToken == "" {
		return fmt.Errorf("[用户 %s] 缺少 access token，无法提交表单", user.Email)
	}

	// Start from the captured browser headers, then replace the per-account
	// credentials and referer so the template values are never sent.
	headers := make(map[string]string, len(template)+4)
	for name, value := range template {
		headers[name] = value
	}
	bearer := "Bearer " + user.AccessToken
	headers["authorization"] = bearer
	headers["x-access-token"] = user.AccessToken
	headers["x-member-authorization"] = bearer
	headers["referer"] = common.FormPageURL

	reqCtx, cancel := context.WithTimeout(ctx, common.AuthRequestTimeout)
	defer cancel()

	req := url.NewRequest()
	req.Json = params
	req.Headers = requestHeaders(headers, user.Session)
	resp, err := doRequest(reqCtx, user.Session, http.MethodPost, common.SendFormURL, req)
	if err != nil {
		return fmt.Errorf("[用户 %s] 提交表单请求失败: %w", user.Email, err)
	}
	if !isSuccess(resp) {
		return fmt.Errorf("[用户 %s] 提交表单返回 HTTP %d: %s", user.Email, resp.StatusCode, string(resp.Content))
	}

	log.Printf("[用户 %s] 提交表单成功: %s", user.Email, string(resp.Content))
	return nil
}
