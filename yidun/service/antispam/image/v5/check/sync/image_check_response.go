package sync

import "github.com/yidun/yidun-golang-sdk/yidun/core/types"

type ImageCheckResponse struct {
	*types.CommonResponse
	Result *[]ImageV5Result `json:"result,omitempty"`
}

type ImageV5Result struct {
	// 反垃圾结果
	Antispam *ImageV5AntispamResp `json:"antispam,omitempty"`
	// ocr结果
	Ocr *ImageV5OcrResp `json:"ocr,omitempty"`
	// 人脸结果
	Face *ImageV5FaceResp `json:"face,omitempty"`
	// 图片质量结果
	Quality *ImageV5QualityResp `json:"quality,omitempty"`
	// 图片logo结果
	Logo *ImageV5LogoResp `json:"logo,omitempty"`
	// 图片识别结果
	Discern *ImageV5DiscernResp `json:"discern,omitempty"`
	// 图片广告识别结果
	Ad *ImageV5AdResp `json:"ad,omitempty"`
	// 用户画像结果
	UserRisk *ImageV5UserRiskResp `json:"userRisk,omitempty"`
	// 反作弊结果
	Anticheat *ImageAnticheatV5Resp `json:"anticheat,omitempty"`
	// 智能风控结果
	RiskControl *ImageRiskControlV5Resp `json:"riskControl,omitempty"`
	// aigc结果
	Aigc *ImageV5AigcResp `json:"aigc,omitempty"`
	// 大模型检测结果
	LlmCheckInfo *LlmV53CheckInfo `json:"llmCheckInfo,omitempty"`
}

type ImageV5AigcResp struct {
	// 即易盾生成的uuid，唯一标识一张图片
	TaskId *string `json:"taskId,omitempty"`
	//图片名称
	Name *string `json:"name,omitempty"`
	//上传数据唯一标识
	DataId *string `json:"dataId,omitempty"`
	// 命中的详细信息
	Details *[]ImageV5AigcDetail `json:"details,omitempty"`
}

type ImageV5AigcDetail struct {
	//是否为aigc
	IsAigc *bool `json:"isAigc,omitempty"`
	//识别分数
	AigcRate *float64 `json:"aigcRate,omitempty"`
	//置信等级
	AigcLevel *int `json:"aigcLevel,omitempty"`
	//标识信息
	Signage *ImageAigcV5SignageResp `json:"signage,omitempty"`
}
type ImageAigcV5SignageResp struct {
	// 显式标识
	OvertSignage *int `json:"overtSignage,omitempty"`
	// 隐式标识
	CovertSignage *int `json:"covertSignage,omitempty"`
	// 隐式标识详细信息
	CovertSignageDetails *CovertSignageDetailsResp `json:"covertSignageDetails,omitempty"`
}

type CovertSignageDetailsResp struct {
	// 角色
	Role *int `json:"role,omitempty"`
	// 平台信息
	Platform *CovertSignageDetailsPlatformResp `json:"platform,omitempty"`
}

type CovertSignageDetailsPlatformResp struct {
	// 1: 公司 2: 个人
	Type *int `json:"type,omitempty"`
	// 隐式生成的平台/个人信息
	Info *string `json:"info,omitempty"`
}

