package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Config 配置结构
type Config struct {
	YapiBaseURL  string `json:"yapi_base_url"`
	YapiToken    string `json:"yapi_token"`
	YapiUID      string `json:"yapi_uid"`
	ProjectID    int    `json:"project_id"`
	OutputFile   string `json:"output_file"`
	InsomniaFile string `json:"insomnia_file"`
	Incremental  bool   `json:"incremental"` // 新增：接口增量控制
}

// YapiListResponse Yapi 接口列表响应
type YapiListResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
	Data    struct {
		Count int             `json:"count"`
		Total int             `json:"total"`
		List  []YapiInterface `json:"list"`
	} `json:"data"`
}

// YapiInterface Yapi 接口信息
type YapiInterface struct {
	ID        int    `json:"_id"`
	Title     string `json:"title"`
	Path      string `json:"path"`
	Method    string `json:"method"`
	CatID     int    `json:"catid"`
	ProjectID int    `json:"project_id"`
	UID       int    `json:"uid"`
	AddTime   int64  `json:"add_time"`
	UpTime    int64  `json:"up_time"`
	Status    string `json:"status"`
}

// YapiProjectResponse Yapi 项目详情响应
type YapiProjectResponse struct {
	ErrCode int         `json:"errcode"`
	ErrMsg  string      `json:"errmsg"`
	Data    YapiProject `json:"data"`
}

// YapiProject Yapi 项目信息
type YapiProject struct {
	ID        int            `json:"_id"`
	Name      string         `json:"name"`
	BasePath  string         `json:"basepath"`
	ReqParams []YapiReqParam `json:"req_params"`
	Cat       []YapiCategory `json:"cat"`
}

// YapiReqParam 公共请求参数
type YapiReqParam struct {
	ID   string             `json:"_id"`
	Type string             `json:"type"`
	Name string             `json:"name"`
	Data []YapiReqParamData `json:"data"`
}

// YapiReqParamData 公共请求参数数据
type YapiReqParamData struct {
	Type     string `json:"type"`
	Desc     string `json:"desc"`
	Example  string `json:"example"`
	Required string `json:"required"`
	Name     string `json:"name"`
}

// YapiCategory Yapi 分类信息
type YapiCategory struct {
	ID        int    `json:"_id"`
	Name      string `json:"name"`
	ProjectID int    `json:"project_id"`
	Desc      string `json:"desc"`
	Index     int    `json:"index"`
}

// YapiListMenuResponse Yapi 菜单列表响应
type YapiListMenuResponse struct {
	ErrCode int              `json:"errcode"`
	ErrMsg  string           `json:"errmsg"`
	Data    []YapiMenuFolder `json:"data"`
}

// YapiMenuFolder Yapi 菜单文件夹
type YapiMenuFolder struct {
	ID        int    `json:"_id"`
	Name      string `json:"name"`
	ProjectID int    `json:"project_id"`
	Desc      string `json:"desc"`
	Index     int    `json:"index"`
}

// YapiDetailResponse Yapi 接口详情响应
type YapiDetailResponse struct {
	ErrCode int                 `json:"errcode"`
	ErrMsg  string              `json:"errmsg"`
	Data    YapiInterfaceDetail `json:"data"`
}

// YapiInterfaceDetail Yapi 接口详细信息
type YapiInterfaceDetail struct {
	ID           int             `json:"_id"`
	Title        string          `json:"title"`
	Path         string          `json:"path"`
	Method       string          `json:"method"`
	CatID        int             `json:"catid"`
	ReqHeaders   []YapiHeader    `json:"req_headers"`
	ReqQuery     []YapiParam     `json:"req_query"`
	ReqParams    []YapiParam     `json:"req_params"`
	ReqBodyType  string          `json:"req_body_type"`
	ReqBodyForm  []YapiFormParam `json:"req_body_form"`
	ReqBodyOther string          `json:"req_body_other"`
	ResBody      string          `json:"res_body"`
	ResBodyType  string          `json:"res_body_type"`
	Desc         string          `json:"desc"`
	Markdown     string          `json:"markdown"`
	AddTime      int64           `json:"add_time"`
	UpTime       int64           `json:"up_time"`
}

type YapiHeader struct {
	Name     string `json:"name"`
	Value    string `json:"value"`
	Required string `json:"required"`
	Desc     string `json:"desc"`
}

type YapiParam struct {
	Name     string `json:"name"`
	Value    string `json:"value"`
	Required string `json:"required"`
	Desc     string `json:"desc"`
	Example  string `json:"example"`
	Type     string `json:"type"`
}

type YapiFormParam struct {
	Name     string `json:"name"`
	Value    string `json:"value"`
	Type     string `json:"type"`
	Required string `json:"required"`
	Desc     string `json:"desc"`
}

// InsomniaExport Insomnia 导出格式
type InsomniaExport struct {
	Type         string             `json:"_type"`
	ExportFormat int                `json:"__export_format"`
	ExportDate   string             `json:"__export_date"`
	ExportSource string             `json:"__export_source"`
	Resources    []InsomniaResource `json:"resources"`
}

// InsomniaResource Insomnia 资源
type InsomniaResource struct {
	ID          string                 `json:"_id"`
	Type        string                 `json:"_type"`
	ParentID    string                 `json:"parentId"`
	Modified    int64                  `json:"modified"`
	Created     int64                  `json:"created"`
	Name        string                 `json:"name,omitempty"`
	Description string                 `json:"description,omitempty"`
	Environment map[string]interface{} `json:"environment,omitempty"`
	Scope       string                 `json:"scope,omitempty"`
	URL         string                 `json:"url,omitempty"`
	Method      string                 `json:"method,omitempty"`
	Body        *InsomniaBody          `json:"body,omitempty"`
	Parameters  []InsomniaParameter    `json:"parameters,omitempty"`
	Headers     []InsomniaHeader       `json:"headers,omitempty"`
}

type InsomniaBody struct {
	MimeType string                  `json:"mimeType"`
	Text     string                  `json:"text,omitempty"`
	Params   []InsomniaFormParameter `json:"params,omitempty"`
}

