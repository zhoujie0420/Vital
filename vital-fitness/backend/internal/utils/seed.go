package utils

import (
	"strings"

	"vital-fitness/backend/internal/model"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// DefaultExercises 返回系统预置动作列表（120 个标准健身房与居家动作，含器械、肌群、节奏、步骤与避坑教学）
func DefaultExercises() []model.Exercise {
	list := []model.Exercise{
		// ==================== 胸部 (18) ====================
		{
			Name: "杠铃卧推", Category: "胸部", Equipment: "杠铃",
			PrimaryMuscle: "胸大肌中束", SecondaryMuscles: "三角肌前束、肱三头肌", Difficulty: "进阶", Tempo: "3-1-1-0",
			BreathingCue:   "慢速下放时吸气收紧核心，胸口轻触后吐气发力推起",
			Description:    "杠铃 · 经典的胸部复合训练动作，主要锻炼胸大肌厚度与上肢推力",
			TutorialSteps:  "1. 仰卧卧推凳，双脚踩实地面，肩胛骨向后下方收紧贴凳，腰部自然微拱\n2. 握距略宽于肩，出杠后稳定在锁骨正上方，手腕保持中立不折腕\n3. 大臂与躯干呈 45°–60° 夹角，控制 2–3 秒匀速下放至下胸/乳头连线轻触\n4. 胸部发力向上略微向后弧线推起至锁骨上方，顶峰保持微屈肘不锁死",
			CommonMistakes: "避免手肘外展呈 90° 导致肩峰撞击；避免屁股离开凳面借力；避免杠铃砸胸反弹",
		},
		{
			Name: "上斜杠铃卧推", Category: "胸部", Equipment: "杠铃",
			PrimaryMuscle: "胸大肌上束（锁骨部）", SecondaryMuscles: "三角肌前束、肱三头肌", Difficulty: "进阶", Tempo: "3-1-1-0",
			BreathingCue:   "下放至上胸吸气，发力推起呼气",
			Description:    "杠铃 · 30° 上斜凳重点强化锁骨部上胸饱满度",
			TutorialSteps:  "1. 调节上斜凳至 30° 左右（不宜过陡超过 45°），沉肩收肩胛骨\n2. 略宽于肩握杠出杠，将杠铃稳定在上胸锁骨正上方\n3. 大臂夹角约 45°，匀速下放至锁骨下方 3–5 厘米处轻触\n4. 上胸主导垂直向上推起，顶峰感受上胸挤压",
			CommonMistakes: "凳面角度过陡会过多代偿三角肌前束；下放落点过低会失去上胸张力",
		},
		{
			Name: "下斜杠铃卧推", Category: "胸部", Equipment: "杠铃",
			PrimaryMuscle: "胸大肌下束", SecondaryMuscles: "肱三头肌、胸大肌中束", Difficulty: "进阶", Tempo: "3-1-1-0",
			BreathingCue:   "控制下放吸气，推起呼气",
			Description:    "杠铃 · 15°–30° 下斜角度雕刻胸肌下沿轮廓",
			TutorialSteps:  "1. 固定双脚于下斜凳挡板，收紧肩胛骨稳定上背\n2. 出杠后将杠铃置于下胸正上方，手腕中立\n3. 缓慢下放至下胸沿轻触，保持肘部内收约 45°\n4. 发力垂直推起，全程保持肩部下沉不耸肩",
			CommonMistakes: "切忌大重量无人保护时力竭；避免落点靠近锁骨造成肩关节压力",
		},
		{
			Name: "哑铃平板卧推", Category: "胸部", Equipment: "哑铃",
			PrimaryMuscle: "胸大肌中束", SecondaryMuscles: "三角肌前束、肱三头肌", Difficulty: "入门", Tempo: "3-1-1-0",
			BreathingCue:   "哑铃下放拉伸胸肌时吸气，向上聚拢推起时呼气",
			Description:    "哑铃 · 更自由的活动幅度与胸肌深层拉伸感，兼顾左右平衡",
			TutorialSteps:  "1. 坐姿将哑铃置于大腿，借力顺势仰卧并收紧肩胛骨\n2. 双手握哑铃略微内旋 15°，小臂始终垂直于地面\n3. 匀速下放至哑铃接近胸侧，充分感受胸大肌拉伸\n4. 沿微弧线向上推起并在顶端略微靠拢，不猛烈碰撞哑铃",
			CommonMistakes: "避免小臂内扣或外翻导致手腕/肘部受力；起身时屈膝收哑铃到腿上防拉伤肩部",
		},
		{
			Name: "上斜哑铃卧推", Category: "胸部", Equipment: "哑铃",
			PrimaryMuscle: "胸大肌上束", SecondaryMuscles: "三角肌前束、肱三头肌", Difficulty: "入门", Tempo: "3-1-1-0",
			BreathingCue:   "慢速下放吸气，上胸发力推起呼气",
			Description:    "哑铃 · 30° 上斜角度高效刺激上胸肌群与改善锁骨线条",
			TutorialSteps:  "1. 调整斜凳至 30°，双脚踩稳地面，挺胸沉肩\n2. 将哑铃推至上胸正上方，大臂与身体夹角保持 45°\n3. 慢速下放至上胸两侧，感受到明显拉伸后停顿 1 秒\n4. 上胸主导推起至顶端，保持肘部微屈",
			CommonMistakes: "避免仰头或过度耸肩；哑铃下放过深超出肩关节活动度易拉伤前束",
		},
		{
			Name: "下斜哑铃卧推", Category: "胸部", Equipment: "哑铃",
			PrimaryMuscle: "胸大肌下束", SecondaryMuscles: "肱三头肌、胸大肌中束", Difficulty: "进阶", Tempo: "3-1-1-0",
			BreathingCue: "下放吸气，推起呼气",
			Description:  "哑铃 · 重点强化胸肌下沿与外沿线条",
		},
		{
			Name: "史密斯平板卧推", Category: "胸部", Equipment: "史密斯",
			PrimaryMuscle: "胸大肌中束", SecondaryMuscles: "三角肌前束、肱三头肌", Difficulty: "入门", Tempo: "3-1-1-0",
			BreathingCue: "下放吸气，推起呼气",
			Description:  "史密斯 · 固定轨迹更易专注胸大肌发力，适合新手与大重量安全冲击",
		},
		{
			Name: "史密斯上斜卧推", Category: "胸部", Equipment: "史密斯",
			PrimaryMuscle: "胸大肌上束", SecondaryMuscles: "三角肌前束、肱三头肌", Difficulty: "入门", Tempo: "3-1-1-0",
			BreathingCue: "下放吸气，推起呼气",
			Description:  "史密斯 · 轨迹稳定，适合上胸孤立与力竭组刺激",
		},
		{
			Name: "坐姿推胸机", Category: "胸部", Equipment: "固定器械",
			PrimaryMuscle: "胸大肌中束", SecondaryMuscles: "肱三头肌、三角肌前束", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "收回吸气，推出呼气",
			Description:  "固定器械 · 新手友好，轻松找到胸肌收缩感与力竭泵感",
		},
		{
			Name: "上斜器械推胸", Category: "胸部", Equipment: "固定器械",
			PrimaryMuscle: "胸大肌上束", SecondaryMuscles: "三角肌前束、肱三头肌", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "收回吸气，推出呼气",
			Description:  "固定器械 · 模拟上斜推举轨迹，安全高效强化上胸",
		},
		{
			Name: "哑铃飞鸟", Category: "胸部", Equipment: "哑铃",
			PrimaryMuscle: "胸大肌中束与外沿", SecondaryMuscles: "三角肌前束", Difficulty: "入门", Tempo: "3-1-1-1",
			BreathingCue: "展开吸气，夹拢呼气",
			Description:  "哑铃 · 经典单关节孤立夹胸动作，强化胸肌拉伸感",
		},
		{
			Name: "上斜哑铃飞鸟", Category: "胸部", Equipment: "哑铃",
			PrimaryMuscle: "胸大肌上束", SecondaryMuscles: "三角肌前束", Difficulty: "入门", Tempo: "3-1-1-1",
			BreathingCue: "展开吸气，夹拢呼气",
			Description:  "哑铃 · 30° 上斜角度孤立拉伸与雕塑上胸",
		},
		{
			Name: "龙门架夹胸", Category: "胸部", Equipment: "龙门架",
			PrimaryMuscle: "胸大肌中缝与下沿", SecondaryMuscles: "三角肌前束", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue:   "双臂打开吸气，向身前夹拢顶峰停顿呼气",
			Description:    "龙门架 · 全程恒定张力雕刻胸肌中缝与下沿轮廓",
			TutorialSteps:  "1. 滑轮调至高位或中位，前后弓步站稳，躯干微前倾 15°\n2. 挺胸沉肩，双肘保持固定微屈（约 15°–20°）\n3. 胸肌发力带动大臂沿弧线向腹前靠拢，像环抱大树一样挤压中缝\n4. 顶峰停顿 1 秒后缓慢控制打开至与肩同平",
			CommonMistakes: "避免变成推胸动作（肘部反复屈伸）；避免双臂过度向后拉扯伤肩前囊",
		},
		{
			Name: "龙门架低位夹胸", Category: "胸部", Equipment: "龙门架",
			PrimaryMuscle: "胸大肌上束与中缝", SecondaryMuscles: "三角肌前束", Difficulty: "进阶", Tempo: "2-1-1-1",
			BreathingCue: "下放吸气，向上向内夹拢呼气",
			Description:  "龙门架 · 滑轮置最低位由下向上划弧，精准挤压上胸内侧",
		},
		{
			Name: "蝴蝶机夹胸", Category: "胸部", Equipment: "固定器械",
			PrimaryMuscle: "胸大肌中束与中缝", SecondaryMuscles: "三角肌前束", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "打开吸气，夹拢呼气",
			Description:  "固定器械 · 安全稳定的孤立夹胸收尾动作，极致泵感",
		},
		{
			Name: "双杠臂屈伸", Category: "胸部", Equipment: "自重",
			PrimaryMuscle: "胸大肌下束", SecondaryMuscles: "肱三头肌、三角肌前束", Difficulty: "进阶", Tempo: "3-1-1-0",
			BreathingCue:   "缓慢下放吸气，发力撑起呼气",
			Description:    "自重/负重 · 上肢推力之王，躯干前倾重点强化下胸与三头",
			TutorialSteps:  "1. 双手撑于双杠，身体略微前倾约 20°–30°，双腿微屈交叉\n2. 沉肩收核心，控制 2–3 秒缓慢屈肘下放\n3. 下放至大臂略低于水平面，感受胸肌下沿拉伸\n4. 胸部与三头协同发力撑起，顶端肘部保持微屈",
			CommonMistakes: "避免耸肩或下放过深导致肩前侧疼痛；若想练胸请保持躯干前倾而非完全直立",
		},
		{
			Name: "俯卧撑", Category: "胸部", Equipment: "自重",
			PrimaryMuscle: "胸大肌", SecondaryMuscles: "肱三头肌、核心肌群", Difficulty: "入门", Tempo: "2-1-1-0",
			BreathingCue: "下放吸气，推起呼气",
			Description:  "自重 · 随时随地可练的经典胸推基础动作",
		},
		{
			Name: "钻石俯卧撑", Category: "胸部", Equipment: "自重",
			PrimaryMuscle: "胸肌内侧与肱三头肌", SecondaryMuscles: "三角肌前束、核心", Difficulty: "进阶", Tempo: "2-1-1-0",
			BreathingCue: "下放吸气，推起呼气",
			Description:  "自重 · 窄距手势高效强化胸肌中缝与肱三头肌",
		},

		// ==================== 背部 (20) ====================
		{
			Name: "引体向上", Category: "背部", Equipment: "自重",
			PrimaryMuscle: "背阔肌", SecondaryMuscles: "大圆肌、肱二头肌、中下斜方肌", Difficulty: "进阶", Tempo: "2-1-1-1",
			BreathingCue:   "上拉呼气，慢速下放吸气",
			Description:    "自重/负重 · 经典的背部宽厚王牌动作，全面雕刻倒三角",
			TutorialSteps:  "1. 略宽于肩正握单杠，自然悬垂后先做肩胛骨下沉启动\n2. 挺胸微仰，想象用双肘向身体两侧下方拉动，将上胸拉近单杠\n3. 顶峰夹紧背阔肌停顿 1 秒\n4. 控制 2–3 秒匀速下放至大臂完全伸展，不自由落体",
			CommonMistakes: "避免甩腿荡秋千借力；避免含胸圆肩只用手臂硬拉导致二头先酸",
		},
		{
			Name: "反手引体向上", Category: "背部", Equipment: "自重",
			PrimaryMuscle: "背阔肌下束与肱二头肌", SecondaryMuscles: "大圆肌、前臂", Difficulty: "进阶", Tempo: "2-1-1-1",
			BreathingCue: "上拉呼气，下放吸气",
			Description:  "自重 · 掌心朝向自己，更易发力且兼顾二头与下背阔",
		},
		{
			Name: "器械辅助引体向上", Category: "背部", Equipment: "固定器械",
			PrimaryMuscle: "背阔肌", SecondaryMuscles: "肱二头肌、中下斜方肌", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "上拉呼气，下放吸气",
			Description:  "固定器械 · 新手进阶标准引体向上的最佳阶梯训练",
		},
		{
			Name: "高位下拉", Category: "背部", Equipment: "龙门架",
			PrimaryMuscle: "背阔肌上外侧", SecondaryMuscles: "大圆肌、肱二头肌", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue:   "下拉呼气，还原吸气",
			Description:    "龙门架 · 经典背部宽度训练，友好替代并进阶引体向上",
			TutorialSteps:  "1. 调整膝垫压紧大腿，略宽于肩正握长杆，挺胸躯干微后仰 10°\n2. 先沉肩启动肩胛骨下抑，再由背阔肌带动肘部垂直向下拉\n3. 将横杆拉至锁骨上方，顶峰挤压背部停顿 1 秒\n4. 控制还原至双臂伸直，感受背阔肌充分拉伸",
			CommonMistakes: "避免大幅度向后甩腰借力；避免横杆拉到颈后增加肩关节受伤风险",
		},
		{
			Name: "对握高位下拉", Category: "背部", Equipment: "龙门架",
			PrimaryMuscle: "背阔肌中下束", SecondaryMuscles: "菱形肌、肱肌", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "下拉呼气，还原吸气",
			Description:  "龙门架 · V把/窄对握强化下背阔肌厚度与底部伸展",
		},
		{
			Name: "反握高位下拉", Category: "背部", Equipment: "龙门架",
			PrimaryMuscle: "背阔肌下沿", SecondaryMuscles: "肱二头肌、菱形肌", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "下拉呼气，还原吸气",
			Description:  "龙门架 · 与肩同宽反握，肘部贴身向后下方拉动刺激下背阔",
		},
		{
			Name: "单臂龙门架下拉", Category: "背部", Equipment: "龙门架",
			PrimaryMuscle: "单侧背阔肌", SecondaryMuscles: "核心抗旋转肌群", Difficulty: "进阶", Tempo: "2-1-1-1",
			BreathingCue: "下拉呼气，还原吸气",
			Description:  "龙门架 · 单侧精准孤立背阔肌，改善左右大小背",
		},
		{
			Name: "杠铃划船", Category: "背部", Equipment: "杠铃",
			PrimaryMuscle: "背阔肌与中背厚度", SecondaryMuscles: "菱形肌、斜方肌中下束、竖脊肌", Difficulty: "进阶", Tempo: "2-1-1-1",
			BreathingCue:   "拉向腹股沟时呼气，控制下放时吸气",
			Description:    "杠铃 · 复合型背部增厚王牌动作，全面强化后链稳定",
			TutorialSteps:  "1. 双脚与肩同宽站立，屈髋俯身约 45°，保持背部平直核心绷紧\n2. 略宽于肩正握或反握杠铃，双臂自然垂于肩下\n3. 背部发力带动手肘向后上方划弧，将杠铃拉向肚脐/下腹位置\n4. 顶峰夹紧肩胛骨 1 秒后匀速下放",
			CommonMistakes: "严禁弓腰圆背（易伤腰椎）；避免起身幅度过大用下背甩起重量",
		},
		{
			Name: "潘德雷划船", Category: "背部", Equipment: "杠铃",
			PrimaryMuscle: "上背与背阔肌", SecondaryMuscles: "竖脊肌、后束", Difficulty: "高手", Tempo: "2-0-1-1",
			BreathingCue: "每次落地吸气重设核心，爆发拉起呼气",
			Description:  "杠铃 · 躯干接近水平、每组触地重设的爆发力背部增厚动作",
		},
		{
			Name: "哑铃划船", Category: "背部", Equipment: "哑铃",
			PrimaryMuscle: "单侧背阔肌与中背", SecondaryMuscles: "菱形肌、后束、二头", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "拉起呼气，下放吸气",
			Description:  "哑铃 · 单侧支撑划船，大幅度拉伸并纠正左右发力不平衡",
		},
		{
			Name: "上斜凳哑铃划船", Category: "背部", Equipment: "哑铃",
			PrimaryMuscle: "中上背与背阔肌", SecondaryMuscles: "三角肌后束、菱形肌", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "拉起呼气，下放吸气",
			Description:  "哑铃 · 俯卧斜凳完全解放下背压力，纯粹孤立中上背",
		},
		{
			Name: "坐姿绳索划船", Category: "背部", Equipment: "龙门架",
			PrimaryMuscle: "中背菱形肌与背阔肌", SecondaryMuscles: "斜方肌中下束、肱二头肌", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "拉向腹部呼气，向前延展吸气",
			Description:  "龙门架 · 稳定刺激背部厚度与肩胛内收的黄金动作",
		},
		{
			Name: "宽握坐姿绳索划船", Category: "背部", Equipment: "龙门架",
			PrimaryMuscle: "上背斜方肌中束与菱形肌", SecondaryMuscles: "三角肌后束", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "拉向胸口呼气，还原吸气",
			Description:  "龙门架 · 宽把拉向胸口下方，专注雕塑上背立体感",
		},
		{
			Name: "T杆划船", Category: "背部", Equipment: "固定器械",
			PrimaryMuscle: "中上背厚度与背阔肌", SecondaryMuscles: "菱形肌、后束、竖脊肌", Difficulty: "进阶", Tempo: "2-1-1-1",
			BreathingCue: "拉起呼气，下放吸气",
			Description:  "杠铃/器械 · 极易上大重量的背部厚度王牌划船动作",
		},
		{
			Name: "器械高位划船", Category: "背部", Equipment: "固定器械",
			PrimaryMuscle: "背阔肌与大圆肌", SecondaryMuscles: "菱形肌、肱二头肌", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "下拉划向腰侧呼气，还原吸气",
			Description:  "固定器械 · 胸垫支撑防借力，单双侧皆可精准刺激背阔肌",
		},
		{
			Name: "器械坐姿划船", Category: "背部", Equipment: "固定器械",
			PrimaryMuscle: "中背与背阔肌", SecondaryMuscles: "三角肌后束、斜方肌", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "拉回呼气，还原吸气",
			Description:  "固定器械 · 零腰部压力安全雕刻背部中段厚度",
		},
		{
			Name: "直臂下压", Category: "背部", Equipment: "龙门架",
			PrimaryMuscle: "背阔肌孤立", SecondaryMuscles: "大圆肌、肱三头肌长头", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "下压至大腿前侧呼气，缓慢上抬吸气",
			Description:  "龙门架 · 排除手臂代偿、建立背阔肌神经募集感的神级动作",
		},
		{
			Name: "传统硬拉", Category: "背部", Equipment: "杠铃",
			PrimaryMuscle: "竖脊肌、臀大肌、腘绳肌", SecondaryMuscles: "背阔肌、斜方肌、核心与握力", Difficulty: "高手", Tempo: "2-1-1-0",
			BreathingCue:   "启动前腹式深吸气憋气建腹压，锁定顶端后呼气",
			Description:    "杠铃 · 全身力量与后链复合之王，提升整体神经募集与核心强度",
			TutorialSteps:  "1. 站距与髋同宽，杠铃位于脚掌正中上方，俯身略宽于腿握杠\n2. 挺胸沉肩夹紧腋下（激活背阔肌），臀部高于膝盖、低于肩部\n3. 吸气收紧腹压，双脚用力蹬地同时伸膝伸髋，杠铃紧贴胫骨与大腿上升\n4. 站直夹臀锁定（不过度后仰），沿原轨迹屈髋优先缓慢下放",
			CommonMistakes: "严禁圆背硬拉；避免杠铃远离小腿导致腰椎力臂暴增；避免顶峰过度反弓腰",
		},
		{
			Name: "架上硬拉", Category: "背部", Equipment: "杠铃",
			PrimaryMuscle: "上背斜方肌与竖脊肌", SecondaryMuscles: "臀大肌、握力", Difficulty: "进阶", Tempo: "2-1-1-0",
			BreathingCue: "建腹压拉起呼气，控制落架吸气",
			Description:  "杠铃 · 膝下安全杆起始的半程硬拉，超负荷强化上背厚度与锁定力",
		},
		{
			Name: "山羊挺身", Category: "背部", Equipment: "自重",
			PrimaryMuscle: "竖脊肌与下背", SecondaryMuscles: "臀大肌、腘绳肌", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "俯身吸气，挺起至身体成直线呼气",
			Description:  "自重/负重 · 强化下背防伤能力与后链耐力",
		},

		// ==================== 腿部 (22) ====================
		{
			Name: "杠铃深蹲", Category: "腿部", Equipment: "杠铃",
			PrimaryMuscle: "股四头肌与臀大肌", SecondaryMuscles: "腘绳肌、内收肌、核心竖脊肌", Difficulty: "进阶", Tempo: "3-1-1-0",
			BreathingCue:   "下蹲前深吸气建立腹内压，蹲起过粘滞点后呼气",
			Description:    "杠铃 · 下肢综合力量之王，全面塑造强健臀腿与核心",
			TutorialSteps:  "1. 将杠铃稳放于上背斜方肌上（高杠）或后束肩胛冈（低杠），双手紧握收紧上背\n2. 双脚略宽于肩，脚尖自然外展 15°–30°，核心吸气绷紧\n3. 屈髋屈膝同步下蹲，膝盖始终沿脚尖方向移动，蹲至大腿至少与地面平行\n4. 全脚掌发力垂直蹬起，保持躯干稳定不前倾塌腰",
			CommonMistakes: "避免膝盖内扣（X型腿）；避免脚后跟离地；避免底部骨盆大幅翻转眨眼",
		},
		{
			Name: "颈前杠铃深蹲", Category: "腿部", Equipment: "杠铃",
			PrimaryMuscle: "股四头肌", SecondaryMuscles: "上背竖脊肌、核心", Difficulty: "高手", Tempo: "3-1-1-0",
			BreathingCue: "吸气憋气下蹲，起身呼气",
			Description:  "杠铃 · 躯干更直立，极致刺激股四头肌前侧并减轻下背剪切力",
		},
		{
			Name: "高脚杯深蹲", Category: "腿部", Equipment: "哑铃",
			PrimaryMuscle: "股四头肌与臀大肌", SecondaryMuscles: "核心肌群", Difficulty: "入门", Tempo: "3-1-1-0",
			BreathingCue: "下蹲吸气，站起呼气",
			Description:  "哑铃/壶铃 · 胸前抱重自动纠正躯干直立，深蹲入门首选动作",
		},
		{
			Name: "哈克深蹲", Category: "腿部", Equipment: "固定器械",
			PrimaryMuscle: "股四头肌", SecondaryMuscles: "臀大肌", Difficulty: "入门", Tempo: "3-1-1-0",
			BreathingCue: "下放吸气，蹬起呼气",
			Description:  "固定器械 · 靠背稳定解放下背，安全冲击股四头肌极限深度",
		},
		{
			Name: "史密斯深蹲", Category: "腿部", Equipment: "史密斯",
			PrimaryMuscle: "股四头肌与臀大肌", SecondaryMuscles: "腘绳肌", Difficulty: "入门", Tempo: "3-1-1-0",
			BreathingCue: "下蹲吸气，起身呼气",
			Description:  "史密斯 · 双脚可略微前移，轨迹稳定精准雕琢股四或臀部",
		},
		{
			Name: "摆锤深蹲", Category: "腿部", Equipment: "固定器械",
			PrimaryMuscle: "股四头肌", SecondaryMuscles: "臀大肌", Difficulty: "进阶", Tempo: "3-1-1-0",
			BreathingCue: "下放吸气，蹬起呼气",
			Description:  "固定器械 · 独特弧线阻力曲线，底部极深屈膝强效打造大腿前侧",
		},
		{
			Name: "罗马尼亚硬拉", Category: "腿部", Equipment: "杠铃",
			PrimaryMuscle: "腘绳肌与臀大肌", SecondaryMuscles: "竖脊肌、核心", Difficulty: "进阶", Tempo: "3-1-1-0",
			BreathingCue:   "屈髋下放吸气，夹臀站起呼气",
			Description:    "杠铃 · 屈髋主导动作，深层拉伸并强化大腿后侧与翘臀线条",
			TutorialSteps:  "1. 站姿持杠于大腿前侧，双脚与髋同宽，膝盖保持固定微屈约 15°\n2. 保持背部绝对平直，想象用臀部向后推关车门，杠铃紧贴大腿与胫骨下滑\n3. 下放至膝下小腿中段、腘绳肌产生强烈拉伸感时停顿 1 秒\n4. 臀部与大腿后侧发力向前推髋站直",
			CommonMistakes: "避免变成深蹲（膝盖过度前移）；避免为了下放更低而弯腰弓背",
		},
		{
			Name: "哑铃罗马尼亚硬拉", Category: "腿部", Equipment: "哑铃",
			PrimaryMuscle: "腘绳肌与臀大肌", SecondaryMuscles: "竖脊肌、握力", Difficulty: "入门", Tempo: "3-1-1-0",
			BreathingCue: "下放吸气，推髋起身呼气",
			Description:  "哑铃 · 灵活易上手的大腿后侧与臀部塑形动作",
		},
		{
			Name: "相扑硬拉", Category: "腿部", Equipment: "杠铃",
			PrimaryMuscle: "臀大肌与大腿内收肌", SecondaryMuscles: "股四头肌、腘绳肌、竖脊肌", Difficulty: "进阶", Tempo: "2-1-1-0",
			BreathingCue: "吸气建腹压蹬地，锁定呼气",
			Description:  "杠铃 · 宽站距缩短拉距并减轻下背压力，重点强化臀腿内侧力量",
		},
		{
			Name: "腿举", Category: "腿部", Equipment: "固定器械",
			PrimaryMuscle: "股四头肌与臀大肌", SecondaryMuscles: "腘绳肌", Difficulty: "入门", Tempo: "3-1-1-0",
			BreathingCue: "下放吸气，蹬出呼气",
			Description:  "固定器械 · 45° 倒蹬安全上大重量，全面强化下肢推力",
		},
		{
			Name: "单腿腿举", Category: "腿部", Equipment: "固定器械",
			PrimaryMuscle: "单侧股四头肌与臀大肌", SecondaryMuscles: "腘绳肌", Difficulty: "进阶", Tempo: "3-1-1-0",
			BreathingCue: "下放吸气，蹬出呼气",
			Description:  "固定器械 · 单侧下肢发力纠正左右腿围与力量差异",
		},
		{
			Name: "坐姿腿屈伸", Category: "腿部", Equipment: "固定器械",
			PrimaryMuscle: "股四头肌（含股直肌）", SecondaryMuscles: "无（单关节孤立）", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "踢起顶峰停顿呼气，慢放吸气",
			Description:  "固定器械 · 精准孤立雕刻大腿前侧分离度与膝盖稳定",
		},
		{
			Name: "腿弯举", Category: "腿部", Equipment: "固定器械",
			PrimaryMuscle: "腘绳肌", SecondaryMuscles: "腓肠肌", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "弯举呼气，慢放吸气",
			Description:  "固定器械 · 专门强化大腿后侧腘绳肌厚度与防伤能力",
		},
		{
			Name: "坐姿腿弯举", Category: "腿部", Equipment: "固定器械",
			PrimaryMuscle: "腘绳肌", SecondaryMuscles: "腓肠肌", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "下压弯举呼气，慢放吸气",
			Description:  "固定器械 · 屈髋位使腘绳肌起始更充分拉伸，增肌效率极高",
		},
		{
			Name: "箭步蹲", Category: "腿部", Equipment: "哑铃",
			PrimaryMuscle: "股四头肌与臀大肌", SecondaryMuscles: "核心稳定肌群", Difficulty: "入门", Tempo: "2-1-1-0",
			BreathingCue: "下蹲吸气，蹬起呼气",
			Description:  "哑铃/杠铃 · 经典单腿动态训练，兼顾臀腿塑形与平衡控制",
		},
		{
			Name: "后撤箭步蹲", Category: "腿部", Equipment: "哑铃",
			PrimaryMuscle: "臀大肌与股四头肌", SecondaryMuscles: "腘绳肌", Difficulty: "入门", Tempo: "2-1-1-0",
			BreathingCue: "后撤下蹲吸气，前脚蹬起呼气",
			Description:  "哑铃 · 对膝盖更友好，重心更易偏向臀部发力",
		},
		{
			Name: "保加利亚分腿蹲", Category: "腿部", Equipment: "哑铃",
			PrimaryMuscle: "臀大肌与股四头肌", SecondaryMuscles: "腘绳肌、臀中肌", Difficulty: "进阶", Tempo: "3-1-1-0",
			BreathingCue: "控制下蹲吸气，前脚蹬起呼气",
			Description:  "哑铃 · 单腿臀腿深度撕裂王牌动作，塑形与力量兼得",
		},
		{
			Name: "杠铃臀推", Category: "腿部", Equipment: "杠铃",
			PrimaryMuscle: "臀大肌", SecondaryMuscles: "腘绳肌、核心", Difficulty: "入门", Tempo: "2-1-1-2",
			BreathingCue: "下放吸气，顶髋夹臀停顿 1–2 秒呼气",
			Description:  "杠铃 · 臀大肌峰值收缩首选王牌动作，高效提升臀围与髋伸爆发",
		},
		{
			Name: "器械髋外展", Category: "腿部", Equipment: "固定器械",
			PrimaryMuscle: "臀中肌与臀小肌", SecondaryMuscles: "臀大肌外上侧", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "向外打开呼气，慢收吸气",
			Description:  "固定器械 · 饱满臀部外侧轮廓、改善臀凹陷必备动作",
		},
		{
			Name: "器械髋内收", Category: "腿部", Equipment: "固定器械",
			PrimaryMuscle: "大腿内收肌群", SecondaryMuscles: "核心骨盆稳定", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "向内夹拢呼气，慢放吸气",
			Description:  "固定器械 · 紧致大腿内侧线条并提升深蹲下肢稳定性",
		},
		{
			Name: "站姿提踵", Category: "腿部", Equipment: "固定器械",
			PrimaryMuscle: "小腿腓肠肌", SecondaryMuscles: "比目鱼肌", Difficulty: "入门", Tempo: "2-2-1-1",
			BreathingCue: "踮起停顿呼气，慢放底部充分拉伸吸气",
			Description:  "器械/自重 · 底部充分拉伸与顶峰停顿高效强化小腿",
		},
		{
			Name: "坐姿提踵", Category: "腿部", Equipment: "固定器械",
			PrimaryMuscle: "小腿比目鱼肌", SecondaryMuscles: "腓肠肌", Difficulty: "入门", Tempo: "2-2-1-1",
			BreathingCue: "踮起呼气，慢放拉伸吸气",
			Description:  "固定器械 · 屈膝位精准强化小腿深层比目鱼肌厚度",
		},

		// ==================== 肩部 (16) ====================
		{
			Name: "杠铃推举", Category: "肩部", Equipment: "杠铃",
			PrimaryMuscle: "三角肌前束与中束", SecondaryMuscles: "肱三头肌、上胸、核心", Difficulty: "进阶", Tempo: "2-1-1-0",
			BreathingCue:   "下放吸气，推过头顶呼气",
			Description:    "杠铃 · 站姿过顶推举经典动作，全面强化肩部与全身核心稳定",
			TutorialSteps:  "1. 站距与肩同宽，略宽于肩正握杠铃托于锁骨前侧，夹臀收紧核心\n2. 手肘微向前顶，手腕中立，头部微后仰让出垂直上推通道\n3. 肩部发力垂直向上推起，杠铃过额头后头部微向前探至耳侧锁定\n4. 匀速控制下放回锁骨位置",
			CommonMistakes: "避免大幅度反弓下腰变成站姿上斜卧推；避免推起时耸肩",
		},
		{
			Name: "坐姿杠铃推举", Category: "肩部", Equipment: "杠铃",
			PrimaryMuscle: "三角肌前束与中束", SecondaryMuscles: "肱三头肌、上斜方肌", Difficulty: "进阶", Tempo: "2-1-1-0",
			BreathingCue: "下放吸气，推起呼气",
			Description:  "杠铃 · 有靠背支撑可减少下肢借力，专注肩部大重量推力",
		},
		{
			Name: "坐姿哑铃推举", Category: "肩部", Equipment: "哑铃",
			PrimaryMuscle: "三角肌前束与中束", SecondaryMuscles: "肱三头肌", Difficulty: "入门", Tempo: "3-1-1-0",
			BreathingCue: "下放吸气，推起呼气",
			Description:  "哑铃 · 80° 靠背安全高效打造饱满圆润的立体肩部",
		},
		{
			Name: "阿诺德哑铃推举", Category: "肩部", Equipment: "哑铃",
			PrimaryMuscle: "三角肌前中束", SecondaryMuscles: "肱三头肌", Difficulty: "进阶", Tempo: "3-1-1-0",
			BreathingCue: "旋转下放吸气，旋腕推起呼气",
			Description:  "哑铃 · 结合旋腕路径同时深度刺激三角肌前束与中束",
		},
		{
			Name: "史密斯肩推", Category: "肩部", Equipment: "史密斯",
			PrimaryMuscle: "三角肌前束与中束", SecondaryMuscles: "肱三头肌", Difficulty: "入门", Tempo: "3-1-1-0",
			BreathingCue: "下放吸气，推起呼气",
			Description:  "史密斯 · 固定轨道专注推肩发力，力竭安全可控",
		},
		{
			Name: "器械坐姿推肩", Category: "肩部", Equipment: "固定器械",
			PrimaryMuscle: "三角肌前束与中束", SecondaryMuscles: "肱三头肌", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "下放吸气，推起呼气",
			Description:  "固定器械 · 新手肩部力量与泵感建立首选器械",
		},
		{
			Name: "哑铃侧平举", Category: "肩部", Equipment: "哑铃",
			PrimaryMuscle: "三角肌中束", SecondaryMuscles: "斜方肌上束", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue:   "抬起呼气，慢放吸气",
			Description:    "哑铃 · 增加肩宽与头肩比的核心孤立动作",
			TutorialSteps:  "1. 站姿双脚与肩同宽，躯干微前倾 10°，双手持哑铃于体侧略偏前\n2. 沉肩锁死斜方肌，肘部保持微屈，大臂沿肩胛骨平面（斜前 30°）向远端平举\n3. 抬至与肩同高停顿 1 秒，保持肘部略高于或平齐于手腕\n4. 控制 2 秒缓慢下放至离身体一拳处保持张力",
			CommonMistakes: "避免重量过大耸肩甩腰借力；避免手腕高于手肘导致肩峰挤压",
		},
		{
			Name: "坐姿哑铃侧平举", Category: "肩部", Equipment: "哑铃",
			PrimaryMuscle: "三角肌中束", SecondaryMuscles: "无（高孤立）", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "平举呼气，慢放吸气",
			Description:  "哑铃 · 坐姿消除下肢借力，极致孤立刺激三角肌中束",
		},
		{
			Name: "绳索单臂侧平举", Category: "肩部", Equipment: "龙门架",
			PrimaryMuscle: "三角肌中束", SecondaryMuscles: "核心抗侧屈", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "拉起呼气，慢放吸气",
			Description:  "龙门架 · 滑轮调至腕高，底部拉长位即享持续高张力",
		},
		{
			Name: "器械侧平举", Category: "肩部", Equipment: "固定器械",
			PrimaryMuscle: "三角肌中束", SecondaryMuscles: "斜方肌", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "抬起呼气，慢放吸气",
			Description:  "固定器械 · 肘部直接发力杜绝小臂代偿，适合递减组冲刺",
		},
		{
			Name: "绳索面拉", Category: "肩部", Equipment: "龙门架",
			PrimaryMuscle: "三角肌后束与肩袖肌群", SecondaryMuscles: "中下斜方肌、菱形肌", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "拉向额头两侧呼气，慢放吸气",
			Description:  "龙门架 · 改善圆肩驼背、强化后束与保护肩关节健康的必练动作",
		},
		{
			Name: "反向蝴蝶机飞鸟", Category: "肩部", Equipment: "固定器械",
			PrimaryMuscle: "三角肌后束", SecondaryMuscles: "菱形肌、中斜方肌", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "向后展开呼气，慢收吸气",
			Description:  "固定器械 · 精准孤立雕刻后束，打造 3D 立体南瓜肩",
		},
		{
			Name: "俯身哑铃飞鸟", Category: "肩部", Equipment: "哑铃",
			PrimaryMuscle: "三角肌后束", SecondaryMuscles: "中斜方肌、菱形肌", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "展开呼气，下放吸气",
			Description:  "哑铃 · 俯身 45°–60° 向两侧水平外展，居家与铁馆通用后束动作",
		},
		{
			Name: "绳索后束交叉拉", Category: "肩部", Equipment: "龙门架",
			PrimaryMuscle: "三角肌后束", SecondaryMuscles: "菱形肌", Difficulty: "进阶", Tempo: "2-1-1-1",
			BreathingCue: "向斜后下方拉开呼气，慢收吸气",
			Description:  "龙门架 · 高位交叉无把拉绳，全程顺应后束肌纤维走向",
		},
		{
			Name: "哑铃前平举", Category: "肩部", Equipment: "哑铃",
			PrimaryMuscle: "三角肌前束", SecondaryMuscles: "上胸肌群", Difficulty: "入门", Tempo: "2-1-1-0",
			BreathingCue: "抬起呼气，慢放吸气",
			Description:  "哑铃 · 孤立强化三角肌前束线条",
		},
		{
			Name: "哑铃耸肩", Category: "肩部", Equipment: "哑铃",
			PrimaryMuscle: "斜方肌上束", SecondaryMuscles: "前臂握力", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "垂直向上耸肩停顿呼气，慢放吸气",
			Description:  "哑铃/杠铃 · 强化斜方肌上束厚度与颈肩力量",
		},

		// ==================== 手臂 (18) ====================
		{
			Name: "哑铃弯举", Category: "手臂", Equipment: "哑铃",
			PrimaryMuscle: "肱二头肌", SecondaryMuscles: "肱肌、前臂屈肌", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "弯举呼气，控制下放吸气",
			Description:  "哑铃 · 经典肱二头肌围度与肌峰训练动作",
		},
		{
			Name: "上斜哑铃弯举", Category: "手臂", Equipment: "哑铃",
			PrimaryMuscle: "肱二头肌长头", SecondaryMuscles: "肱肌", Difficulty: "入门", Tempo: "3-1-1-1",
			BreathingCue: "弯举呼气，慢放拉伸吸气",
			Description:  "哑铃 · 45°–60° 斜凳使大臂后伸，极致拉长刺激二头长头肌峰",
		},
		{
			Name: "集中弯举", Category: "手臂", Equipment: "哑铃",
			PrimaryMuscle: "肱二头肌短头与肌峰", SecondaryMuscles: "肱肌", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "弯举挤压呼气，慢放吸气",
			Description:  "哑铃 · 坐姿大臂抵住大腿内侧，零借力精雕二头肌峰",
		},
		{
			Name: "杠铃弯举", Category: "手臂", Equipment: "杠铃",
			PrimaryMuscle: "肱二头肌整体围度", SecondaryMuscles: "肱肌、前臂", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "弯举呼气，慢放吸气",
			Description:  "杠铃/曲杆 · 打造手臂围度的大重量复合二头基础动作",
		},
		{
			Name: "EZ曲杆弯举", Category: "手臂", Equipment: "杠铃",
			PrimaryMuscle: "肱二头肌与肱肌", SecondaryMuscles: "前臂肱桡肌", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "弯举呼气，慢放吸气",
			Description:  "曲杆 · 符合手腕自然外旋角度，大幅减轻腕关节压力",
		},
		{
			Name: "锤式弯举", Category: "手臂", Equipment: "哑铃",
			PrimaryMuscle: "肱肌与肱桡肌", SecondaryMuscles: "肱二头肌长头、前臂", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "弯举呼气，慢放吸气",
			Description:  "哑铃 · 对握姿势重点加厚手臂外侧与前臂粗度",
		},
		{
			Name: "牧师凳弯举", Category: "手臂", Equipment: "固定器械",
			PrimaryMuscle: "肱二头肌短头", SecondaryMuscles: "肱肌", Difficulty: "入门", Tempo: "3-1-1-1",
			BreathingCue: "弯举呼气，控制下放吸气",
			Description:  "器械/曲杆 · 锁死大臂彻底杜绝晃动借力，极强泵感",
		},
		{
			Name: "绳索低位弯举", Category: "手臂", Equipment: "龙门架",
			PrimaryMuscle: "肱二头肌", SecondaryMuscles: "前臂", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "弯举呼气，慢放吸气",
			Description:  "龙门架 · 底部到顶峰全程保持恒定阻力张力",
		},
		{
			Name: "绳索锤式弯举", Category: "手臂", Equipment: "龙门架",
			PrimaryMuscle: "肱肌与前臂肱桡肌", SecondaryMuscles: "肱二头肌", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "拉起呼气，慢放吸气",
			Description:  "龙门架 · 使用麻绳对握，流畅刺激手臂外侧线条",
		},
		{
			Name: "反握杠铃弯举", Category: "手臂", Equipment: "杠铃",
			PrimaryMuscle: "前臂伸肌与肱桡肌", SecondaryMuscles: "肱肌", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "弯举呼气，慢放吸气",
			Description:  "杠铃/曲杆 · 掌心朝下弯举，专攻粗壮小臂与握力",
		},
		{
			Name: "绳索下压", Category: "手臂", Equipment: "龙门架",
			PrimaryMuscle: "肱三头肌外侧头与内侧头", SecondaryMuscles: "前臂稳定", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "下压到底呼气，慢收吸气",
			Description:  "龙门架 · 经典麻绳/直杆三头孤立雕刻动作，手肘紧贴体侧",
		},
		{
			Name: "绳索直杆下压", Category: "手臂", Equipment: "龙门架",
			PrimaryMuscle: "肱三头肌外侧头", SecondaryMuscles: "肱三头肌内侧头", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "下压呼气，慢放吸气",
			Description:  "龙门架 · 稳定好上重量的肱三头肌基础强化动作",
		},
		{
			Name: "绳索单臂下压", Category: "手臂", Equipment: "龙门架",
			PrimaryMuscle: "单侧肱三头肌", SecondaryMuscles: "核心抗旋转", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "下压呼气，还原吸气",
			Description:  "龙门架 · 单侧孤立改善左右手臂围度不均",
		},
		{
			Name: "绳索过头臂屈伸", Category: "手臂", Equipment: "龙门架",
			PrimaryMuscle: "肱三头肌长头", SecondaryMuscles: "肱三头肌外侧头", Difficulty: "入门", Tempo: "3-1-1-1",
			BreathingCue: "前上方伸肘呼气，控制收回拉伸吸气",
			Description:  "龙门架 · 屈肩位充分拉长三头长头，决定大臂后侧视觉围度",
		},
		{
			Name: "哑铃颈后臂屈伸", Category: "手臂", Equipment: "哑铃",
			PrimaryMuscle: "肱三头肌长头", SecondaryMuscles: "肱三头肌外侧头", Difficulty: "入门", Tempo: "3-1-1-0",
			BreathingCue: "下放拉伸吸气，伸肘举起呼气",
			Description:  "哑铃 · 单手或双手高举过头，深度拉伸肱三头肌长头",
		},
		{
			Name: "仰卧杠铃臂屈伸", Category: "手臂", Equipment: "杠铃",
			PrimaryMuscle: "肱三头肌长头与外侧头", SecondaryMuscles: "前臂", Difficulty: "进阶", Tempo: "3-1-1-0",
			BreathingCue: "下放至额头后方吸气，伸肘推起呼气",
			Description:  "曲杆 · 经典碎颅者三头围度王牌动作，大臂略后倾张力更足",
		},
		{
			Name: "窄距杠铃卧推", Category: "手臂", Equipment: "杠铃",
			PrimaryMuscle: "肱三头肌整体力量", SecondaryMuscles: "胸大肌内侧、三角肌前束", Difficulty: "进阶", Tempo: "3-1-1-0",
			BreathingCue: "下放吸气，推起呼气",
			Description:  "杠铃 · 与肩同宽握距，上大重量突破三头力量瓶颈",
		},
		{
			Name: "坐姿器械臂屈伸", Category: "手臂", Equipment: "固定器械",
			PrimaryMuscle: "肱三头肌", SecondaryMuscles: "下胸、三角肌前束", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "下压呼气，慢收吸气",
			Description:  "固定器械 · 模拟双杠臂屈伸但零肩部风险，泵感极强",
		},

		// ==================== 核心 (12) ====================
		{
			Name: "平板支撑", Category: "核心", Equipment: "自重",
			PrimaryMuscle: "腹横肌与深层核心", SecondaryMuscles: "腹直肌、竖脊肌、肩部稳定", Difficulty: "入门", Tempo: "静态计时",
			BreathingCue:   "保持平稳浅而稳的腹式呼吸，切忌全程憋气",
			Description:    "自重计时 · 经典等长抗伸展核心稳定性训练",
			TutorialSteps:  "1. 肘部位于肩部正下方支撑，双脚并拢或与髋同宽脚尖点地\n2. 夹紧臀部、微做骨盆后倾，使耳、肩、髋、踝呈一条直线\n3. 腹部主动向脊柱方向收紧，保持颈部自然中立看地面\n4. 保持均匀呼吸直至目标时长",
			CommonMistakes: "严禁塌腰（腰部酸痛说明核心失守）；避免撅屁股过高或低头耸肩",
		},
		{
			Name: "侧平板支撑", Category: "核心", Equipment: "自重",
			PrimaryMuscle: "腹内外斜肌与腰方肌", SecondaryMuscles: "臀中肌、肩部稳定", Difficulty: "入门", Tempo: "静态计时",
			BreathingCue: "保持匀速呼吸，收紧下侧腰腹",
			Description:  "自重计时 · 强化侧腹抗侧屈稳定与脊柱保护",
		},
		{
			Name: "卷腹", Category: "核心", Equipment: "自重",
			PrimaryMuscle: "腹直肌上段", SecondaryMuscles: "腹内外斜肌", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "卷起时用力吐气排空腹部，下放吸气",
			Description:  "自重 · 专注胸椎卷曲而非仰卧起坐，安全雕刻马甲线",
		},
		{
			Name: "反向卷腹", Category: "核心", Equipment: "自重",
			PrimaryMuscle: "腹直肌下段", SecondaryMuscles: "髂腰肌", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "卷髋抬臀呼气，控制下放吸气",
			Description:  "自重 · 骨盆后倾卷离地面，精准刺激下腹部",
		},
		{
			Name: "空中自行车", Category: "核心", Equipment: "自重",
			PrimaryMuscle: "腹直肌与腹内外斜肌", SecondaryMuscles: "髋屈肌", Difficulty: "入门", Tempo: "2-0-2-0",
			BreathingCue: "每次转体节奏呼气，不憋气",
			Description:  "自重 · 动态交替转体，高效全面燃脂与雕刻侧腹线条",
		},
		{
			Name: "悬垂举腿", Category: "核心", Equipment: "自重",
			PrimaryMuscle: "腹直肌下段与整段", SecondaryMuscles: "前臂握力、背阔肌稳定", Difficulty: "进阶", Tempo: "2-1-1-1",
			BreathingCue: "卷髋举腿呼气，慢放吸气",
			Description:  "自重 · 高难度高效下腹王牌，关键在于骨盆向上卷曲",
		},
		{
			Name: "悬垂屈膝举腿", Category: "核心", Equipment: "自重",
			PrimaryMuscle: "腹直肌下段", SecondaryMuscles: "前臂握力", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "提膝卷髋呼气，慢放吸气",
			Description:  "自重 · 悬垂举腿友好进阶版，减少大腿前侧代偿",
		},
		{
			Name: "绳索跪姿卷腹", Category: "核心", Equipment: "龙门架",
			PrimaryMuscle: "腹直肌整段厚度", SecondaryMuscles: "腹内外斜肌", Difficulty: "入门", Tempo: "2-1-1-1",
			BreathingCue: "向下卷腹吐气，还原吸气",
			Description:  "龙门架 · 可持续渐进加重打造立体清晰块状腹肌",
		},
		{
			Name: "健腹轮滚轮", Category: "核心", Equipment: "自重",
			PrimaryMuscle: "腹直肌与深层核心", SecondaryMuscles: "背阔肌、肩部稳定", Difficulty: "进阶", Tempo: "3-1-1-0",
			BreathingCue: "前滚吸气收腹，拉回呼气",
			Description:  "自重 · 极强抗伸展核心动作，始终保持微拱背不塌腰",
		},
		{
			Name: "俄罗斯转体", Category: "核心", Equipment: "自重",
			PrimaryMuscle: "腹内外斜肌", SecondaryMuscles: "腹直肌", Difficulty: "入门", Tempo: "1-0-1-0",
			BreathingCue: "每次转体伴随短促呼气",
			Description:  "自重/药球 · 强化核心旋转力量与人鱼线",
		},
		{
			Name: "龙门架伐木转体", Category: "核心", Equipment: "龙门架",
			PrimaryMuscle: "腹内外斜肌与核心旋转", SecondaryMuscles: "肩部、臀部稳定", Difficulty: "入门", Tempo: "2-1-1-0",
			BreathingCue: "发力转体呼气，控制还原吸气",
			Description:  "龙门架 · 功能性旋转核心训练，兼顾运动表现与腰线雕塑",
		},
		{
			Name: "死虫式核心控制", Category: "核心", Equipment: "自重",
			PrimaryMuscle: "腹横肌与骨盆核心稳定", SecondaryMuscles: "腹直肌", Difficulty: "入门", Tempo: "3-1-2-0",
			BreathingCue: "伸展对侧手脚时缓慢吐气，下背死死贴地",
			Description:  "自重 · 零腰椎压力的深层核心激活与腰痛康复神技",
		},

		// ==================== 有氧 (12) ====================
		{
			Name: "跑步机慢跑", Category: "有氧", Equipment: "有氧器械",
			PrimaryMuscle: "心肺耐力与下肢耐力", SecondaryMuscles: "核心肌群", Difficulty: "入门", Tempo: "稳态计时",
			BreathingCue: "建议两步一吸、两步一呼，保持 Zone 2 有氧心率",
			Description:  "有氧计时 · 经典稳态心肺燃脂训练，提升基础代谢与耐力",
		},
		{
			Name: "爬坡快走", Category: "有氧", Equipment: "有氧器械",
			PrimaryMuscle: "臀腿耐力与心肺燃脂", SecondaryMuscles: "小腿肌群", Difficulty: "入门", Tempo: "稳态计时",
			BreathingCue: "深长均匀呼吸，坡度 8–12%、速度 4.5–5.5 km/h",
			Description:  "有氧计时 · 低冲击护膝高效燃脂有氧，力量训练后绝配",
		},
		{
			Name: "跑步机间歇冲刺", Category: "有氧", Equipment: "有氧器械",
			PrimaryMuscle: "无氧爆发与心肺极限", SecondaryMuscles: "全身肌群", Difficulty: "进阶", Tempo: "HIIT 间歇",
			BreathingCue: "冲刺段有力呼吸，恢复段深吸慢呼降心率",
			Description:  "有氧计时 · 高强度间歇冲刺（HIIT），短时高效提升后燃效应",
		},
		{
			Name: "动感单车", Category: "有氧", Equipment: "有氧器械",
			PrimaryMuscle: "股四头肌与心肺功能", SecondaryMuscles: "臀大肌、小腿", Difficulty: "入门", Tempo: "稳态/间歇",
			BreathingCue: "跟随踏频保持均匀深呼吸，避免憋气",
			Description:  "有氧计时 · 零落地冲击的高效下肢耐力与心肺训练",
		},
		{
			Name: "风阻单车", Category: "有氧", Equipment: "有氧器械",
			PrimaryMuscle: "全身心肺爆发", SecondaryMuscles: "上肢推拉与下肢", Difficulty: "进阶", Tempo: "HIIT 间歇",
			BreathingCue: "高强度冲刺配合深快呼吸，手脚协同发力",
			Description:  "有氧计时 · 手脚联动风阻器械，CrossFit 级燃脂杀手",
		},
		{
			Name: "划船机", Category: "有氧", Equipment: "有氧器械",
			PrimaryMuscle: "全身协调与心肺耐力", SecondaryMuscles: "腿部、背部、核心", Difficulty: "入门", Tempo: "蹬腿-后仰-拉臂",
			BreathingCue: "发力后拉吐气，回桨滑行吸气",
			Description:  "有氧计时 · 调动全身 85% 肌群的低冲击高效燃脂有氧",
		},
		{
			Name: "楼梯机", Category: "有氧", Equipment: "有氧器械",
			PrimaryMuscle: "臀大肌、股四头肌与心肺", SecondaryMuscles: "小腿", Difficulty: "进阶", Tempo: "稳态计时",
			BreathingCue: "挺胸少扶把，保持稳定均匀呼吸",
			Description:  "有氧计时 · 燃脂同时提臀的高强度台阶攀登有氧",
		},
		{
			Name: "椭圆机", Category: "有氧", Equipment: "有氧器械",
			PrimaryMuscle: "全身耐力与心肺", SecondaryMuscles: "臀腿、手臂", Difficulty: "入门", Tempo: "稳态计时",
			BreathingCue: "平稳顺畅呼吸，全脚掌贴合踏板",
			Description:  "有氧计时 · 极低关节冲击，大体重与膝盖敏感人群首选",
		},
		{
			Name: "跳绳", Category: "有氧", Equipment: "自重",
			PrimaryMuscle: "心肺爆发与小腿弹性", SecondaryMuscles: "核心、手腕", Difficulty: "入门", Tempo: "间歇计时",
			BreathingCue: "前脚掌轻盈落地，保持连贯节律呼吸",
			Description:  "有氧计时 · 燃脂效率极高的便携全身心肺训练",
		},
		{
			Name: "战绳甩绳", Category: "有氧", Equipment: "有氧器械",
			PrimaryMuscle: "心肺爆发与肩臂核心", SecondaryMuscles: "下肢半蹲稳定", Difficulty: "进阶", Tempo: "20s-40s 间歇",
			BreathingCue: "保持连续短促呼吸，核心全程绷紧",
			Description:  "有氧计时 · 极强上肢代谢压力与全身 HIIT 心肺体能训练",
		},
		{
			Name: "波比跳", Category: "有氧", Equipment: "自重",
			PrimaryMuscle: "全身心肺与爆发力", SecondaryMuscles: "胸、核心、下肢", Difficulty: "进阶", Tempo: "连贯爆发",
			BreathingCue: "下蹲撑地吸气，起跳击掌呼气",
			Description:  "有氧计时 · 无器械全身综合燃脂王牌体能动作",
		},
		{
			Name: "壶铃摇摆", Category: "有氧", Equipment: "哑铃",
			PrimaryMuscle: "臀大肌、腘绳肌与心肺", SecondaryMuscles: "核心、握力", Difficulty: "进阶", Tempo: "髋部爆发",
			BreathingCue: "后摆屈髋吸气，爆发顶髋甩起短促呼气",
			Description:  "有氧/后链 · 髋铰链爆发力与高效燃脂完美结合",
		},
	}

	for i := range list {
		enrichExerciseTutorial(&list[i])
	}
	return list
}

// enrichExerciseTutorial 为每个动作补齐标准 3-4 步动作教学与常见避坑要点，保证 100% 完整度
func enrichExerciseTutorial(ex *model.Exercise) {
	if ex.Equipment == "" {
		ex.Equipment = "自由器械"
	}
	if ex.Difficulty == "" {
		ex.Difficulty = "入门"
	}
	if ex.Tempo == "" {
		ex.Tempo = "2-1-1-0"
	}
	if ex.BreathingCue == "" {
		ex.BreathingCue = "离心还原吸气，向心发力呼气"
	}
	if ex.TutorialSteps == "" {
		switch ex.Category {
		case "胸部":
			ex.TutorialSteps = "1. 稳定身体姿态，收紧肩胛骨贴合靠垫/凳面，挺胸沉肩\n2. 调整握距与大臂夹角约 45°–60°，保持手腕中立对齐小臂\n3. 慢速离心下放/展开 2–3 秒，充分感受胸肌拉伸张力\n4. 胸大肌主导发力推起或夹拢，顶峰停顿挤压 1 秒后控制还原"
		case "背部":
			ex.TutorialSteps = "1. 保持脊柱中立、核心收紧，启动前先做肩胛骨下沉与微后缩\n2. 想象双手只是挂钩，用背部肌群带动肘部沿目标轨迹拉动\n3. 拉至动作末端夹紧肩胛骨停顿 1 秒，感受目标背肌饱满收缩\n4. 慢速控制 2 秒完全还原，感受背肌充分延展"
		case "腿部":
			ex.TutorialSteps = "1. 调整站距或器械座椅，使关节转轴对齐器械轴心，核心绷紧\n2. 下放/离心阶段匀速控制 2–3 秒，膝盖始终沿脚尖方向稳定运行\n3. 到达有效活动度底端时保持张力不松懈反弹\n4. 目标臀腿肌群发力推起/收缩，顶端膝关节保持微屈不锁死"
		case "肩部":
			ex.TutorialSteps = "1. 挺胸收腹并保持肩部下沉，避免斜方肌提前耸起代偿\n2. 选择可控重量，沿肩胛骨平面顺畅推起或外展至目标高度\n3. 顶峰稍作停顿感受三角肌灼热收缩，手腕保持稳定中立\n4. 慢速离心下放 2 秒，全程保持肩部持续张力"
		case "手臂":
			ex.TutorialSteps = "1. 固定大臂紧贴体侧或靠垫，保持身体稳定不前后晃动\n2. 仅通过肘关节屈伸发力，充分收缩目标二头或三头肌群\n3. 顶峰挤压停顿 1 秒，建立清晰的神经肌肉募集感\n4. 慢速离心下放 2–3 秒至充分伸展，不靠惯性甩动重量"
		case "核心":
			ex.TutorialSteps = "1. 摆正骨盆与脊柱中立位，收紧深层腹横肌避免腰椎代偿\n2. 以腹肌主动卷曲或抗伸展发力，放慢节奏追求质量而非速度\n3. 动作顶点配合吐气增强腹部挤压感，停顿 1 秒\n4. 控制缓慢还原，全程保持核心持续紧张"
		case "有氧":
			ex.TutorialSteps = "1. 前 3–5 分钟先以低强度热身，让心率与关节滑液逐步进入状态\n2. 保持良好身体姿态（挺胸不驼背），维持目标燃脂心率区间\n3. 配合平稳有节奏的呼吸，按计划完成设定时长或间歇组\n4. 结束后安排 2–3 分钟慢速冷身，待心率回落再下器械"
		default:
			ex.TutorialSteps = "1. 稳定身体核心并调整好安全重量与起始姿态\n2. 控制离心阶段慢放 2–3 秒，保持目标肌群持续张力\n3. 发力阶段吐气稳定完成动作全幅度\n4. 全程专注发力感，避免盲目追求大重量变形"
		}
	}
	if ex.CommonMistakes == "" {
		switch ex.Category {
		case "胸部":
			ex.CommonMistakes = "避免耸肩圆肩导致三角肌前束代偿；避免手肘过度外展 90° 挤压肩峰；避免底端反弹借力"
		case "背部":
			ex.CommonMistakes = "避免只用手臂硬拉导致二头先力竭；避免借势大幅甩腰或含胸圆背"
		case "腿部":
			ex.CommonMistakes = "避免膝盖内扣或顶峰完全锁死膝关节；避免下放过快失去控制或塌腰"
		case "肩部":
			ex.CommonMistakes = "避免重量过大耸肩甩身体借力；避免手腕高于手肘或动作幅度超出肩关节舒适区"
		case "手臂":
			ex.CommonMistakes = "避免大臂前后大幅摆动或借腰部惯性甩起重量；避免离心阶段自由落体"
		case "核心":
			ex.CommonMistakes = "避免下背离地塌腰或用手猛抱后脑勺拉扯颈椎；避免全程憋气"
		case "有氧":
			ex.CommonMistakes = "避免双手死死撑在扶手上大幅卸力；避免空腹高强度冲刺头晕或不做热身冷身"
		default:
			ex.CommonMistakes = "避免借力甩重量、关节过度锁死以及全程憋气"
		}
	}
	ex.UserID = 0
	ex.IsCustom = false
}

// DefaultFoods 返回系统预置常见健身与中式日常食物列表（130+ 种，营养数据按每100g计）
func DefaultFoods() []model.Food {
	foods := []model.Food{
		// ==================== 主食 (28) ====================
		{Name: "白米饭", Category: "主食", Calories: 116, Protein: 2.6, Carbs: 25.9, Fat: 0.3},
		{Name: "糙米饭", Category: "主食", Calories: 111, Protein: 2.6, Carbs: 23.0, Fat: 0.9},
		{Name: "黑米饭", Category: "主食", Calories: 122, Protein: 3.1, Carbs: 25.8, Fat: 0.8},
		{Name: "燕麦片", Category: "主食", Calories: 377, Protein: 13.5, Carbs: 66.3, Fat: 6.7},
		{Name: "全麦面包", Category: "主食", Calories: 247, Protein: 10.7, Carbs: 43.3, Fat: 3.4},
		{Name: "全麦贝果", Category: "主食", Calories: 255, Protein: 10.2, Carbs: 49.5, Fat: 1.8},
		{Name: "白吐司面包", Category: "主食", Calories: 266, Protein: 8.3, Carbs: 49.4, Fat: 3.8},
		{Name: "法棍面包", Category: "主食", Calories: 274, Protein: 9.0, Carbs: 55.8, Fat: 1.6},
		{Name: "红薯", Category: "主食", Calories: 86, Protein: 1.6, Carbs: 20.1, Fat: 0.1},
		{Name: "紫薯", Category: "主食", Calories: 82, Protein: 1.5, Carbs: 19.0, Fat: 0.2},
		{Name: "甜玉米", Category: "主食", Calories: 106, Protein: 4.0, Carbs: 22.8, Fat: 1.2},
		{Name: "土豆", Category: "主食", Calories: 77, Protein: 2.0, Carbs: 17.5, Fat: 0.1},
		{Name: "贝贝南瓜", Category: "主食", Calories: 93, Protein: 2.1, Carbs: 21.5, Fat: 0.3},
		{Name: "铁棍山药", Category: "主食", Calories: 108, Protein: 2.2, Carbs: 24.5, Fat: 0.2},
		{Name: "蒸芋头", Category: "主食", Calories: 81, Protein: 1.8, Carbs: 18.1, Fat: 0.2},
		{Name: "莲藕", Category: "主食", Calories: 74, Protein: 2.6, Carbs: 17.2, Fat: 0.1},
		{Name: "煮面条", Category: "主食", Calories: 110, Protein: 3.5, Carbs: 22.5, Fat: 0.5},
		{Name: "荞麦面(熟)", Category: "主食", Calories: 99, Protein: 5.1, Carbs: 21.4, Fat: 0.1},
		{Name: "意大利面(熟)", Category: "主食", Calories: 131, Protein: 5.0, Carbs: 25.1, Fat: 1.1},
		{Name: "米粉/米线(熟)", Category: "主食", Calories: 109, Protein: 1.8, Carbs: 24.9, Fat: 0.2},
		{Name: "馒头", Category: "主食", Calories: 223, Protein: 7.0, Carbs: 47.0, Fat: 1.1},
		{Name: "全麦馒头", Category: "主食", Calories: 210, Protein: 8.2, Carbs: 42.5, Fat: 1.3},
		{Name: "白米粥", Category: "主食", Calories: 46, Protein: 1.1, Carbs: 9.9, Fat: 0.3},
		{Name: "小米粥", Category: "主食", Calories: 46, Protein: 1.4, Carbs: 8.4, Fat: 0.7},
		{Name: "肉包子", Category: "主食", Calories: 227, Protein: 7.4, Carbs: 31.8, Fat: 7.8},
		{Name: "素菜包子", Category: "主食", Calories: 185, Protein: 5.2, Carbs: 33.4, Fat: 3.2},
		{Name: "猪肉水饺", Category: "主食", Calories: 218, Protein: 8.6, Carbs: 28.5, Fat: 7.6},
		{Name: "藜麦(熟)", Category: "主食", Calories: 120, Protein: 4.4, Carbs: 21.3, Fat: 1.9},

		// ==================== 肉类/蛋豆海鲜 (30) ====================
		{Name: "鸡胸肉", Category: "肉类", Calories: 133, Protein: 24.6, Carbs: 0.5, Fat: 3.2},
		{Name: "去皮鸡腿肉", Category: "肉类", Calories: 146, Protein: 20.2, Carbs: 0, Fat: 6.8},
		{Name: "鸭胸肉(去皮)", Category: "肉类", Calories: 128, Protein: 20.5, Carbs: 0.2, Fat: 4.8},
		{Name: "牛里脊", Category: "肉类", Calories: 125, Protein: 22.2, Carbs: 0, Fat: 3.5},
		{Name: "牛腱子", Category: "肉类", Calories: 135, Protein: 21.8, Carbs: 0.2, Fat: 4.9},
		{Name: "卤牛肉(酱牛肉)", Category: "肉类", Calories: 162, Protein: 27.6, Carbs: 1.8, Fat: 4.6},
		{Name: "西冷牛排", Category: "肉类", Calories: 185, Protein: 21.5, Carbs: 0, Fat: 10.6},
		{Name: "牛腩", Category: "肉类", Calories: 230, Protein: 18.5, Carbs: 0, Fat: 17.2},
		{Name: "肥牛卷", Category: "肉类", Calories: 280, Protein: 16.5, Carbs: 0.5, Fat: 23.5},
		{Name: "猪里脊", Category: "肉类", Calories: 143, Protein: 20.5, Carbs: 0, Fat: 6.2},
		{Name: "猪瘦肉", Category: "肉类", Calories: 143, Protein: 20.3, Carbs: 1.5, Fat: 6.2},
		{Name: "五花肉", Category: "肉类", Calories: 395, Protein: 13.2, Carbs: 0, Fat: 37.0},
		{Name: "羊肉卷(瘦)", Category: "肉类", Calories: 175, Protein: 20.0, Carbs: 0, Fat: 10.2},
		{Name: "三文鱼", Category: "肉类", Calories: 182, Protein: 20.4, Carbs: 0, Fat: 10.8},
		{Name: "鳕鱼", Category: "肉类", Calories: 82, Protein: 17.8, Carbs: 0, Fat: 0.7},
		{Name: "巴沙鱼/龙利鱼", Category: "肉类", Calories: 90, Protein: 16.5, Carbs: 0, Fat: 2.4},
		{Name: "鲈鱼", Category: "肉类", Calories: 105, Protein: 18.6, Carbs: 0, Fat: 3.4},
		{Name: "水浸金枪鱼罐头", Category: "肉类", Calories: 108, Protein: 23.6, Carbs: 0.1, Fat: 1.0},
		{Name: "虾仁", Category: "肉类", Calories: 85, Protein: 18.6, Carbs: 0.2, Fat: 0.8},
		{Name: "蛤蜊/花甲肉", Category: "肉类", Calories: 74, Protein: 12.8, Carbs: 2.6, Fat: 1.0},
		{Name: "鱿鱼/墨鱼", Category: "肉类", Calories: 92, Protein: 15.6, Carbs: 3.1, Fat: 1.4},
		{Name: "蟹柳/模拟蟹肉", Category: "肉类", Calories: 95, Protein: 9.2, Carbs: 13.5, Fat: 0.5},
		{Name: "全鸡蛋", Category: "肉类", Calories: 144, Protein: 13.3, Carbs: 1.1, Fat: 8.8},
		{Name: "鸡蛋白", Category: "肉类", Calories: 52, Protein: 11.0, Carbs: 0.7, Fat: 0.2},
		{Name: "卤鸡蛋/茶叶蛋", Category: "肉类", Calories: 155, Protein: 13.0, Carbs: 2.2, Fat: 9.8},
		{Name: "北豆腐", Category: "肉类", Calories: 98, Protein: 12.2, Carbs: 1.5, Fat: 4.8},
		{Name: "嫩豆腐/内酯豆腐", Category: "肉类", Calories: 50, Protein: 5.0, Carbs: 1.9, Fat: 2.0},
		{Name: "豆腐干/豆干", Category: "肉类", Calories: 140, Protein: 16.2, Carbs: 4.9, Fat: 5.8},
		{Name: "千张/豆腐皮", Category: "肉类", Calories: 216, Protein: 24.5, Carbs: 6.5, Fat: 10.5},
		{Name: "毛豆仁(煮)", Category: "肉类", Calories: 122, Protein: 11.9, Carbs: 8.9, Fat: 5.2},

		// ==================== 蔬菜 (22) ====================
		{Name: "西兰花", Category: "蔬菜", Calories: 34, Protein: 2.8, Carbs: 6.6, Fat: 0.4},
		{Name: "菜花/花椰菜", Category: "蔬菜", Calories: 25, Protein: 1.9, Carbs: 5.0, Fat: 0.3},
		{Name: "菠菜", Category: "蔬菜", Calories: 23, Protein: 2.9, Carbs: 3.6, Fat: 0.4},
		{Name: "生菜", Category: "蔬菜", Calories: 15, Protein: 1.4, Carbs: 2.9, Fat: 0.2},
		{Name: "油菜/小青菜", Category: "蔬菜", Calories: 15, Protein: 1.8, Carbs: 2.7, Fat: 0.2},
		{Name: "大白菜", Category: "蔬菜", Calories: 17, Protein: 1.5, Carbs: 3.2, Fat: 0.2},
		{Name: "娃娃菜", Category: "蔬菜", Calories: 13, Protein: 1.2, Carbs: 2.2, Fat: 0.2},
		{Name: "空心菜", Category: "蔬菜", Calories: 20, Protein: 2.2, Carbs: 3.6, Fat: 0.3},
		{Name: "油麦菜", Category: "蔬菜", Calories: 15, Protein: 1.4, Carbs: 2.1, Fat: 0.2},
		{Name: "黄瓜", Category: "蔬菜", Calories: 15, Protein: 0.7, Carbs: 3.6, Fat: 0.1},
		{Name: "西红柿", Category: "蔬菜", Calories: 18, Protein: 0.9, Carbs: 3.9, Fat: 0.2},
		{Name: "芦笋", Category: "蔬菜", Calories: 20, Protein: 2.2, Carbs: 3.9, Fat: 0.1},
		{Name: "秋葵", Category: "蔬菜", Calories: 33, Protein: 1.9, Carbs: 7.5, Fat: 0.2},
		{Name: "香菇", Category: "蔬菜", Calories: 34, Protein: 2.2, Carbs: 6.8, Fat: 0.5},
		{Name: "金针菇", Category: "蔬菜", Calories: 32, Protein: 2.4, Carbs: 6.0, Fat: 0.4},
		{Name: "杏鲍菇", Category: "蔬菜", Calories: 35, Protein: 1.8, Carbs: 7.3, Fat: 0.3},
		{Name: "黑木耳(水发)", Category: "蔬菜", Calories: 27, Protein: 1.5, Carbs: 6.0, Fat: 0.2},
		{Name: "胡萝卜", Category: "蔬菜", Calories: 41, Protein: 0.9, Carbs: 9.6, Fat: 0.2},
		{Name: "冬瓜", Category: "蔬菜", Calories: 12, Protein: 0.4, Carbs: 2.6, Fat: 0.2},
		{Name: "芹菜", Category: "蔬菜", Calories: 16, Protein: 0.8, Carbs: 3.5, Fat: 0.1},
		{Name: "彩椒/甜椒", Category: "蔬菜", Calories: 26, Protein: 1.0, Carbs: 6.0, Fat: 0.2},
		{Name: "紫甘蓝", Category: "蔬菜", Calories: 31, Protein: 1.4, Carbs: 7.4, Fat: 0.2},

		// ==================== 水果 (16) ====================
		{Name: "香蕉", Category: "水果", Calories: 89, Protein: 1.1, Carbs: 22.8, Fat: 0.3},
		{Name: "苹果", Category: "水果", Calories: 52, Protein: 0.3, Carbs: 13.8, Fat: 0.2},
		{Name: "蓝莓", Category: "水果", Calories: 57, Protein: 0.7, Carbs: 14.5, Fat: 0.3},
		{Name: "草莓", Category: "水果", Calories: 32, Protein: 0.7, Carbs: 7.7, Fat: 0.3},
		{Name: "圣女果/小番茄", Category: "水果", Calories: 25, Protein: 0.9, Carbs: 5.8, Fat: 0.2},
		{Name: "牛油果", Category: "水果", Calories: 160, Protein: 2.0, Carbs: 8.5, Fat: 14.7},
		{Name: "橙子", Category: "水果", Calories: 47, Protein: 0.9, Carbs: 11.8, Fat: 0.1},
		{Name: "猕猴桃", Category: "水果", Calories: 61, Protein: 1.1, Carbs: 14.7, Fat: 0.5},
		{Name: "西瓜", Category: "水果", Calories: 30, Protein: 0.6, Carbs: 7.6, Fat: 0.2},
		{Name: "葡萄/提子", Category: "水果", Calories: 67, Protein: 0.6, Carbs: 17.2, Fat: 0.4},
		{Name: "火龙果", Category: "水果", Calories: 51, Protein: 1.1, Carbs: 13.3, Fat: 0.2},
		{Name: "芒果", Category: "水果", Calories: 60, Protein: 0.8, Carbs: 15.0, Fat: 0.4},
		{Name: "梨", Category: "水果", Calories: 57, Protein: 0.4, Carbs: 15.2, Fat: 0.1},
		{Name: "桃子", Category: "水果", Calories: 42, Protein: 0.9, Carbs: 10.1, Fat: 0.1},
		{Name: "柚子", Category: "水果", Calories: 41, Protein: 0.8, Carbs: 9.5, Fat: 0.2},
		{Name: "车厘子/樱桃", Category: "水果", Calories: 63, Protein: 1.1, Carbs: 16.0, Fat: 0.2},

		// ==================== 奶制品与补剂 (9) ====================
		{Name: "纯牛奶", Category: "奶制品", Calories: 64, Protein: 3.2, Carbs: 4.8, Fat: 3.6},
		{Name: "低脂牛奶", Category: "奶制品", Calories: 46, Protein: 3.3, Carbs: 4.9, Fat: 1.5},
		{Name: "脱脂牛奶", Category: "奶制品", Calories: 35, Protein: 3.4, Carbs: 5.0, Fat: 0.2},
		{Name: "无糖酸奶", Category: "奶制品", Calories: 62, Protein: 3.5, Carbs: 4.7, Fat: 3.2},
		{Name: "希腊酸奶", Category: "奶制品", Calories: 97, Protein: 9.0, Carbs: 3.9, Fat: 5.0},
		{Name: "低脂芝士片", Category: "奶制品", Calories: 230, Protein: 22.0, Carbs: 5.5, Fat: 13.0},
		{Name: "乳清蛋白粉", Category: "奶制品", Calories: 380, Protein: 78.0, Carbs: 8.0, Fat: 4.5},
		{Name: "分离乳清蛋白粉", Category: "奶制品", Calories: 368, Protein: 86.0, Carbs: 2.5, Fat: 1.2},
		{Name: "酪蛋白粉", Category: "奶制品", Calories: 360, Protein: 76.0, Carbs: 7.5, Fat: 2.0},

		// ==================== 饮品 (8) ====================
		{Name: "无糖豆浆", Category: "饮品", Calories: 31, Protein: 3.0, Carbs: 1.2, Fat: 1.6},
		{Name: "燕麦奶(原味)", Category: "饮品", Calories: 45, Protein: 1.0, Carbs: 6.7, Fat: 1.5},
		{Name: "冰美式咖啡(无糖)", Category: "饮品", Calories: 2, Protein: 0.1, Carbs: 0.3, Fat: 0},
		{Name: "拿铁咖啡(无糖全脂)", Category: "饮品", Calories: 52, Protein: 2.6, Carbs: 4.0, Fat: 2.9},
		{Name: "无糖乌龙茶/绿茶", Category: "饮品", Calories: 0, Protein: 0, Carbs: 0, Fat: 0},
		{Name: "零度无糖可乐", Category: "饮品", Calories: 0, Protein: 0, Carbs: 0, Fat: 0},
		{Name: "纯椰子水(无添加)", Category: "饮品", Calories: 19, Protein: 0.7, Carbs: 3.7, Fat: 0.2},
		{Name: "电解质运动饮料", Category: "饮品", Calories: 25, Protein: 0, Carbs: 6.2, Fat: 0},

		// ==================== 零食与健康脂肪 (11) ====================
		{Name: "巴旦木(杏仁)", Category: "零食", Calories: 579, Protein: 21.2, Carbs: 21.6, Fat: 49.9},
		{Name: "核桃", Category: "零食", Calories: 654, Protein: 15.2, Carbs: 13.7, Fat: 65.2},
		{Name: "腰果", Category: "零食", Calories: 553, Protein: 18.2, Carbs: 30.2, Fat: 43.8},
		{Name: "开心果", Category: "零食", Calories: 562, Protein: 20.2, Carbs: 27.2, Fat: 45.3},
		{Name: "无糖花生酱", Category: "零食", Calories: 588, Protein: 25.1, Carbs: 20.0, Fat: 50.4},
		{Name: "奇亚籽", Category: "零食", Calories: 486, Protein: 16.5, Carbs: 42.1, Fat: 30.7},
		{Name: "黑巧克力(85%)", Category: "零食", Calories: 598, Protein: 7.8, Carbs: 19.0, Fat: 46.0},
		{Name: "蛋白棒", Category: "零食", Calories: 360, Protein: 33.0, Carbs: 36.0, Fat: 10.0},
		{Name: "即食鸡胸肉丸", Category: "零食", Calories: 118, Protein: 19.5, Carbs: 5.2, Fat: 2.1},
		{Name: "魔芋爽(素毛肚)", Category: "零食", Calories: 120, Protein: 1.5, Carbs: 12.0, Fat: 7.5},
		{Name: "特级初榨橄榄油", Category: "零食", Calories: 884, Protein: 0, Carbs: 0, Fat: 100.0},

		// ==================== 轻食外卖与便利店 (10) ====================
		{Name: "鸡胸肉轻食沙拉(油醋汁)", Category: "轻食外卖", Calories: 98, Protein: 10.5, Carbs: 6.2, Fat: 3.4},
		{Name: "牛肉荞麦面轻食碗", Category: "轻食外卖", Calories: 128, Protein: 11.2, Carbs: 15.6, Fat: 2.6},
		{Name: "鸡胸肉全麦三明治", Category: "轻食外卖", Calories: 185, Protein: 13.8, Carbs: 22.0, Fat: 4.5},
		{Name: "金枪鱼三角饭团", Category: "轻食外卖", Calories: 178, Protein: 5.6, Carbs: 31.2, Fat: 3.2},
		{Name: "清汤麻辣烫(均衡素荤)", Category: "轻食外卖", Calories: 105, Protein: 7.8, Carbs: 8.5, Fat: 4.4},
		{Name: "沙县去皮鸡腿饭", Category: "轻食外卖", Calories: 158, Protein: 10.2, Carbs: 20.4, Fat: 3.8},
		{Name: "兰州牛肉拉面(少油)", Category: "轻食外卖", Calories: 118, Protein: 5.6, Carbs: 18.8, Fat: 2.2},
		{Name: "黄焖鸡米饭(去皮)", Category: "轻食外卖", Calories: 162, Protein: 11.4, Carbs: 17.6, Fat: 5.2},
		{Name: "便利店关东煮(白萝卜魔芋蛋)", Category: "轻食外卖", Calories: 56, Protein: 4.5, Carbs: 5.8, Fat: 1.6},
		{Name: "日式茶碗蒸", Category: "轻食外卖", Calories: 65, Protein: 6.2, Carbs: 3.4, Fat: 2.8},
	}

	for i := range foods {
		foods[i].Unit = "100g"
		foods[i].IsCustom = false
		foods[i].UserID = 0
	}
	return foods
}

// SeedDefaultData 幂等地写入系统预置动作和食物，并自动为既有系统动作回填教学步骤与肌群元数据
func SeedDefaultData(db *gorm.DB) error {
	if db == nil {
		return nil
	}

	// 1. 预置动作（新增 + 既有系统动作教学数据回填）
	var existingExercises []model.Exercise
	if err := db.Where("user_id IS NULL OR user_id = 0").Find(&existingExercises).Error; err != nil {
		return err
	}
	exByName := make(map[string]model.Exercise, len(existingExercises))
	for _, ex := range existingExercises {
		exByName[ex.Name] = ex
	}

	var missingExercises []model.Exercise
	for _, seedEx := range DefaultExercises() {
		existing, ok := exByName[seedEx.Name]
		if !ok {
			missingExercises = append(missingExercises, seedEx)
			continue
		}
		// 幂等回填：仅当既有系统动作尚无教学步骤或器械标签时补充
		if strings.TrimSpace(existing.TutorialSteps) == "" || strings.TrimSpace(existing.PrimaryMuscle) == "" {
			updates := map[string]interface{}{
				"equipment":         seedEx.Equipment,
				"primary_muscle":    seedEx.PrimaryMuscle,
				"secondary_muscles": seedEx.SecondaryMuscles,
				"difficulty":        seedEx.Difficulty,
				"tempo":             seedEx.Tempo,
				"breathing_cue":     seedEx.BreathingCue,
				"tutorial_steps":    seedEx.TutorialSteps,
				"common_mistakes":   seedEx.CommonMistakes,
				"user_id":           0,
			}
			if strings.TrimSpace(existing.Description) == "" {
				updates["description"] = seedEx.Description
			}
			_ = db.Model(&model.Exercise{}).Where("id = ?", existing.ID).Updates(updates).Error
		}
	}
	if len(missingExercises) > 0 {
		if err := db.Create(&missingExercises).Error; err != nil {
			return err
		}
		if logger != nil {
			logger.Info("seeded default exercises", zap.Int("count", len(missingExercises)))
		}
	}

	// 2. 预置食物
	var existingFoods []string
	if err := db.Model(&model.Food{}).Where("user_id IS NULL OR user_id = 0").Pluck("name", &existingFoods).Error; err != nil {
		return err
	}
	foodSet := make(map[string]bool, len(existingFoods))
	for _, name := range existingFoods {
		foodSet[name] = true
	}

	var missingFoods []model.Food
	for _, f := range DefaultFoods() {
		if !foodSet[f.Name] {
			missingFoods = append(missingFoods, f)
		}
	}
	if len(missingFoods) > 0 {
		if err := db.Create(&missingFoods).Error; err != nil {
			return err
		}
		if logger != nil {
			logger.Info("seeded default foods", zap.Int("count", len(missingFoods)))
		}
	}

	return nil
}