type ImageV5AntispamResp struct {
	// 即易盾生成的uuid，唯一标识一张图片
	TaskId *string `json:"taskId,omitempty"`
	// 检测状态 0 未开始、1检测中、2检测成功、3检测失败
	Status *int `json:"status,omitempty"`
	// 检测失败原因
	FailureReason *int `json:"failureReason,omitempty"`
	// 检测建议结果
	Suggestion *int `json:"suggestion,omitempty"`
	// 建议级别
	SuggestionLevel *int `json:"suggestionLevel,omitempty"`
	// 一级分类
	Label *int `json:"label,omitempty"`
	// 二级分类
	SecondLabel *string `json:"secondLabel,omitempty"`
	// 三级分类
	ThirdLabel *string `json:"thirdLabel,omitempty"`
	// 风险描述
	RiskDescription *string `json:"riskDescription,omitempty"`
	// 图片人审状态
	CensorType *int `json:"censorType,omitempty"`
	// 审核人
	Censor *string `json:"censor,omitempty"`
	// 策略版本字段
	StrategyVersions *[]ImageV5VersionDetail `json:"strategyVersions,omitempty"`
	// 产品方传的图片标识，原样返回
	Name *string `json:"name,omitempty"`
	// 客户图片唯一标识
	DataId *string `json:"dataId,omitempty"`
	// 各个类别检测结果
	Labels *[]ImageV5LabelDetail `json:"labels,omitempty"`
	// 机器或人审结果
	ResultType *int `json:"resultType,omitempty"`
	// 审核时间，回调返回
	CensorTime *int64 `json:"censorTime,omitempty"`
	// 审核来源，回调返回
	CensorSource *int `json:"censorSource,omitempty"`
	// 审核轮数，回调返回
	CensorRound *int `json:"censorRound,omitempty"`
	// 审核标签，回调返回
	CensorLabels *[]CensorLabelInfo `json:"censorLabels,omitempty"`
	// 整体审核备注，回调返回
	OverAllMarkDesc *string `json:"overAllMarkDesc,omitempty"`
	// 细节标注，回调返回
	DetailMarks *[]DetailMark `json:"detailMarks,omitempty"`
	// 审核备注
	Remark *string `json:"remark,omitempty"`
	// 云信融合业务转换结果
	CustomAction *int `json:"customAction,omitempty"`
	// 分帧数
	FrameSize *int `json:"frameSize,omitempty"`
	// 是否有隐藏
	Hidden *bool `json:"hidden,omitempty"`
	// 隐藏文件的格式
	HiddenFormat *string `json:"hiddenFormat,omitempty"`
	// 图片md5
	ImgMd5 *string `json:"imgMd5,omitempty"`
	//转存地址
	Url *string `json:"url,omitempty"`
	// 建议风险等级
	SuggestionRiskLevel *int `json:"suggestionRiskLevel,omitempty"`
	//专项信息
	PublicOpinionInfo *string `json:"publicOpinionInfo,omitempty"`
	// 命中策略类型
	HitType *int `json:"hitType,omitempty"`
	// 特征添加来源，用于区分用户添加和审核添加
	HitSource *int `json:"hitSource,omitempty"`
	// 策略类型 1 公有策略 2 私有策略
	StrategyType *int `json:"strategyType,omitempty"`
	// 命中结果
	HitResult *string `json:"hitResult,omitempty"`
	// 客户自定义标签
	CustomLabels []*CustomLabel `json:"customLabels,omitempty"`
	// 人审拓展字段，回调返回
	CensorExtension *CensorExtensionResult `json:"censorExtension,omitempty"`
	// 大模型检测状态1：成功，2：失败
	LlmStatus *int `json:"llmStatus,omitempty"`
	// 对应大模型服务返回的errorCode字段
	LlmFailureReason *int `json:"llmFailureReason,omitempty"`
}

type CustomLabel struct {
	Name  *string `json:"name"`
	Code  *string `json:"code"`
	Depth *int    `json:"depth"`
}

type ImageV5VersionDetail struct {
	// 垃圾类别
	Label *int `json:"label,omitempty"`
	// 版本
	Version *string `json:"version,omitempty"`
}

type ImageV5LabelDetail struct {
	// 对外的图片label
	Label *int `json:"label,omitempty"`
	// 判断结果
	Level *int `json:"level,omitempty"`
	// 得分，范围为0到1
	Rate *float32 `json:"rate,omitempty"`
	// 各个类别检测结果
	SubLabels  *[]ImageV5SubLabelDetail `json:"subLabels,omitempty"`
	Explain    *string                  `json:"explain"`
	IsLlmCheck *bool                    `json:"isLlmCheck"`
}

type ImageV5SubLabelDetail struct {
	// 对外的图片label
	SubLabel *string `json:"subLabel,omitempty"`
	// 末级标签命中级别：0-正常，1-嫌疑，2-不通过
	Level *int `json:"level,omitempty"`
	// 命中的最终细分类的层级
	SubLabelDepth *int `json:"subLabelDepth,omitempty"`
	// 二级分类，必返回
	SecondLabel *string `json:"secondLabel,omitempty"`
	// 三级分类，可能返回
	ThirdLabel *string `json:"thirdLabel,omitempty"`
	// 风险描述
	RiskDescription *string `json:"riskDescription,omitempty"`
	// 命中标识
	HitStrategy *int `json:"hitStrategy,omitempty"`
	// 判断结果，0-正常，1-不确定，2-确定
	Rate *float32 `json:"rate,omitempty"`
	// 二级分类命中详情
	Details *SubLabelDetails `json:"details,omitempty"`
	// LLM解释说明
	Explain *string `json:"explain,omitempty"`
	// 是否为LLM检测命中
	IsLlmCheck *bool `json:"isLlmCheck,omitempty"`
}

