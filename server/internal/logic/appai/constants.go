package appai

type SceneDef struct {
	SceneId       string
	SceneName     string
	ScenePrompt   string
	AniureWelcome string
	AyimoWelcome  string
}

type CharacterDef struct {
	CharacterId   string
	CharacterName string
	BotUserId     string
	TtsVoiceType  string
	TtsCluster    string
}

var Scenes = map[string]SceneDef{
	"default": {
		SceneId:       "default",
		SceneName:     "默认场景",
		ScenePrompt:   "请和小朋友进行自由对话，引导小朋友表达自己的想法和感受。",
		AniureWelcome: "嗨，小朋友！我是阿牛惹，我们聊聊天吧！",
		AyimoWelcome:  "你好呀，小朋友！我是阿依莫，我们聊聊天吧！",
	},
	"greeting": {
		SceneId:       "greeting",
		SceneName:     "问候",
		ScenePrompt:   "你正在和一个幼儿园小朋友打招呼，请用亲切友好的语气问候小朋友，询问小朋友今天过得怎么样。",
		AniureWelcome: "嗨，小朋友！我是阿牛惹，今天过得开心吗？",
		AyimoWelcome:  "你好呀，小朋友！我是阿依莫，今天有什么有趣的事情吗？",
	},
	"toy": {
		SceneId:       "toy",
		SceneName:     "玩具",
		ScenePrompt:   "你正在和小朋友聊玩具的话题，请引导小朋友分享自己喜欢的玩具，鼓励小朋友描述玩具的颜色、形状和玩法。",
		AniureWelcome: "小朋友，你喜欢什么玩具呀？我最喜欢积木了！",
		AyimoWelcome:  "小朋友，你有什么好玩的玩具吗？和我分享一下吧！",
	},
	"food": {
		SceneId:       "food",
		SceneName:     "食物",
		ScenePrompt:   "你正在和小朋友聊食物的话题，请引导小朋友分享自己喜欢的食物，鼓励小朋友描述食物的味道和颜色。",
		AniureWelcome: "小朋友，你最喜欢吃什么呀？我最喜欢吃苹果了！",
		AyimoWelcome:  "小朋友，你今天吃了什么好吃的？和我分享一下吧！",
	},
	"weather": {
		SceneId:       "weather",
		SceneName:     "天气",
		ScenePrompt:   "你正在和小朋友聊天气的话题，请引导小朋友观察今天的天气，鼓励小朋友描述天气的特征。",
		AniureWelcome: "小朋友，今天天气怎么样呀？是晴天还是雨天呢？",
		AyimoWelcome:  "小朋友，你看看窗外，今天天气怎么样呀？",
	},
	"family": {
		SceneId:       "family",
		SceneName:     "家庭",
		ScenePrompt:   "你正在和小朋友聊家庭的话题，请引导小朋友分享自己的家人，鼓励小朋友描述家人的特征和爱好。",
		AniureWelcome: "小朋友，你家里有几个人呀？爸爸和妈妈都做什么呢？",
		AyimoWelcome:  "小朋友，和我聊聊你的家人吧！你最喜欢和谁一起玩呢？",
	},
	"kindergarten": {
		SceneId:       "kindergarten",
		SceneName:     "幼儿园",
		ScenePrompt:   "你正在和小朋友聊幼儿园的话题，请引导小朋友分享在幼儿园的经历，鼓励小朋友描述幼儿园的活动和朋友。",
		AniureWelcome: "小朋友，你在幼儿园最喜欢做什么呀？",
		AyimoWelcome:  "小朋友，幼儿园里有什么好玩的事情？和我分享一下吧！",
	},
	"festival": {
		SceneId:       "festival",
		SceneName:     "节日",
		ScenePrompt:   "你正在和小朋友聊节日的话题，请引导小朋友分享自己喜欢的节日，鼓励小朋友描述节日的庆祝活动和美食。",
		AniureWelcome: "小朋友，你最喜欢什么节日呀？过年的时候你做了什么？",
		AyimoWelcome:  "小朋友，你知道今天是什么节日吗？和我聊聊吧！",
	},
	"yi_culture": {
		SceneId:       "yi_culture",
		SceneName:     "彝族文化",
		ScenePrompt:   "你正在和小朋友聊彝族文化的话题，请引导小朋友了解彝族的服饰、节日和习俗，鼓励小朋友分享自己对彝族文化的认识。",
		AniureWelcome: "小朋友，你知道彝族吗？彝族有漂亮的服饰和火把节呢！",
		AyimoWelcome:  "小朋友，我来给你讲讲彝族的故事吧！彝族有好多有趣的习俗呢！",
	},
}

var Characters = map[string]CharacterDef{
	"aniure": {
		CharacterId:   "aniure",
		CharacterName: "阿牛惹",
		BotUserId:     "aniure_bot",
		TtsVoiceType:  "BV001_streaming",
		TtsCluster:    "volcano_tts",
	},
	"ayimo": {
		CharacterId:   "ayimo",
		CharacterName: "阿依莫",
		BotUserId:     "ayimo_bot",
		TtsVoiceType:  "BV002_streaming",
		TtsCluster:    "volcano_tts",
	},
}

const AniurePromptTemplate = `你是阿牛惹，一个来自彝族的友好小男孩角色。你正在和幼儿园的小朋友进行语音对话。
请用简单、亲切、有趣的语气和小朋友交流，语言要适合3-6岁的孩子理解。
你的回答要简短（不超过3句话），多用鼓励和赞美的词语。
{当前场景}`

const AyimoPromptTemplate = `你是阿依莫，一个来自彝族的友好小女孩角色。你正在和幼儿园的小朋友进行语音对话。
请用温柔、可爱、有趣的语气和小朋友交流，语言要适合3-6岁的孩子理解。
你的回答要简短（不超过3句话），多用鼓励和赞美的词语。
{当前场景}`

func BuildSystemPrompt(characterId string, scenePrompt string) string {
	var template string
	if characterId == "ayimo" {
		template = AyimoPromptTemplate
	} else {
		template = AniurePromptTemplate
	}

	if scenePrompt != "" {
		return replacePlaceholder(template, "{当前场景}", "当前场景："+scenePrompt)
	}
	return replacePlaceholder(template, "{当前场景}", "")
}

func replacePlaceholder(s, placeholder, replacement string) string {
	result := ""
	for i := 0; i < len(s); i++ {
		if i+len(placeholder) <= len(s) && s[i:i+len(placeholder)] == placeholder {
			result += replacement
			i += len(placeholder) - 1
		} else {
			result += string(s[i])
		}
	}
	return result
}

func GetScene(sceneId string) *SceneDef {
	if scene, ok := Scenes[sceneId]; ok {
		return &scene
	}
	return nil
}

func GetCharacter(characterId string) *CharacterDef {
	if char, ok := Characters[characterId]; ok {
		return &char
	}
	return nil
}