type InsomniaFormParameter struct {
	Name        string `json:"name"`
	Value       string `json:"value"`
	Description string `json:"description,omitempty"`
	Disabled    bool   `json:"disabled"`
	ID          string `json:"id"`
}

type InsomniaParameter struct {
	Name        string `json:"name"`
	Value       string `json:"value"`
	Description string `json:"description,omitempty"`
	Disabled    bool   `json:"disabled"`
	ID          string `json:"id"`
}

type InsomniaHeader struct {
	Name        string `json:"name"`
	Value       string `json:"value"`
	Description string `json:"description,omitempty"`
	Disabled    bool   `json:"disabled"`
	ID          string `json:"id"`
}

type InsomniaYAML struct {
	Type         string                   `yaml:"type"`
	Name         string                   `yaml:"name"`
	Meta         InsomniaYAMLMeta         `yaml:"meta"`
	Collection   []InsomniaYAMLCollection `yaml:"collection"`
	CookieJar    InsomniaYAMLCookieJar    `yaml:"cookieJar"`
	Environments InsomniaYAMLEnvironment  `yaml:"environments"`
}

type InsomniaYAMLMeta struct {
	ID          string `yaml:"id"`
	Created     int64  `yaml:"created"`
	Modified    int64  `yaml:"modified"`
	Description string `yaml:"description,omitempty"`
	IsPrivate   bool   `yaml:"isPrivate,omitempty"`
	SortKey     int64  `yaml:"sortKey,omitempty"`
}

type InsomniaYAMLCollection struct {
	Name       string                   `yaml:"name,omitempty"`
	Meta       InsomniaYAMLMeta         `yaml:"meta"`
	Children   []InsomniaYAMLCollection `yaml:"children,omitempty"`
	URL        string                   `yaml:"url,omitempty"`
	Method     string                   `yaml:"method,omitempty"`
	Body       *InsomniaYAMLBody        `yaml:"body,omitempty"`
	Headers    []InsomniaYAMLHeader     `yaml:"headers,omitempty"`
	Parameters []InsomniaYAMLParameter  `yaml:"parameters,omitempty"`
	Settings   map[string]interface{}   `yaml:"settings,omitempty"`
}

type InsomniaYAMLBody struct {
	MimeType string                  `yaml:"mimeType"`
	Text     string                  `yaml:"text,omitempty"`
	Params   []InsomniaYAMLParameter `yaml:"params,omitempty"`
}

type InsomniaYAMLHeader struct {
	Name        string `yaml:"name"`
	Value       string `yaml:"value"`
	Description string `yaml:"description,omitempty"`
	Disabled    bool   `yaml:"disabled"`
	ID          string `yaml:"id"`
}

type InsomniaYAMLParameter struct {
	Name        string `yaml:"name"`
	Value       string `yaml:"value"`
	Description string `yaml:"description,omitempty"`
	Disabled    bool   `yaml:"disabled"`
	ID          string `yaml:"id"`
}

type InsomniaYAMLCookieJar struct {
	Name string           `yaml:"name"`
	Meta InsomniaYAMLMeta `yaml:"meta"`
}

type InsomniaYAMLEnvironment struct {
	Name string                 `yaml:"name"`
	Meta InsomniaYAMLMeta       `yaml:"meta"`
	Data map[string]interface{} `yaml:"data"`
}

func main() {
	configFile := flag.String("config", "config.json", "配置文件路径")
	incremental := flag.Bool("incremental", false, "是否仅做接口增量新增（不更新已有接口）")
	flag.Parse()

	log.Println("🚀 Yapi2Insomnia 开始运行...")

	config, err := loadConfig(*configFile)
	if err != nil {
		log.Fatalf("❌ 加载配置文件失败: %v", err)
	}
	// 命令行参数优先级高于配置文件
	if *incremental {
		config.Incremental = true
	}

	log.Printf("📋 项目ID: %d\n", config.ProjectID)
	if config.Incremental {
		log.Println("🔄 增量模式已启用：将仅新增接口，保留已有接口")
	}

	client := createHTTPClient(config)

	// 获取项目详情（包含项目名称、分类信息、公共参数）
	log.Println("📦 获取项目详情...")
	projectInfo, err := fetchProjectDetail(client, config)
	if err != nil {
		log.Fatalf("❌ 获取项目详情失败: %v", err)
	}
	log.Printf("✅ 项目名称: %s\n", projectInfo.Name)
	log.Printf("✅ 成功获取 %d 个分类\n", len(projectInfo.Cat))

	// 获取所有接口列表
	log.Println("📡 获取接口列表...")
	interfaces, err := fetchAllInterfaces(client, config)
	if err != nil {
		log.Fatalf("❌ 获取接口列表失败: %v", err)
	}
	log.Printf("✅ 成功获取 %d 个接口\n", len(interfaces))

	// 读取已有的 Insomnia 文件（如果存在）
	var existingInsomnia *InsomniaYAML
	existingInterfaceIDs := make(map[int]bool)
	if config.InsomniaFile != "" {
		log.Printf("📥 读取已有的 Insomnia 文件: %s\n", config.InsomniaFile)
		existing, err := loadInsomniaYAML(config.InsomniaFile)
		if err != nil {
			log.Printf("⚠️  读取 Insomnia 文件失败: %v，将生成全新文件\n", err)
		} else {
			existingInsomnia = existing
			log.Printf("✅ 成功读取 Insomnia 文件\n")

			// 提取已存在接口的 ID
			extractExistingInterfaceIDs(existing, existingInterfaceIDs)
			log.Printf("📊 已存在 %d 个接口\n", len(existingInterfaceIDs))
		}
	}

	// 在增量模式下，过滤接口列表
	interfacesToFetch := interfaces
	if config.Incremental && len(existingInterfaceIDs) > 0 {
		filteredInterfaces := make([]YapiInterface, 0)
		skippedCount := 0

		for _, iface := range interfaces {
			if existingInterfaceIDs[iface.ID] {
				skippedCount++
				continue
			}
			filteredInterfaces = append(filteredInterfaces, iface)
		}

		interfacesToFetch = filteredInterfaces
		log.Printf("🔄 增量模式：跳过 %d 个已存在接口，需获取 %d 个新接口详情\n",
			skippedCount, len(interfacesToFetch))
	}

	// 获取接口详情
	log.Println("🔍 开始获取接口详情...")
	details := make([]YapiInterfaceDetail, 0, len(interfacesToFetch))
	for i, iface := range interfacesToFetch {
		log.Printf("  [%d/%d] %s %s\n", i+1, len(interfacesToFetch), iface.Method, iface.Title)
		detail, err := fetchInterfaceDetail(client, config, iface.ID)
		if err != nil {
			log.Printf("  ⚠️  获取失败 (ID: %d): %v\n", iface.ID, err)
			continue
		}
		details = append(details, detail)

		if i < len(interfacesToFetch)-1 {
			time.Sleep(100 * time.Millisecond)
		}
	}

	log.Printf("✅ 成功获取 %d 个接口详情\n", len(details))

	// 获取正确排序的分类列表
	log.Println("📁 获取分类列表...")
	categories, err := fetchListMenu(client, config)
	if err != nil {
		log.Printf("⚠️  获取分类列表失败: %v，将使用项目详情中的分类\n", err)
		categories = projectInfo.Cat
	} else {
		log.Printf("✅ 成功获取 %d 个分类（已按正确顺序排列）\n", len(categories))
	}

	// 转换为 Insomnia 格式
	log.Println("🔄 转换为 Insomnia 格式...")
	if existingInsomnia != nil {
		if config.Incremental {
			log.Println("🔄 增量模式：保留所有已有接口，添加新接口...")
		} else {
			log.Println("🔄 执行增量更新（保留 Insomnia 中已填写的参数值）...")
		}
	}
	insomniaData := convertToInsomniaYAML(details, projectInfo, categories, config, existingInsomnia)

	// 保存文件
	outputFile := config.OutputFile
	if outputFile == "" {
		outputFile = fmt.Sprintf("insomnia_export_%d.json", time.Now().Unix())
	}

	err = saveInsomniaFile(outputFile, insomniaData)
	if err != nil {
		log.Fatalf("❌ 保存文件失败: %v", err)
	}

	log.Printf("\n✅ 导出成功！\n")
	log.Printf("📄 文件: %s\n", outputFile)
	log.Printf("📊 统计: %d 个接口, %d 个分类\n", len(details), len(projectInfo.Cat))
	log.Println("\n💡 请使用 Insomnia 的 Import 功能导入此文件")
}

func loadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	var config Config
	err = json.Unmarshal(data, &config)
	if err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	return &config, nil
}

func createHTTPClient(_ *Config) *http.Client {
	return &http.Client{
		Timeout: 30 * time.Second,
	}
}

func fetchProjectDetail(client *http.Client, config *Config) (*YapiProject, error) {
	url := fmt.Sprintf("%s/api/project/get?id=%d", config.YapiBaseURL, config.ProjectID)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("User-Agent", "Mozilla/5.0")
	req.AddCookie(&http.Cookie{Name: "_yapi_token", Value: config.YapiToken})
	req.AddCookie(&http.Cookie{Name: "_yapi_uid", Value: config.YapiUID})

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result YapiProjectResponse
	err = json.Unmarshal(body, &result)
	if err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return nil, fmt.Errorf("API 返回错误: %s", result.ErrMsg)
	}

	return &result.Data, nil
}

func fetchAllInterfaces(client *http.Client, config *Config) ([]YapiInterface, error) {
	page := 1
	limit := 100
	var allInterfaces []YapiInterface

	for {
		url := fmt.Sprintf("%s/api/interface/list?page=%d&limit=%d&project_id=%d",
			config.YapiBaseURL, page, limit, config.ProjectID)

		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return nil, err
		}

		req.Header.Set("Accept", "application/json, text/plain, */*")
		req.Header.Set("User-Agent", "Mozilla/5.0")
		req.AddCookie(&http.Cookie{Name: "_yapi_token", Value: config.YapiToken})
		req.AddCookie(&http.Cookie{Name: "_yapi_uid", Value: config.YapiUID})

		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}

		body, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			return nil, err
		}

		var result YapiListResponse
		err = json.Unmarshal(body, &result)
		if err != nil {
			return nil, fmt.Errorf("解析响应失��: %w, body: %s", err, string(body))
		}

		if result.ErrCode != 0 {
			return nil, fmt.Errorf("API 返回错误: %s", result.ErrMsg)
		}

		allInterfaces = append(allInterfaces, result.Data.List...)

		if len(result.Data.List) < limit {
			break
		}
		page++
	}

	return allInterfaces, nil
}

func fetchInterfaceDetail(client *http.Client, config *Config, interfaceID int) (YapiInterfaceDetail, error) {
	url := fmt.Sprintf("%s/api/interface/get?id=%d", config.YapiBaseURL, interfaceID)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return YapiInterfaceDetail{}, err
	}

	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("User-Agent", "Mozilla/5.0")
	req.AddCookie(&http.Cookie{Name: "_yapi_token", Value: config.YapiToken})
	req.AddCookie(&http.Cookie{Name: "_yapi_uid", Value: config.YapiUID})

	resp, err := client.Do(req)
	if err != nil {
		return YapiInterfaceDetail{}, err
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return YapiInterfaceDetail{}, err
	}

	var result YapiDetailResponse
	err = json.Unmarshal(body, &result)
	if err != nil {
		return YapiInterfaceDetail{}, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return YapiInterfaceDetail{}, fmt.Errorf("API 返回错误: %s", result.ErrMsg)
	}

	return result.Data, nil
}

func fetchListMenu(client *http.Client, config *Config) ([]YapiCategory, error) {
	url := fmt.Sprintf("%s/api/interface/list_menu?project_id=%d", config.YapiBaseURL, config.ProjectID)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("User-Agent", "Mozilla/5.0")
	req.AddCookie(&http.Cookie{Name: "_yapi_token", Value: config.YapiToken})
	req.AddCookie(&http.Cookie{Name: "_yapi_uid", Value: config.YapiUID})

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result YapiListMenuResponse
	err = json.Unmarshal(body, &result)
	if err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return nil, fmt.Errorf("API 返回错误: %s", result.ErrMsg)
	}

	// 将 MenuFolder 转换为 Category 格式
	categories := make([]YapiCategory, len(result.Data))
	for i, folder := range result.Data {
		categories[i] = YapiCategory{
			ID:        folder.ID,
			Name:      folder.Name,
			ProjectID: folder.ProjectID,
			Desc:      folder.Desc,
			Index:     folder.Index,
		}
	}

	return categories, nil
}