type SubLabelDetails struct {
	// 反垃圾自定义敏感词结果
	Keywords *[]AntispamInfo `json:"keywords,omitempty"`
	// 反垃圾自定义图片名单结果
	LibInfos *[]AntispamInfo `json:"libInfos,omitempty"`
	// 反垃圾其他命中信息
	HitInfos *[]AntispamInfo `json:"hitInfos,omitempty"`
	// 命中的用户自定义规则信息
	Rules []*ImageV5SubLabelRule `json:"rules,omitempty"`
	// 反作弊结果
	Anticheat *AnticheatInfo `json:"anticheat,omitempty"`
	// 大模型命中的关键词
	Llm *LlmKeyWord `json:"llm,omitempty"`
}

// ImageV5SubLabelRule 图片子标签命中的用户自定义规则
type ImageV5SubLabelRule struct {
	Name   *string `json:"name,omitempty"`
	RuleId *int64  `json:"ruleId,omitempty"`
}

// LlmKeyWord 大模型命中的关键词
type LlmKeyWord struct {
	// 大模型命中的Keyword
	Keyword *string `json:"keyword,omitempty"`
	// 大模型命中的敏感词及 OCR 坐标信息
	Locations []*LlmInfo `json:"locations,omitempty"`
	// 大模型扩展信息，按字符串原值返回
	Extension *string `json:"extension,omitempty"`
}

// LlmInfo 大模型命中的敏感词及 OCR 坐标信息
type LlmInfo struct {
	Keyword *string  `json:"keyword,omitempty"`
	X1      *float32 `json:"x1,omitempty"`
	Y1      *float32 `json:"y1,omitempty"`
	X2      *float32 `json:"x2,omitempty"`
	Y2      *float32 `json:"y2,omitempty"`
}

type AnticheatInfo struct {
	HitType *int `json:"hitType,omitempty"`
}

type AntispamInfo struct {
	// 命中类型
	Type *int `json:"type,omitempty"`
	// 自定义敏感词
	Word *string `json:"word,omitempty"`
	// 自定义图片名单url
	Entity *string `json:"entity,omitempty"`
	// 自定义图片名单命中次数
	HitCount *int    `json:"hitCount,omitempty"`
	Value    *string `json:"value,omitempty"`
	Group    *string `json:"group,omitempty"`
	// 坐标左上一个 右下一个
	X1                *float32 `json:"x1,omitempty"`
	Y1                *float32 `json:"y1,omitempty"`
	X2                *float32 `json:"x2,omitempty"`
	Y2                *float32 `json:"y2,omitempty"`
	ReleaseTime       *int64   `json:"releaseTime,omitempty"`
	StrategyGroupName *string  `json:"strategyGroupName,omitempty"`
	StrategyGroupId   *int64   `json:"strategyGroupId,omitempty"`
}

type CensorLabelInfo struct {
	Code          *string `json:"code,omitempty"`
	Name          *string `json:"name,omitempty"`
	Desc          *string `json:"desc,omitempty"`
	CustomCode    *string `json:"customCode,omitempty"`
	ParentLabelId *string `json:"parentLabelId,omitempty"`
	Depth         *int    `json:"depth,omitempty"`
}

type ImageV5OcrResp struct {
	// 即易盾生成的uuid，唯一标识一张图片
	TaskId *string `json:"taskId,omitempty"`
	// 产品方传的图片标识，原样返回
	Name *string `json:"name,omitempty"`
	// 客户图片唯一标识
	DataId *string `json:"dataId,omitempty"`
	// 长
	Height *int `json:"height,omitempty"`
	// 宽
	Width *int `json:"width,omitempty"`
	// OCR 分帧数
	FrameSize *int `json:"frameSize,omitempty"`
	// ocr检测结果
	Details *[]ImageV5OcrDetail `json:"details,omitempty"`
}

