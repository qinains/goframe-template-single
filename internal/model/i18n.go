package model

// TranslationImportInput 翻译导入输入
type TranslationImportInput struct {
	Language string             `json:"language" v:"required|length:2,10#语言不能为空|语言长度必须为2-10位"`
	Module   string             `json:"module" v:"required|length:2,50#模块不能为空|模块长度必须为2-50位"`
	Data     []TranslationInput `json:"data" v:"required#翻译数据不能为空"`
}

// TranslationInput 翻译输入
type TranslationInput struct {
	Language    string `json:"language" v:"required|length:2,10#语言不能为空|语言长度必须为2-10位"`
	Module      string `json:"module" v:"required|length:2,50#模块不能为空|模块长度必须为2-50位"`
	Key         string `json:"key" v:"required|length:2,200#翻译键不能为空|翻译键长度必须为2-200位"`
	Value       string `json:"value" v:"required|length:1,2000#翻译值不能为空|翻译值长度必须为1-2000位"`
	Description string `json:"description"`
}

// TranslationDeleteInput 翻译删除输入
type TranslationDeleteInput struct {
	Id       uint64 `json:"id"`
	Language string `json:"language" v:"required|length:2,10#语言不能为空|语言长度必须为2-10位"`
	Module   string `json:"module" v:"required|length:2,50#模块不能为空|模块长度必须为2-50位"`
	Key      string `json:"key" v:"required|length:2,200#翻译键不能为空|翻译键长度必须为2-200位"`
}

// TranslationListInput 翻译列表查询输入
type TranslationListInput struct {
	Language string `json:"language" v:"length:2,10#语言长度必须为2-10位"`
	Module   string `json:"module" v:"length:2,50#模块长度必须为2-50位"`
	Key      string `json:"key" v:"length:2,200#翻译键长度必须为2-200位"`
	Page     int    `json:"page" v:"min:1#页码必须大于0"`
	Size     int    `json:"size" v:"min:1,max:100#每页数量必须在1-100之间"`
}

// TranslationCacheInput 翻译缓存操作输入
type TranslationCacheInput struct {
	Language string `json:"language" v:"length:2,10#语言长度必须为2-10位"`
	Module   string `json:"module" v:"length:2,50#模块长度必须为2-50位"`
}