func convertToInsomnia(details []YapiInterfaceDetail, projectInfo *YapiProject, config *Config) InsomniaExport {
	now := time.Now().Unix()
	workspaceID := "wrk_yapi_" + fmt.Sprintf("%d", config.ProjectID)

	// 构建环境变量，包含 base_url 和公共 headers
	environment := map[string]interface{}{
		"base_url": "https://your-api-domain.com",
	}

	// 添加公共 headers 到环境变量
	for _, reqParam := range projectInfo.ReqParams {
		if reqParam.Type == "req-headers" {
			for _, data := range reqParam.Data {
				// 只添加非 Content-Type 的 header
				if strings.ToLower(data.Name) != "content-type" {
					envKey := strings.ReplaceAll(data.Name, "-", "_")
					if data.Example != "" {
						environment[envKey] = data.Example
					} else {
						environment[envKey] = "your_" + envKey + "_here"
					}
				}
			}
		}
	}

	resources := []InsomniaResource{
		// Workspace
		{
			ID:          workspaceID,
			Type:        "workspace",
			ParentID:    "",
			Modified:    now,
			Created:     now,
			Name:        projectInfo.Name,
			Description: fmt.Sprintf("从 Yapi 导入 (项目ID: %d)", config.ProjectID),
			Scope:       "collection",
		},
		// Base Environment
		{
			ID:          "env_" + workspaceID,
			Type:        "environment",
			ParentID:    workspaceID,
			Modified:    now,
			Created:     now,
			Name:        "Base Environment",
			Environment: environment,
		},
	}

	// 按分类分组接口
	categoryMap := make(map[int][]YapiInterfaceDetail)
	for _, detail := range details {
		categoryMap[detail.CatID] = append(categoryMap[detail.CatID], detail)
	}

	// 按照分类顺序创建分类文件夹（不需要反转）
	for _, cat := range projectInfo.Cat {
		interfaces, exists := categoryMap[cat.ID]
		if !exists || len(interfaces) == 0 {
			continue
		}

		folderID := fmt.Sprintf("fld_cat_%d", cat.ID)

		// 创建分类文件夹
		resources = append(resources, InsomniaResource{
			ID:          folderID,
			Type:        "request_group",
			ParentID:    workspaceID,
			Modified:    now,
			Created:     now,
			Name:        cat.Name,
			Description: fmt.Sprintf("分类ID: %d", cat.ID),
			Environment: map[string]interface{}{},
		})

		// 创建接口请求
		for _, iface := range interfaces {
			reqID := fmt.Sprintf("req_yapi_%d", iface.ID)

			// 构建请求体
			var body *InsomniaBody
			if iface.ReqBodyType == "json" && iface.ReqBodyOther != "" {
				body = &InsomniaBody{
					MimeType: "application/json",
					Text:     iface.ReqBodyOther,
				}
			} else if iface.ReqBodyType == "form" && len(iface.ReqBodyForm) > 0 {
				formParams := make([]InsomniaFormParameter, 0, len(iface.ReqBodyForm))
				for i, f := range iface.ReqBodyForm {
					formParams = append(formParams, InsomniaFormParameter{
						Name:        f.Name,
						Value:       f.Value,
						Description: f.Desc,
						Disabled:    f.Required != "1",
						ID:          fmt.Sprintf("pair_%d", i),
					})
				}
				body = &InsomniaBody{
					MimeType: "application/x-www-form-urlencoded",
					Params:   formParams,
				}
			} else if iface.ReqBodyType == "raw" {
				body = &InsomniaBody{
					MimeType: "text/plain",
					Text:     iface.ReqBodyOther,
				}
			}

			// 构建 headers（使用环境变量，添加备注）
			headers := make([]InsomniaHeader, 0, len(iface.ReqHeaders))
			for i, h := range iface.ReqHeaders {
				headerValue := h.Value
				// 非 Content-Type 的 header 使用环境变量
				if strings.ToLower(h.Name) != "content-type" {
					envKey := strings.ReplaceAll(h.Name, "-", "_")
					headerValue = "{{ _." + envKey + " }}"
				}

				headers = append(headers, InsomniaHeader{
					Name:        h.Name,
					Value:       headerValue,
					Description: h.Desc,
					Disabled:    h.Required != "1",
					ID:          fmt.Sprintf("pair_%d", i),
				})
			}

			// 构建 query parameters（添加备注）
			parameters := make([]InsomniaParameter, 0, len(iface.ReqQuery))
			for i, q := range iface.ReqQuery {
				value := q.Value
				if value == "" {
					value = q.Example
				}
				parameters = append(parameters, InsomniaParameter{
					Name:        q.Name,
					Value:       value,
					Description: q.Desc,
					Disabled:    q.Required != "1",
					ID:          fmt.Sprintf("pair_%d", i),
				})
			}

			// 构建完整URL
			fullURL := "{{ _.base_url }}" + iface.Path

			// 构建描述信息
			description := iface.Desc
			if iface.Markdown != "" {
				description = iface.Markdown
			}
			if description == "" && iface.Desc != "" {
				description = iface.Desc
			}

			resources = append(resources, InsomniaResource{
				ID:          reqID,
				Type:        "request",
				ParentID:    folderID,
				Modified:    iface.UpTime,
				Created:     iface.AddTime,
				Name:        iface.Title,
				Description: description,
				URL:         fullURL,
				Method:      strings.ToUpper(iface.Method),
				Body:        body,
				Parameters:  parameters,
				Headers:     headers,
			})
		}
	}

	return InsomniaExport{
		Type:         "export",
		ExportFormat: 4,
		ExportDate:   time.Now().Format(time.RFC3339),
		ExportSource: "yapi2insomnia.v1.0",
		Resources:    resources,
	}
}