type ImageV5OcrDetail struct {
	// ocr文本
	Content *string `json:"content,omitempty"`
	// ocr文本详情
	LineContents *[]OcrLineContent `json:"lineContents,omitempty"`
}

type OcrLineContent struct {
	// 行ocr文本
	LineContent *string `json:"lineContent,omitempty"`
	// 相对坐标
	X1 *float32 `json:"x1,omitempty"`
	Y1 *float32 `json:"y1,omitempty"`
	X2 *float32 `json:"x2,omitempty"`
	Y2 *float32 `json:"y2,omitempty"`
	// 语种信息
	Lang *string `json:"lang,omitempty"`
}

type ImageV5FaceResp struct {
	// 即易盾生成的uuid，唯一标识一张图片
	TaskId *string `json:"taskId,omitempty"`
	// 产品方传的图片标识，原样返回
	Name *string `json:"name,omitempty"`
	// 客户图片唯一标识
	DataId *string `json:"dataId,omitempty"`
	// face检测结果
	Details *[]ImageV5FaceDetail `json:"details,omitempty"`
}

type ImageV5FaceDetail struct {
	// 人脸数量
	FaceNumber *int `json:"faceNumber,omitempty"`
	// 是否有伪造人脸，0：无，1：有
	Deepfake *int `json:"deepfake,omitempty"`
	// 人脸详情
	FaceContents *[]FaceLineContent `json:"faceContents,omitempty"`
}

type FaceLineContent struct {
	// 人名
	Name *string `json:"name,omitempty"`
	// 坐标左上一个 右下一个
	X1 *float32 `json:"x1,omitempty"`
	Y1 *float32 `json:"y1,omitempty"`
	X2 *float32 `json:"x2,omitempty"`
	Y2 *float32 `json:"y2,omitempty"`
	// cartoon（动漫脸）、normal（真人脸）
	Type *string `json:"type,omitempty"`
	// star（明星）、normal（非明星）
	Category *string `json:"category,omitempty"`
	// 性别
	Gender *string `json:"gender,omitempty"`
	// 性别分数
	GenderRate *float32 `json:"genderRate,omitempty"`
	// 年龄
	Age *int `json:"age,omitempty"`
	// 人脸大小占比
	SizeRatio *string `json:"sizeRatio,omitempty"`
	// 人脸颜值分类
	BeautyScore *float32 `json:"beautyScore,omitempty"`
	// 人脸情绪
	Expression *string `json:"expression,omitempty"`
	// 人脸遮挡
	MaskType *string `json:"maskType,omitempty"`
	// 遮挡分数
	MaskScore *float32 `json:"maskScore,omitempty"`
	// 成长阶段
	GrowthStage *string `json:"growthStage,omitempty"`
	// 人脸角度list
	PoseInfoList *[]FacePoseInfo `json:"poseInfoList,omitempty"`
	// 未成年人
	Underage *int `json:"underage,omitempty"`
}

type FacePoseInfo struct {
	// 人脸角度标签
	Label *string `json:"label,omitempty"`
	// 人脸角度值
	Angle *float64 `json:"angle,omitempty"`
}

type ImageV5QualityResp struct {
	// 即易盾生成的uuid，唯一标识一张图片
	TaskId *string `json:"taskId,omitempty"`
	// 产品方传的图片标识，原样返回
	Name *string `json:"name,omitempty"`
	// 客户图片唯一标识
	DataId *string `json:"dataId,omitempty"`
	// 质量检测结果
	Details *[]ImageV5QualityDetail `json:"details,omitempty"`
}

type ImageV5QualityDetail struct {
	// 美观度分数
	AestheticsRate *float32 `json:"aestheticsRate,omitempty"`
	// 清晰度分数
	SharpnessRate *float32 `json:"sharpnessRate,omitempty"`
	// 图片基本信息
	MetaInfo *MetaInfo `json:"metaInfo,omitempty"`
	// 图片边框信息
	BoarderInfo *BoarderInfo `json:"boarderInfo,omitempty"`
	// 背景信息
	BackgroundInfo *BackgroundInfo `json:"backgroundInfo,omitempty"`
}

type BackgroundInfo struct {
	PureBackground *bool `json:"pureBackground,omitempty"`
}

type BoarderColor struct {
	Top    *int `json:"top,omitempty"`
	Right  *int `json:"right,omitempty"`
	Bottom *int `json:"bottom,omitempty"`
	Left   *int `json:"left,omitempty"`
}

