package utils

import (
	"vital-fitness/backend/internal/model"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// DefaultExercises 返回系统预置动作列表（涵盖杠铃/哑铃/龙门架/固定器械/自重/有氧）
func DefaultExercises() []model.Exercise {
	return []model.Exercise{
		// 胸部 (10)
		{Name: "杠铃卧推", Category: "胸部", Description: "杠铃 · 经典的胸部复合训练动作，主要锻炼胸大肌"},
		{Name: "上斜杠铃卧推", Category: "胸部", Description: "杠铃 · 重点强化锁骨部上胸肌群"},
		{Name: "哑铃平板卧推", Category: "胸部", Description: "哑铃 · 更自由的活动幅度与胸肌拉伸感"},
		{Name: "上斜哑铃卧推", Category: "胸部", Description: "哑铃 · 重点刺激上胸肌群"},
		{Name: "史密斯上斜卧推", Category: "胸部", Description: "史密斯 · 轨迹稳定，适合上胸大重量孤立刺激"},
		{Name: "哑铃飞鸟", Category: "胸部", Description: "哑铃 · 孤立训练胸部的动作，增加胸部宽度"},
		{Name: "龙门架夹胸", Category: "胸部", Description: "龙门架 · 持续张力雕刻胸肌中缝与下沿"},
		{Name: "蝴蝶机夹胸", Category: "胸部", Description: "固定器械 · 安全孤立夹胸收尾动作"},
		{Name: "双杠臂屈伸", Category: "胸部", Description: "自重/负重 · 重点强化下胸与肱三头肌"},
		{Name: "俯卧撑", Category: "胸部", Description: "自重 · 经典随时可练的胸推基础动作"},
		// 背部 (10)
		{Name: "引体向上", Category: "背部", Description: "自重/负重 · 经典的背部拉类王牌动作，锻炼背阔肌"},
		{Name: "高位下拉", Category: "背部", Description: "龙门架 · 器械背部下拉训练，友好进阶引体向上"},
		{Name: "对握高位下拉", Category: "背部", Description: "龙门架 · 强化下背阔肌厚度与伸展"},
		{Name: "杠铃划船", Category: "背部", Description: "杠铃 · 复合型背部训练动作，增加背部厚度"},
		{Name: "哑铃划船", Category: "背部", Description: "哑铃 · 单侧背部划船，纠正左右发力不平衡"},
		{Name: "坐姿绳索划船", Category: "背部", Description: "龙门架 · 稳定刺激中背菱形肌与背阔肌"},
		{Name: "T杆划船", Category: "背部", Description: "杠铃/器械 · 增加中上背厚度的黄金划船动作"},
		{Name: "直臂下压", Category: "背部", Description: "龙门架 · 孤立寻找背阔肌发力感"},
		{Name: "传统硬拉", Category: "背部", Description: "杠铃 · 全身力量与后链复合王牌动作"},
		{Name: "山羊挺身", Category: "背部", Description: "自重/负重 · 强化竖脊肌与下背稳定"},
		// 腿部 (10)
		{Name: "杠铃深蹲", Category: "腿部", Description: "杠铃 · 最全面的下肢综合力量动作"},
		{Name: "哈克深蹲", Category: "腿部", Description: "固定器械 · 解放下背，深度刺激股四头肌"},
		{Name: "罗马尼亚硬拉", Category: "腿部", Description: "杠铃 · 主要刺激腘绳肌与臀大肌"},
		{Name: "腿举", Category: "腿部", Description: "固定器械 · 大重量安全强化下肢推力"},
		{Name: "坐姿腿屈伸", Category: "腿部", Description: "固定器械 · 孤立雕刻股四头肌线条"},
		{Name: "腿弯举", Category: "腿部", Description: "固定器械 · 专门训练腘绳肌后侧链"},
		{Name: "箭步蹲", Category: "腿部", Description: "哑铃/杠铃 · 单腿下肢力量与稳定性训练"},
		{Name: "保加利亚分腿蹲", Category: "腿部", Description: "哑铃 · 单腿臀腿深度撕裂王牌动作"},
		{Name: "杠铃臀推", Category: "腿部", Description: "杠铃 · 臀大肌峰值收缩首选动作"},
		{Name: "站姿提踵", Category: "腿部", Description: "器械/自重 · 强化小腿腓肠肌"},
		// 肩部 (7)
		{Name: "杠铃推举", Category: "肩部", Description: "杠铃 · 经典的肩部过顶复合推举"},
		{Name: "坐姿哑铃推举", Category: "肩部", Description: "哑铃 · 安全高效地打造饱满三角肌前中束"},
		{Name: "哑铃侧平举", Category: "肩部", Description: "哑铃 · 孤立训练三角肌中束增加肩宽"},
		{Name: "绳索单臂侧平举", Category: "肩部", Description: "龙门架 · 全程恒定张力刺激三角肌中束"},
		{Name: "绳索面拉", Category: "肩部", Description: "龙门架 · 强化三角肌后束与肩袖健康"},
		{Name: "反向蝴蝶机飞鸟", Category: "肩部", Description: "固定器械 · 孤立刺激三角肌后束"},
		{Name: "哑铃前平举", Category: "肩部", Description: "哑铃 · 强化三角肌前束"},
		// 手臂 (8)
		{Name: "哑铃弯举", Category: "手臂", Description: "哑铃 · 经典的肱二头肌训练动作"},
		{Name: "杠铃弯举", Category: "手臂", Description: "杠铃/曲杆 · 大重量肱二头肌围度训练"},
		{Name: "锤式弯举", Category: "手臂", Description: "哑铃 · 重点刺激肱肌与前臂肱桡肌"},
		{Name: "牧师凳弯举", Category: "手臂", Description: "器械/曲杆 · 锁死大臂防止借力孤立二头"},
		{Name: "绳索下压", Category: "手臂", Description: "龙门架 · 孤立训练肱三头肌外侧头"},
		{Name: "绳索过头臂屈伸", Category: "手臂", Description: "龙门架 · 充分拉伸刺激肱三头肌长头"},
		{Name: "仰卧杠铃臂屈伸", Category: "手臂", Description: "曲杆 · 经典碎颅者三头围度动作"},
		{Name: "窄距杠铃卧推", Category: "手臂", Description: "杠铃 · 大重量复合强化肱三头肌"},
		// 核心 (5)
		{Name: "平板支撑", Category: "核心", Description: "自重计时 · 静态核心稳定性训练"},
		{Name: "卷腹", Category: "核心", Description: "自重 · 经典腹直肌训练"},
		{Name: "悬垂举腿", Category: "核心", Description: "自重 · 高效刺激下腹与核心控制"},
		{Name: "绳索跪姿卷腹", Category: "核心", Description: "龙门架 · 可渐进负重的腹直肌厚度动作"},
		{Name: "俄罗斯转体", Category: "核心", Description: "自重/药球 · 强化腹内外斜肌旋转力量"},
		// 有氧 (6)
		{Name: "跑步机慢跑", Category: "有氧", Description: "有氧计时 · 稳态心肺燃脂训练"},
		{Name: "爬坡快走", Category: "有氧", Description: "有氧计时 · 低冲击高效减脂有氧"},
		{Name: "动感单车", Category: "有氧", Description: "有氧计时 · 下肢耐力与心肺间歇训练"},
		{Name: "划船机", Category: "有氧", Description: "有氧计时 · 全身协调高效燃脂"},
		{Name: "椭圆机", Category: "有氧", Description: "有氧计时 · 护膝全身有氧耐力"},
		{Name: "跳绳", Category: "有氧", Description: "有氧计时 · 高强度心肺燃脂训练"},
	}
}

// DefaultFoods 返回系统预置常见健身食物列表（营养数据按每100g计）
func DefaultFoods() []model.Food {
	foods := []model.Food{
		// 主食
		{Name: "白米饭", Category: "主食", Calories: 116, Protein: 2.6, Carbs: 25.9, Fat: 0.3},
		{Name: "糙米饭", Category: "主食", Calories: 111, Protein: 2.6, Carbs: 23.0, Fat: 0.9},
		{Name: "燕麦片", Category: "主食", Calories: 377, Protein: 13.5, Carbs: 66.3, Fat: 6.7},
		{Name: "全麦面包", Category: "主食", Calories: 247, Protein: 10.7, Carbs: 43.3, Fat: 3.4},
		{Name: "红薯", Category: "主食", Calories: 86, Protein: 1.6, Carbs: 20.1, Fat: 0.1},
		{Name: "紫薯", Category: "主食", Calories: 82, Protein: 1.5, Carbs: 19.0, Fat: 0.2},
		{Name: "甜玉米", Category: "主食", Calories: 106, Protein: 4.0, Carbs: 22.8, Fat: 1.2},
		{Name: "土豆", Category: "主食", Calories: 77, Protein: 2.0, Carbs: 17.5, Fat: 0.1},
		{Name: "煮面条", Category: "主食", Calories: 110, Protein: 3.5, Carbs: 22.5, Fat: 0.5},
		{Name: "馒头", Category: "主食", Calories: 223, Protein: 7.0, Carbs: 47.0, Fat: 1.1},
		{Name: "藜麦(熟)", Category: "主食", Calories: 120, Protein: 4.4, Carbs: 21.3, Fat: 1.9},

		// 肉类（含蛋豆蛋白来源）
		{Name: "鸡胸肉", Category: "肉类", Calories: 133, Protein: 24.6, Carbs: 0.5, Fat: 3.2},
		{Name: "去皮鸡腿肉", Category: "肉类", Calories: 146, Protein: 20.2, Carbs: 0, Fat: 6.8},
		{Name: "牛里脊", Category: "肉类", Calories: 125, Protein: 22.2, Carbs: 0, Fat: 3.5},
		{Name: "牛腱子", Category: "肉类", Calories: 135, Protein: 21.8, Carbs: 0.2, Fat: 4.9},
		{Name: "猪里脊", Category: "肉类", Calories: 143, Protein: 20.5, Carbs: 0, Fat: 6.2},
		{Name: "三文鱼", Category: "肉类", Calories: 182, Protein: 20.4, Carbs: 0, Fat: 10.8},
		{Name: "鳕鱼", Category: "肉类", Calories: 82, Protein: 17.8, Carbs: 0, Fat: 0.7},
		{Name: "虾仁", Category: "肉类", Calories: 85, Protein: 18.6, Carbs: 0.2, Fat: 0.8},
		{Name: "全鸡蛋", Category: "肉类", Calories: 144, Protein: 13.3, Carbs: 1.1, Fat: 8.8},
		{Name: "鸡蛋白", Category: "肉类", Calories: 52, Protein: 11.0, Carbs: 0.7, Fat: 0.2},
		{Name: "北豆腐", Category: "肉类", Calories: 98, Protein: 12.2, Carbs: 1.5, Fat: 4.8},

		// 蔬菜
		{Name: "西兰花", Category: "蔬菜", Calories: 34, Protein: 2.8, Carbs: 6.6, Fat: 0.4},
		{Name: "菠菜", Category: "蔬菜", Calories: 23, Protein: 2.9, Carbs: 3.6, Fat: 0.4},
		{Name: "生菜", Category: "蔬菜", Calories: 15, Protein: 1.4, Carbs: 2.9, Fat: 0.2},
		{Name: "黄瓜", Category: "蔬菜", Calories: 15, Protein: 0.7, Carbs: 3.6, Fat: 0.1},
		{Name: "西红柿", Category: "蔬菜", Calories: 18, Protein: 0.9, Carbs: 3.9, Fat: 0.2},
		{Name: "芦笋", Category: "蔬菜", Calories: 20, Protein: 2.2, Carbs: 3.9, Fat: 0.1},
		{Name: "香菇", Category: "蔬菜", Calories: 34, Protein: 2.2, Carbs: 6.8, Fat: 0.5},
		{Name: "胡萝卜", Category: "蔬菜", Calories: 41, Protein: 0.9, Carbs: 9.6, Fat: 0.2},
		{Name: "油麦菜", Category: "蔬菜", Calories: 15, Protein: 1.4, Carbs: 2.1, Fat: 0.2},

		// 水果
		{Name: "香蕉", Category: "水果", Calories: 89, Protein: 1.1, Carbs: 22.8, Fat: 0.3},
		{Name: "苹果", Category: "水果", Calories: 52, Protein: 0.3, Carbs: 13.8, Fat: 0.2},
		{Name: "蓝莓", Category: "水果", Calories: 57, Protein: 0.7, Carbs: 14.5, Fat: 0.3},
		{Name: "草莓", Category: "水果", Calories: 32, Protein: 0.7, Carbs: 7.7, Fat: 0.3},
		{Name: "牛油果", Category: "水果", Calories: 160, Protein: 2.0, Carbs: 8.5, Fat: 14.7},
		{Name: "橙子", Category: "水果", Calories: 47, Protein: 0.9, Carbs: 11.8, Fat: 0.1},
		{Name: "猕猴桃", Category: "水果", Calories: 61, Protein: 1.1, Carbs: 14.7, Fat: 0.5},

		// 奶制品
		{Name: "纯牛奶", Category: "奶制品", Calories: 64, Protein: 3.2, Carbs: 4.8, Fat: 3.6},
		{Name: "脱脂牛奶", Category: "奶制品", Calories: 35, Protein: 3.4, Carbs: 5.0, Fat: 0.2},
		{Name: "无糖酸奶", Category: "奶制品", Calories: 62, Protein: 3.5, Carbs: 4.7, Fat: 3.2},
		{Name: "希腊酸奶", Category: "奶制品", Calories: 97, Protein: 9.0, Carbs: 3.9, Fat: 5.0},
		{Name: "乳清蛋白粉", Category: "奶制品", Calories: 380, Protein: 78.0, Carbs: 8.0, Fat: 4.5},

		// 零食
		{Name: "巴旦木(杏仁)", Category: "零食", Calories: 579, Protein: 21.2, Carbs: 21.6, Fat: 49.9},
		{Name: "核桃", Category: "零食", Calories: 654, Protein: 15.2, Carbs: 13.7, Fat: 65.2},
		{Name: "无糖花生酱", Category: "零食", Calories: 588, Protein: 25.1, Carbs: 20.0, Fat: 50.4},
		{Name: "黑巧克力(85%)", Category: "零食", Calories: 598, Protein: 7.8, Carbs: 19.0, Fat: 46.0},
		{Name: "蛋白棒", Category: "零食", Calories: 360, Protein: 33.0, Carbs: 36.0, Fat: 10.0},
	}

	for i := range foods {
		foods[i].Unit = "100g"
		foods[i].IsCustom = false
		foods[i].UserID = 0
	}
	return foods
}

// SeedDefaultData 幂等地写入系统预置动作和食物（按名称去重，可重复安全执行）
func SeedDefaultData(db *gorm.DB) error {
	if db == nil {
		return nil
	}

	// 1. 预置动作
	var existingExercises []string
	if err := db.Model(&model.Exercise{}).Pluck("name", &existingExercises).Error; err != nil {
		return err
	}
	exSet := make(map[string]bool, len(existingExercises))
	for _, name := range existingExercises {
		exSet[name] = true
	}

	var missingExercises []model.Exercise
	for _, ex := range DefaultExercises() {
		if !exSet[ex.Name] {
			missingExercises = append(missingExercises, ex)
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
	if err := db.Model(&model.Food{}).Where("user_id = 0").Pluck("name", &existingFoods).Error; err != nil {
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