func saveInsomniaFile(filename string, data interface{}) error {
	// 根据文件扩展名判断保存格式
	if strings.HasSuffix(filename, ".yaml") || strings.HasSuffix(filename, ".yml") {
		// 保存为 YAML 格式
		if yamlData, ok := data.(*InsomniaYAML); ok {
			return saveInsomniaYAML(filename, yamlData)
		}
		// 如果传入的是 InsomniaExport 格式，需要提示用户
		return fmt.Errorf("输出文件是 YAML 格式，但数据格式不匹配")
	}

	// 保存为 JSON 格式
	if yamlData, ok := data.(*InsomniaYAML); ok {
		// 将 YAML 格式转换为 JSON 格式
		jsonData := convertYAMLToJSON(yamlData)
		jsonBytes, err := json.MarshalIndent(jsonData, "", "  ")
		if err != nil {
			return err
		}
		return os.WriteFile(filename, jsonBytes, 0644)
	}

	if jsonData, ok := data.(InsomniaExport); ok {
		jsonBytes, err := json.MarshalIndent(jsonData, "", "  ")
		if err != nil {
			return err
		}
		return os.WriteFile(filename, jsonBytes, 0644)
	}

	return fmt.Errorf("不支持的数据格式")
}

func loadInsomniaYAML(filename string) (*InsomniaYAML, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("读取文件失败: %w", err)
	}

	var insomnia InsomniaYAML
	err = yaml.Unmarshal(data, &insomnia)
	if err != nil {
		return nil, fmt.Errorf("解析 YAML 失败: %w", err)
	}

	return &insomnia, nil
}

func saveInsomniaYAML(filename string, data *InsomniaYAML) error {
	yamlData, err := yaml.Marshal(data)
	if err != nil {
		return fmt.Errorf("生成 YAML 失败: %w", err)
	}

	return os.WriteFile(filename, yamlData, 0644)
}

// extractExistingInterfaceIDs 从 Insomnia YAML 中提取已存在的接口 ID
func extractExistingInterfaceIDs(insomnia *InsomniaYAML, result map[int]bool) {
	for i := range insomnia.Collection {
		extractInterfaceIDsFromCollection(&insomnia.Collection[i], result)
	}
}

// extractInterfaceIDsFromCollection 递归提取接口 ID
func extractInterfaceIDsFromCollection(collection *InsomniaYAMLCollection, result map[int]bool) {
	// 如果是请求，提取 ID
	if collection.URL != "" && strings.HasPrefix(collection.Meta.ID, "req_yapi_") {
		// 从 ID 中提取 Yapi 接口 ID（格式：req_yapi_123）
		idStr := strings.TrimPrefix(collection.Meta.ID, "req_yapi_")
		var yapiID int
		if _, err := fmt.Sscanf(idStr, "%d", &yapiID); err == nil {
			result[yapiID] = true
		}
	}

	// 递归处理子项
	for i := range collection.Children {
		extractInterfaceIDsFromCollection(&collection.Children[i], result)
	}
}

// extractExistingRequests 提取已存在的请求映射
func extractExistingRequests(collection *InsomniaYAMLCollection, result map[string]*InsomniaYAMLCollection) {
	// 如果是请求
	if collection.URL != "" {
		// 使用 ID 作为 key
		result[collection.Meta.ID] = collection

		// 同时使用 Method|URL 作为 key
		key := collection.Method + "|" + collection.URL
		result[key] = collection
	}

	// 递归处理子项
	for i := range collection.Children {
		extractExistingRequests(&collection.Children[i], result)
	}
}

// buildYAMLRequest 构建 YAML 格式的请求
func buildYAMLRequest(iface YapiInterfaceDetail, reqID string, folderSortKey int64) InsomniaYAMLCollection {
	now := time.Now().UnixMilli()

	// 构建请求体
	var body *InsomniaYAMLBody
	if iface.ReqBodyType == "json" && iface.ReqBodyOther != "" {
		body = &InsomniaYAMLBody{
			MimeType: "application/json",
			Text:     iface.ReqBodyOther,
		}
	} else if iface.ReqBodyType == "form" && len(iface.ReqBodyForm) > 0 {
		formParams := make([]InsomniaYAMLParameter, 0, len(iface.ReqBodyForm))
		for i, f := range iface.ReqBodyForm {
			formParams = append(formParams, InsomniaYAMLParameter{
				Name:        f.Name,
				Value:       f.Value,
				Description: f.Desc,
				Disabled:    f.Required != "1",
				ID:          fmt.Sprintf("pair_%d", i),
			})
		}
		body = &InsomniaYAMLBody{
			MimeType: "application/x-www-form-urlencoded",
			Params:   formParams,
		}
	} else if iface.ReqBodyType == "raw" {
		body = &InsomniaYAMLBody{
			MimeType: "text/plain",
			Text:     iface.ReqBodyOther,
		}
	}

	// 构建 headers
	headers := make([]InsomniaYAMLHeader, 0, len(iface.ReqHeaders))
	for i, h := range iface.ReqHeaders {
		headerValue := h.Value
		if strings.ToLower(h.Name) != "content-type" {
			envKey := strings.ReplaceAll(h.Name, "-", "_")
			headerValue = "{{ _." + envKey + " }}"
		}

		headers = append(headers, InsomniaYAMLHeader{
			Name:        h.Name,
			Value:       headerValue,
			Description: h.Desc,
			Disabled:    h.Required != "1",
			ID:          fmt.Sprintf("pair_%d", i),
		})
	}

	// 构建 query parameters
	parameters := make([]InsomniaYAMLParameter, 0, len(iface.ReqQuery))
	for i, q := range iface.ReqQuery {
		value := q.Value
		if value == "" {
			value = q.Example
		}
		parameters = append(parameters, InsomniaYAMLParameter{
			Name:        q.Name,
			Value:       value,
			Description: q.Desc,
			Disabled:    q.Required != "1",
			ID:          fmt.Sprintf("pair_%d", i),
		})
	}

	// 构建描述
	description := iface.Desc
	if iface.Markdown != "" {
		description = iface.Markdown
	}

	return InsomniaYAMLCollection{
		Name:       iface.Title,
		URL:        "{{ _.base_url }}" + iface.Path,
		Method:     strings.ToUpper(iface.Method),
		Body:       body,
		Headers:    headers,
		Parameters: parameters,
		Meta: InsomniaYAMLMeta{
			ID:          reqID,
			Created:     now,
			Modified:    now,
			Description: description,
			SortKey:     folderSortKey,
		},
	}
}