type MetaInfo struct {
	ByteSize *int64  `json:"byteSize,omitempty"`
	Height   *int    `json:"height,omitempty"`
	Width    *int    `json:"width,omitempty"`
	Format   *string `json:"format,omitempty"`
	// 是否有隐藏
	Hidden *bool `json:"hidden,omitempty"`
	// 隐藏文件的格式
	HiddenFormat *string `json:"hiddenFormat,omitempty"`
}

type BoarderInfo struct {
	Hit    *bool `json:"hit,omitempty"`
	Top    *bool `json:"top,omitempty"`
	Right  *bool `json:"right,omitempty"`
	Bottom *bool `json:"bottom,omitempty"`
	Left   *bool `json:"left,omitempty"`
	// 图片边框颜色
	Color *BoarderColor `json:"color,omitempty"`
}

type ImageV5LogoResp struct {
	// 即易盾生成的uuid，唯一标识一张图片
	TaskId *string `json:"taskId,omitempty"`
	// 产品方传的图片标识，原样返回
	Name *string `json:"name,omitempty"`
	// 客户图片唯一标识
	DataId *string `json:"dataId,omitempty"`
	// 质量检测结果
	Details *[]ImageV5LogoDetail `json:"details,omitempty"`
}

type ImageV5LogoDetail struct {
	// logo信息
	LogoName *string  `json:"logoName,omitempty"`
	X1       *float32 `json:"x1,omitempty"`
	Y1       *float32 `json:"y1,omitempty"`
	X2       *float32 `json:"x2,omitempty"`
	Y2       *float32 `json:"y2,omitempty"`
	// 子标签分数
	Rate *float32 `json:"rate,omitempty"`
	// logo大小占比
	SizeRatio *string `json:"sizeRatio,omitempty"`
}

type ImageV5DiscernResp struct {
	TaskId  *string                 `json:"taskId,omitempty"`  // 即易盾生成的uuid，唯一标识一张图片
	Name    *string                 `json:"name,omitempty"`    // 产品方传的图片标识，原样返回
	DataId  *string                 `json:"dataId,omitempty"`  // 客户图片唯一标识
	Details []*ImageV5DiscernDetail `json:"details,omitempty"` // 质量检测结果
}

type ImageV5AdResp struct {
	TaskId  *string            `json:"taskId,omitempty"`  // 即易盾生成的uuid，唯一标识一张图片
	Name    *string            `json:"name,omitempty"`    // 产品方传的图片标识，原样返回
	DataId  *string            `json:"dataId,omitempty"`  // 客户图片唯一标识
	Details []*ImageV5AdDetail `json:"details,omitempty"` // 广告检测结果
}

type ImageV5DiscernDetail struct {
	Type                *int                 `json:"type,omitempty"`                // 识别物体类型 1 场景
	DiscernName         *string              `json:"discernName,omitempty"`         // 识别名称
	DiscernKey          *string              `json:"discernKey,omitempty"`          // 识别标识
	Rate                *float32             `json:"rate,omitempty"`                // 分数
	Label               *string              `json:"label,omitempty"`               // 大模型识别标签
	Explain             *string              `json:"explain,omitempty"`             // 大模型识别解释
	LocationInformation *LocationInformation `json:"locationInformation,omitempty"` // 旗帜识别坐标信息
}

type ImageV5AdDetail struct {
	Type *int     `json:"type,omitempty"` // 广告识别类型:1 聊天截屏,2 手机商品图,3 诱导按键,4:广告表情包,5:图片弹窗,6:重复图片
	Note *string  `json:"note,omitempty"` // 广告识别标识，当type为6表示重复图片时，note为图片md5码
	Rate *float32 `json:"rate,omitempty"` // 广告识别分数
}

type ImageV5UserRiskResp struct {
	TaskId  *string                  `json:"taskId,omitempty"`  // 即易盾生成的uuid，唯一标识一张图片
	Name    *string                  `json:"name,omitempty"`    // 产品方传的图片标识，原样返回
	DataId  *string                  `json:"dataId,omitempty"`  // 客户图片唯一标识
	Details []*ImageV5UserRiskDetail `json:"details,omitempty"` // 命中详细结果
}

type ImageV5UserRiskDetail struct {
	Account      *string `json:"account,omitempty"`      // 账号
	AccountLevel *int    `json:"accountLevel,omitempty"` // 用户账号风险级别
}