// buildYAMLRequestWithMerge 构建 YAML 请求并合并已存在的参数值
func buildYAMLRequestWithMerge(iface YapiInterfaceDetail, reqID string, folderSortKey int64, existing *InsomniaYAMLCollection) InsomniaYAMLCollection {
	// 先构建新请求
	newRequest := buildYAMLRequest(iface, reqID, folderSortKey)

	// 保留已存在的 Created 时间
	if existing.Meta.Created > 0 {
		newRequest.Meta.Created = existing.Meta.Created
	}

	// 合并 Headers（保留用户填写的值）
	if len(existing.Headers) > 0 {
		headerMap := make(map[string]InsomniaYAMLHeader)
		for _, h := range existing.Headers {
			headerMap[h.Name] = h
		}

		for i := range newRequest.Headers {
			if existingHeader, exists := headerMap[newRequest.Headers[i].Name]; exists {
				// 保留用户的值和禁用状态
				if existingHeader.Value != "" && existingHeader.Value != newRequest.Headers[i].Value {
					newRequest.Headers[i].Value = existingHeader.Value
				}
				newRequest.Headers[i].Disabled = existingHeader.Disabled
			}
		}
	}

	// 合并 Parameters（保留用户填写的值）
	if len(existing.Parameters) > 0 {
		paramMap := make(map[string]InsomniaYAMLParameter)
		for _, p := range existing.Parameters {
			paramMap[p.Name] = p
		}

		for i := range newRequest.Parameters {
			if existingParam, exists := paramMap[newRequest.Parameters[i].Name]; exists {
				// 保留用户的值和禁用状态
				if existingParam.Value != "" && existingParam.Value != newRequest.Parameters[i].Value {
					newRequest.Parameters[i].Value = existingParam.Value
				}
				newRequest.Parameters[i].Disabled = existingParam.Disabled
			}
		}
	}

	// 合并 Body（保留用户修改的内容）
	if existing.Body != nil && newRequest.Body != nil {
		if existing.Body.MimeType == newRequest.Body.MimeType {
			// JSON 或 Raw 类型，保留用户修改的文本
			if existing.Body.Text != "" && existing.Body.Text != newRequest.Body.Text {
				newRequest.Body.Text = existing.Body.Text
			}

			// Form 类型，合并参数
			if len(existing.Body.Params) > 0 && len(newRequest.Body.Params) > 0 {
				paramMap := make(map[string]InsomniaYAMLParameter)
				for _, p := range existing.Body.Params {
					paramMap[p.Name] = p
				}

				for i := range newRequest.Body.Params {
					if existingParam, exists := paramMap[newRequest.Body.Params[i].Name]; exists {
						if existingParam.Value != "" && existingParam.Value != newRequest.Body.Params[i].Value {
							newRequest.Body.Params[i].Value = existingParam.Value
						}
						newRequest.Body.Params[i].Disabled = existingParam.Disabled
					}
				}
			}
		}
	}

	return newRequest
}

// addUserCreatedRequests 添加用户在 Insomnia 中手动创建的请求
func addUserCreatedRequests(existing *InsomniaYAMLCollection, target *InsomniaYAMLCollection, addedRequests map[string]bool, targetFolderID string) {
	// 检查是否是目标文件夹
	if existing.Meta.ID != targetFolderID {
		// 递归查找
		for i := range existing.Children {
			addUserCreatedRequests(&existing.Children[i], target, addedRequests, targetFolderID)
		}
		return
	}

	// 找到目标文件夹，添加用户创建的请求
	for i := range existing.Children {
		child := &existing.Children[i]
		if child.URL != "" {
			key := child.Method + "|" + child.URL

			// 如果不是 Yapi 接口（不是以 req_yapi_ 开头）或者没有被添加过
			if !strings.HasPrefix(child.Meta.ID, "req_yapi_") && !addedRequests[key] {
				// 这是用户手动创建的接口，保留它
				target.Children = append(target.Children, *child)
				addedRequests[key] = true
			}
		}
	}
}

func convertToInsomniaYAML(details []YapiInterfaceDetail, projectInfo *YapiProject, categories []YapiCategory, config *Config, existing *InsomniaYAML) *InsomniaYAML {
	now := time.Now().UnixMilli()
	workspaceID := "wrk_yapi_" + fmt.Sprintf("%d", config.ProjectID)

	// 如果有已存在的文件，使用其 ID 和部分配置
	if existing != nil {
		workspaceID = existing.Meta.ID
	}

	// 构建环境变量
	environment := map[string]interface{}{
		"base_url": "https://your-api-domain.com",
	}

	// 添加公共 headers 到环境变量
	for _, reqParam := range projectInfo.ReqParams {
		if reqParam.Type == "req-headers" {
			for _, data := range reqParam.Data {
				if strings.ToLower(data.Name) != "content-type" {
					envKey := strings.ReplaceAll(data.Name, "-", "_")
					if data.Example != "" {
						environment[envKey] = data.Example
					} else {
						environment[envKey] = "your_" + envKey + "_here"
					}
				}
			}
		}
	}

	// 如果有已存在的环境变量，合并它们
	if existing != nil && existing.Environments.Data != nil {
		for k, v := range existing.Environments.Data {
			if _, exists := environment[k]; !exists {
				environment[k] = v
			} else if k != "base_url" {
				// 保留用户修改的值
				environment[k] = v
			}
		}
	}

	// 创建已存在接口的映射（用于保留参数值）
	existingRequests := make(map[string]*InsomniaYAMLCollection)
	if existing != nil {
		for i := range existing.Collection {
			extractExistingRequests(&existing.Collection[i], existingRequests)
		}
	}

	// 按分类分组接口
	categoryMap := make(map[int][]YapiInterfaceDetail)
	for _, detail := range details {
		categoryMap[detail.CatID] = append(categoryMap[detail.CatID], detail)
	}

	// 构建分类集合
	collection := make([]InsomniaYAMLCollection, 0)
	baseSortKey := -now

	for _, cat := range categories {
		folderID := fmt.Sprintf("fld_cat_%d", cat.ID)

		// 如果是增量模式且存在原有文件，先从原有文件中查找该分类
		var folder InsomniaYAMLCollection
		existingFolder := findExistingFolder(existing, folderID)

		if existingFolder != nil {
			// 使用已存在的文件夹（保留其所有属性）
			folder = *existingFolder
			log.Printf("📁 保留已有分类: %s (ID: %d)\n", cat.Name, cat.ID)
		} else {
			// 创建新文件夹
			folder = InsomniaYAMLCollection{
				Name: cat.Name,
				Meta: InsomniaYAMLMeta{
					ID:          folderID,
					Created:     now,
					Modified:    now,
					Description: fmt.Sprintf("分类ID: %d", cat.ID),
					SortKey:     baseSortKey,
				},
				Children: make([]InsomniaYAMLCollection, 0),
			}
			baseSortKey += 10000
		}

		// 在增量模式下，如果文件夹已存在，保留其所有子项
		if config.Incremental && existingFolder != nil {
			// 统计已有接口数量
			existingCount := countRequests(existingFolder)
			log.Printf("  📊 分类 '%s' 已有 %d 个接口\n", cat.Name, existingCount)

			// 添加新接口
			interfaces := categoryMap[cat.ID]
			if len(interfaces) > 0 {
				folderSortKey := folder.Meta.SortKey
				newCount := 0

				for _, iface := range interfaces {
					reqID := fmt.Sprintf("req_yapi_%d", iface.ID)

					// 检查接口是否已存在
					if _, exists := existingRequests[reqID]; !exists {
						request := buildYAMLRequest(iface, reqID, folderSortKey)
						folder.Children = append(folder.Children, request)
						newCount++
						log.Printf("    ➕ 新增接口: %s %s\n", iface.Method, iface.Title)
					}
				}

				if newCount > 0 {
					log.Printf("  ✅ 分类 '%s' 新增 %d 个接口\n", cat.Name, newCount)
				}
			}
		} else {
			// 非增量模式或文件夹不存在：正常处理
			interfaces := categoryMap[cat.ID]
			if len(interfaces) == 0 && existingFolder == nil {
				continue // 跳过空分类
			}

			if len(interfaces) > 0 || existingFolder != nil {
				if existingFolder == nil {
					folder.Children = make([]InsomniaYAMLCollection, 0)
				}

				folderSortKey := folder.Meta.SortKey
				addedRequests := make(map[string]bool)

				for _, iface := range interfaces {
					reqID := fmt.Sprintf("req_yapi_%d", iface.ID)
					requestURL := "{{ _.base_url }}" + iface.Path
					requestMethod := strings.ToUpper(iface.Method)
					key := requestMethod + "|" + requestURL

					var existingReq *InsomniaYAMLCollection
					if req, exists := existingRequests[key]; exists {
						existingReq = req
					} else if req, exists := existingRequests[reqID]; exists {
						existingReq = req
					}

					var request InsomniaYAMLCollection
					if existingReq != nil {
						request = buildYAMLRequestWithMerge(iface, reqID, folderSortKey, existingReq)
					} else {
						request = buildYAMLRequest(iface, reqID, folderSortKey)
					}
					folder.Children = append(folder.Children, request)
					addedRequests[key] = true
				}

				// 保留用户新增的接口
				if existing != nil {
					for i := range existing.Collection {
						addUserCreatedRequests(&existing.Collection[i], &folder, addedRequests, folderID)
					}
				}
			}
		}

		collection = append(collection, folder)
	}

	// 构建完整的 YAML 结构
	result := &InsomniaYAML{
		Type: "collection.insomnia.rest/5.0",
		Name: projectInfo.Name,
		Meta: InsomniaYAMLMeta{
			ID:          workspaceID,
			Created:     now,
			Modified:    now,
			Description: "",
		},
		Collection: collection,
		CookieJar: InsomniaYAMLCookieJar{
			Name: "Default Jar",
			Meta: InsomniaYAMLMeta{
				ID:       "jar_" + workspaceID,
				Created:  now,
				Modified: now,
			},
		},
		Environments: InsomniaYAMLEnvironment{
			Name: "Base Environment",
			Meta: InsomniaYAMLMeta{
				ID:       "env_" + workspaceID,
				Created:  now,
				Modified: now,
			},
			Data: environment,
		},
	}

	return result
}

// findExistingFolder 在已存在的 Insomnia 文件中查找指定 ID 的文件夹
func findExistingFolder(existing *InsomniaYAML, folderID string) *InsomniaYAMLCollection {
	if existing == nil {
		return nil
	}

	for i := range existing.Collection {
		if existing.Collection[i].Meta.ID == folderID {
			return &existing.Collection[i]
		}
	}

	return nil
}

// countRequests 统计文件夹中的请求数量
func countRequests(folder *InsomniaYAMLCollection) int {
	count := 0
	for i := range folder.Children {
		if folder.Children[i].URL != "" {
			count++
		}
	}
	return count
}

func convertYAMLToJSON(yamlData *InsomniaYAML) InsomniaExport {
	// 将 YAML 格式转换为 JSON 格式（用于兼容性）
	resources := []InsomniaResource{
		{
			ID:          yamlData.Meta.ID,
			Type:        "workspace",
			ParentID:    "",
			Modified:    yamlData.Meta.Modified / 1000,
			Created:     yamlData.Meta.Created / 1000,
			Name:        yamlData.Name,
			Description: yamlData.Meta.Description,
			Scope:       "collection",
		},
		{
			ID:          yamlData.Environments.Meta.ID,
			Type:        "environment",
			ParentID:    yamlData.Meta.ID,
			Modified:    yamlData.Environments.Meta.Modified / 1000,
			Created:     yamlData.Environments.Meta.Created / 1000,
			Name:        yamlData.Environments.Name,
			Environment: yamlData.Environments.Data,
		},
	}

	// 转换 collection
	for _, folder := range yamlData.Collection {
		resources = append(resources, convertYAMLCollectionToJSON(folder, yamlData.Meta.ID)...)
	}

	return InsomniaExport{
		Type:         "export",
		ExportFormat: 4,
		ExportDate:   time.Now().Format(time.RFC3339),
		ExportSource: "yapi2insomnia.v1.0",
		Resources:    resources,
	}
}