// ImageAnticheatV5Resp v5用户画像结果
type ImageAnticheatV5Resp struct {
	TaskId  *string                          `json:"taskId,omitempty"`  // 任务id
	DataId  *string                          `json:"dataId,omitempty"`  // 数据id
	Details []*ImageAnticheatDetailHitInfoV5 `json:"details,omitempty"` // 反作弊命中详情
}

// ImageAnticheatDetailHitInfoV5
type ImageAnticheatDetailHitInfoV5 struct {
	Suggestion *int                     `json:"suggestion,omitempty"` // 反作弊结果
	HitInfos   []*ImageAnticheatHitInfo `json:"hitInfos,omitempty"`
}

// ImageAnticheatHitInfo
type ImageAnticheatHitInfo struct {
	HitType *int    `json:"hitType,omitempty"`
	HitMsg  *string `json:"hitMsg,omitempty"`
}

// ImageRiskControlV5Resp v5用户画像结果
type ImageRiskControlV5Resp struct {
	TaskId  *string                            `json:"taskId,omitempty"`  // 任务id
	DataId  *string                            `json:"dataId,omitempty"`  // 数据id
	Details []*ImageRiskControlDetailHitInfoV5 `json:"details,omitempty"` // 智能风控命中详情
}

// ImageRiskControlDetailHitInfoV5
type ImageRiskControlDetailHitInfoV5 struct {
	RiskLevel *int                       `json:"riskLevel,omitempty"` // 风控结果
	HitInfos  []*ImageRiskControlHitInfo `json:"hitInfos,omitempty"`  // 命中详情
}

// ImageRiskControlHitInfo
type ImageRiskControlHitInfo struct {
	Type *string `json:"type,omitempty"` // 风险标签type
	Name *string `json:"name,omitempty"` // 风险标签名称
	Desc *string `json:"desc,omitempty"` // 风险标签描述信息
}

type CensorExtensionResult struct {
	QualityInspectionTaskId *string  `json:"qualityInspectionTaskId,omitempty"`
	InspTaskCreateTime      *float64 `json:"inspTaskCreateTime,omitempty"`
	QualityInspectionType   *float64 `json:"qualityInspectionType,omitempty"`
}

// DetailMark 细节标注
type DetailMark struct {
	// 标注位置
	Position *[]MarkPoint `json:"position,omitempty"`
	// 标注标签列表
	CensorLabels *[]CensorLabelInfo `json:"censorLabels,omitempty"`
	// 标注备注
	Desc *string `json:"desc,omitempty"`
}

// MarkPoint 标注点坐标
type MarkPoint struct {
	X *float32 `json:"x,omitempty"`
	Y *float32 `json:"y,omitempty"`
}

// LocationInformation 旗帜识别坐标信息
type LocationInformation struct {
	X1 *float32 `json:"x1,omitempty"`
	Y1 *float32 `json:"y1,omitempty"`
	X2 *float32 `json:"x2,omitempty"`
	Y2 *float32 `json:"y2,omitempty"`
}

// LlmV53CheckInfo 大模型检测结果
type LlmV53CheckInfo struct {
	// 任务id
	TaskId *string `json:"taskId,omitempty"`
	// 数据id
	DataId *string `json:"dataId,omitempty"`
	// 详情
	Details *[]LlmCheckInfo `json:"details,omitempty"`
}

// LlmCheckInfo 大模型检测结果详情
type LlmCheckInfo struct {
	// 模型标签
	Label *string `json:"label,omitempty"`
	// 模型解释
	Explain *string `json:"explain,omitempty"`
	// 模型分数
	Rate *float64 `json:"rate,omitempty"`
	// 大模型标识
	ModelIdentifier *string `json:"modelIdentifier,omitempty"`
	// 二级或三级标签code
	SubLabel *string `json:"subLabel,omitempty"`
	// 命中关键词
	Keyword *string `json:"keyword,omitempty"`
	// 扩展信息(JSON格式)
	Extension *string `json:"extension,omitempty"`
	// 大模型检测状态1：成功，2：失败
	LlmStatus *int `json:"llmStatus,omitempty"`
	// 对应大模型服务返回的errorCode字段
	LlmFailureReason *int `json:"llmFailureReason,omitempty"`
}