func convertYAMLCollectionToJSON(collection InsomniaYAMLCollection, parentID string) []InsomniaResource {
	resources := make([]InsomniaResource, 0)

	if collection.URL != "" {
		// 这是一个请求
		resource := InsomniaResource{
			ID:          collection.Meta.ID,
			Type:        "request",
			ParentID:    parentID,
			Modified:    collection.Meta.Modified,
			Created:     collection.Meta.Created,
			Name:        collection.Name,
			Description: collection.Meta.Description,
			URL:         collection.URL,
			Method:      collection.Method,
		}

		// 转换 body
		if collection.Body != nil {
			resource.Body = &InsomniaBody{
				MimeType: collection.Body.MimeType,
				Text:     collection.Body.Text,
			}
			if len(collection.Body.Params) > 0 {
				params := make([]InsomniaFormParameter, len(collection.Body.Params))
				for i, p := range collection.Body.Params {
					params[i] = InsomniaFormParameter{
						Name:        p.Name,
						Value:       p.Value,
						Description: p.Description,
						Disabled:    p.Disabled,
						ID:          p.ID,
					}
				}
				resource.Body.Params = params
			}
		}

		// 转换 headers
		if len(collection.Headers) > 0 {
			headers := make([]InsomniaHeader, len(collection.Headers))
			for i, h := range collection.Headers {
				headers[i] = InsomniaHeader{
					Name:        h.Name,
					Value:       h.Value,
					Description: h.Description,
					Disabled:    h.Disabled,
					ID:          h.ID,
				}
			}
			resource.Headers = headers
		}

		// 转换 parameters
		if len(collection.Parameters) > 0 {
			parameters := make([]InsomniaParameter, len(collection.Parameters))
			for i, p := range collection.Parameters {
				parameters[i] = InsomniaParameter{
					Name:        p.Name,
					Value:       p.Value,
					Description: p.Description,
					Disabled:    p.Disabled,
					ID:          p.ID,
				}
			}
			resource.Parameters = parameters
		}

		resources = append(resources, resource)
	} else {
		// 这是一个文件夹
		resource := InsomniaResource{
			ID:          collection.Meta.ID,
			Type:        "request_group",
			ParentID:    parentID,
			Modified:    collection.Meta.Modified,
			Created:     collection.Meta.Created,
			Name:        collection.Name,
			Description: collection.Meta.Description,
			Environment: map[string]interface{}{},
		}
		resources = append(resources, resource)

		// 递归转换子项
		for _, child := range collection.Children {
			resources = append(resources, convertYAMLCollectionToJSON(child, collection.Meta.ID)...)
		}
	}

	return resources
}

func importYAMLFile(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("读取 YAML 文件失败: %w", err)
	}

	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, fmt.Errorf("解析 YAML 文件失败: %w", err)
	}

	return &config, nil
}

func updateInsomniaFile(filename string, data InsomniaExport) error {
	existingData, err := os.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("读取现有文件失败: %w", err)
	}

	var existingExport InsomniaExport
	err = json.Unmarshal(existingData, &existingExport)
	if err != nil {
		return fmt.Errorf("解析现有文件失败: %w", err)
	}

	// 合并资源，避免覆盖手动修改的接口
	resourceMap := make(map[string]InsomniaResource)
	for _, resource := range existingExport.Resources {
		resourceMap[resource.ID] = resource
	}

	for _, newResource := range data.Resources {
		if _, exists := resourceMap[newResource.ID]; !exists {
			resourceMap[newResource.ID] = newResource
		}
	}

	// 转换回切片
	mergedResources := make([]InsomniaResource, 0, len(resourceMap))
	for _, resource := range resourceMap {
		mergedResources = append(mergedResources, resource)
	}

	existingExport.Resources = mergedResources

	// 保存更新后的文件
	jsonData, err := json.MarshalIndent(existingExport, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化更新后的数据失败: %w", err)
	}

	return os.WriteFile(filename, jsonData, 0644)
}

func importYapiData(config *Config) error {
	client := createHTTPClient(config)

	// 获取项目详情（包含项目名称、分类信息、公共参数）
	log.Println("📦 获取项目详情...")
	projectInfo, err := fetchProjectDetail(client, config)
	if err != nil {
		return fmt.Errorf("获取项目详情失败: %w", err)
	}

	// 获取所有接口列表
	log.Println("📡 获取接口列表...")
	interfaces, err := fetchAllInterfaces(client, config)
	if err != nil {
		return fmt.Errorf("获取接口列表失败: %w", err)
	}

	// 获取接口详情
	log.Println("🔍 开始获取接口详情...")
	details := make([]YapiInterfaceDetail, 0, len(interfaces))
	for i, iface := range interfaces {
		log.Printf("  [%d/%d] %s %s\n", i+1, len(interfaces), iface.Method, iface.Title)
		detail, err := fetchInterfaceDetail(client, config, iface.ID)
		if err != nil {
			log.Printf("  ⚠️  获取失败 (ID: %d): %v\n", iface.ID, err)
			continue
		}
		details = append(details, detail)

		if i < len(interfaces)-1 {
			time.Sleep(100 * time.Millisecond)
		}
	}

	// 转换为 Insomnia 格式
	log.Println("🔄 转换为 Insomnia 格式...")
	insomniaData := convertToInsomnia(details, projectInfo, config)

	// 保存文件
	outputFile := config.OutputFile
	if outputFile == "" {
		outputFile = fmt.Sprintf("insomnia_export_%d.json", time.Now().Unix())
	}

	err = saveInsomniaFile(outputFile, insomniaData)
	if err != nil {
		return fmt.Errorf("保存文件失败: %w", err)
	}

	log.Printf("\n✅ 导出成功！\n")
	log.Printf("📄 文件: %s\n", outputFile)
	log.Printf("📊 统计: %d 个接口, %d 个分类\n", len(details), len(projectInfo.Cat))
	log.Println("\n💡 请使用 Insomnia 的 Import 功能导入此文件")

	return nil
}
