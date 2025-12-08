-- ----------------------------
-- Table structure for bargain
-- ----------------------------
DROP TABLE IF EXISTS `bargain`;
CREATE TABLE `bargain` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '砍价活动ID',
  `promotion_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '促销活动ID',
  `product_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '商品ID',
  `sku_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT 'SKU ID',
  `original_price` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '原价',
  `current_price` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '当前价格',
  `bottom_price` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '底价',
  `bargain_count` int NOT NULL DEFAULT '0' COMMENT '砍价次数',
  `max_bargain_count` int NOT NULL DEFAULT '0' COMMENT '最大砍价次数',
  `user_limit` int NOT NULL DEFAULT '0' COMMENT '用户限制',
  `start_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '开始时间',
  `end_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '结束时间',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态:10=草稿,20=进行中,30=已结束',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  KEY `idx_promotion_id` (`promotion_id`),
  KEY `idx_product_id` (`product_id`),
  KEY `idx_sku_id` (`sku_id`),
  KEY `idx_status` (`status`),
  KEY `idx_deleted_at` (`deleted_at`),
  KEY `idx_status_deleted_created` (`status`,`deleted_at`,`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='砍价活动表';

-- ----------------------------
-- Records of bargain
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for bargain_record
-- ----------------------------
DROP TABLE IF EXISTS `bargain_record`;
CREATE TABLE `bargain_record` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '砍价记录ID',
  `bargain_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '砍价活动ID',
  `user_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '用户ID',
  `original_price` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '原价',
  `bargain_price` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '砍价后价格',
  `bargain_amount` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '砍价金额',
  `ip_address` varchar(45) NOT NULL DEFAULT '' COMMENT 'IP地址',
  `user_agent` text NOT NULL COMMENT '用户代理',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  KEY `idx_bargain_id` (`bargain_id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='砍价记录表';

-- ----------------------------
-- Records of bargain_record
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for cart
-- ----------------------------
DROP TABLE IF EXISTS `cart`;
CREATE TABLE `cart` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '购物车ID',
  `user_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '用户ID',
  `session_id` varchar(128) NOT NULL DEFAULT '' COMMENT '游客会话ID',
  `total_amount` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '购物车总金额',
  `total_quantity` int NOT NULL DEFAULT '0' COMMENT '购物车商品总数',
  `currency` varchar(16) NOT NULL DEFAULT '' COMMENT '货币单位',
  `expires_at` timestamp NULL DEFAULT NULL COMMENT '过期时间',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_user_id` (`user_id`),
  UNIQUE KEY `uk_session_id` (`session_id`),
  KEY `idx_expires_at` (`expires_at`),
  KEY `idx_user_expires` (`user_id`,`expires_at`),
  KEY `idx_session_expires` (`session_id`,`expires_at`),
  KEY `idx_expires_created` (`expires_at`,`created_at`),
  KEY `idx_deleted_at` (`deleted_at`),
  KEY `idx_user_deleted_created` (`user_id`,`deleted_at`,`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='购物车表';

-- ----------------------------
-- Records of cart
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for cart_item
-- ----------------------------
DROP TABLE IF EXISTS `cart_item`;
CREATE TABLE `cart_item` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '购物车商品ID',
  `cart_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '购物车ID',
  `product_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '产品ID',
  `sku_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT 'SKU ID',
  `quantity` int NOT NULL DEFAULT '0' COMMENT '数量',
  `unit_price` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '单价',
  `total_price` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '小计',
  `spec_selection` json NOT NULL COMMENT '选择的规格(JSON格式)',
  `added_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '添加时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_cart_product_sku` (`cart_id`,`product_id`,`sku_id`),
  KEY `idx_cart_id` (`cart_id`),
  KEY `idx_product_id` (`product_id`),
  KEY `idx_sku_id` (`sku_id`),
  KEY `idx_cart_product` (`cart_id`,`product_id`),
  KEY `idx_cart_created` (`cart_id`,`added_at`),
  KEY `idx_product_created` (`product_id`,`added_at`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='购物车商品表';

-- ----------------------------
-- Records of cart_item
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for casbin
-- ----------------------------
DROP TABLE IF EXISTS `casbin`;
CREATE TABLE `casbin` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '策略ID',
  `ptype` varchar(128) NOT NULL DEFAULT '' COMMENT '策略类型',
  `v0` varchar(128) NOT NULL DEFAULT '' COMMENT '主体',
  `v1` varchar(128) NOT NULL DEFAULT '' COMMENT '对象',
  `v2` varchar(128) NOT NULL DEFAULT '' COMMENT '动作',
  `v3` varchar(128) NOT NULL DEFAULT '' COMMENT '扩展字段3',
  `v4` varchar(128) NOT NULL DEFAULT '' COMMENT '扩展字段4',
  `v5` varchar(128) NOT NULL DEFAULT '' COMMENT '扩展字段5',
  PRIMARY KEY (`id`),
  KEY `idx_ptype` (`ptype`),
  KEY `idx_v0` (`v0`),
  KEY `idx_v1` (`v1`),
  KEY `idx_v2` (`v2`),
  KEY `idx_ptype_v0_v1` (`ptype`,`v0`,`v1`),
  KEY `idx_v0_v1_v2` (`v0`,`v1`,`v2`),
  KEY `idx_ptype_v1_v2` (`ptype`,`v1`,`v2`)
) ENGINE=InnoDB AUTO_INCREMENT=8 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='Casbin策略表';

-- ----------------------------
-- Records of casbin
-- ----------------------------
BEGIN;
INSERT INTO `casbin` (`id`, `ptype`, `v0`, `v1`, `v2`, `v3`, `v4`, `v5`) VALUES (1, 'p', 'super_admin', '/api/casbin/*', '*', '', '', '');
INSERT INTO `casbin` (`id`, `ptype`, `v0`, `v1`, `v2`, `v3`, `v4`, `v5`) VALUES (2, 'p', 'admin', '/api/casbin/user', 'GET', '', '', '');
INSERT INTO `casbin` (`id`, `ptype`, `v0`, `v1`, `v2`, `v3`, `v4`, `v5`) VALUES (3, 'p', 'admin', '/api/casbin/user/list', 'GET', '', '', '');
INSERT INTO `casbin` (`id`, `ptype`, `v0`, `v1`, `v2`, `v3`, `v4`, `v5`) VALUES (4, 'p', 'admin', '/api/casbin/role', 'GET', '', '', '');
INSERT INTO `casbin` (`id`, `ptype`, `v0`, `v1`, `v2`, `v3`, `v4`, `v5`) VALUES (5, 'p', 'admin', '/api/casbin/role/list', 'GET', '', '', '');
INSERT INTO `casbin` (`id`, `ptype`, `v0`, `v1`, `v2`, `v3`, `v4`, `v5`) VALUES (6, 'p', 'user', '/api/casbin/profile', 'GET', '', '', '');
INSERT INTO `casbin` (`id`, `ptype`, `v0`, `v1`, `v2`, `v3`, `v4`, `v5`) VALUES (7, 'g', '1', 'super_admin', '', '', '', '');
COMMIT;

-- ----------------------------
-- Table structure for config
-- ----------------------------
DROP TABLE IF EXISTS `config`;
CREATE TABLE `config` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '配置ID',
  `group` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL DEFAULT '' COMMENT '配置组',
  `key` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL DEFAULT '' COMMENT '配置键',
  `description` varchar(512) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL DEFAULT '' COMMENT '配置描述',
  `value` text CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL COMMENT '配置值',
  `status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '状态:80=启用,99=禁用',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE KEY `uk_config_key` (`key`) USING BTREE,
  KEY `idx_config_group` (`group`) USING BTREE,
  KEY `idx_group_key_status` (`group`,`key`,`status`),
  KEY `idx_status_updated` (`status`,`updated_at`)
) ENGINE=InnoDB AUTO_INCREMENT=34 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='配置表';

-- ----------------------------
-- Records of config
-- ----------------------------
BEGIN;
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (1, 'casbin', 'enableLog', '是否启用Casbin日志', 'true', 80, '2025-11-22 00:20:04', '2025-12-07 23:22:26');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (2, 'casbin', 'modelConfig', 'Casbin模型配置', '[request_definition]\nr = sub, obj, act\n\n[policy_definition]\np = sub, obj, act\n\n[role_definition]\ng = _, _\n\n[policy_effect]\ne = some(where (p.eft == allow))\n\n[matchers]\nm = g(r.sub, p.sub) && r.obj == p.obj && r.act == p.act', 80, '2025-11-22 00:20:04', '2025-12-07 23:22:26');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (3, 'casbin', 'enableEnforce', '是否启用权限强制检查', 'true', 80, '2025-11-22 00:20:04', '2025-12-07 23:22:26');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (4, 'casbin', 'autoLoad', '是否自动加载策略', 'true', 80, '2025-11-22 00:20:04', '2025-12-07 23:22:26');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (5, 'casbin', 'autoLoadInterval', '自动加载策略间隔(秒)', '60', 80, '2025-11-22 00:20:04', '2025-12-07 23:22:26');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (6, 'casbin', 'policyTable', '策略表名', 'casbin', 80, '2025-11-22 00:20:04', '2025-12-07 23:22:26');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (7, 'email', 'needSendEmailCode', '是否需要邮箱验证码', 'false', 80, '2025-11-22 00:20:04', '2025-12-07 23:22:26');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (8, 'email', 'verificationCodeExpiry', '验证码过期时间(分钟)', '5', 80, '2025-11-22 00:20:04', '2025-12-07 23:22:26');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (9, 'email', 'verificationCodeLength', '验证码长度', '6', 80, '2025-11-22 00:20:04', '2025-12-07 23:22:26');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (10, 'email', 'emailFromName', '发件人名称', '系统通知', 80, '2025-11-22 00:20:04', '2025-12-07 23:22:36');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (11, 'sms', 'needSendSmsCode', '是否需要短信验证码', 'false', 80, '2025-11-22 00:20:04', '2025-12-07 23:22:36');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (12, 'sms', 'provider', '短信服务提供商', 'aliyun', 80, '2025-11-22 00:20:04', '2025-12-07 23:22:36');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (13, 'sms', 'smsCodeExpiry', '短信验证码过期时间(分钟)', '5', 80, '2025-11-22 00:20:04', '2025-12-07 23:22:36');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (14, 'sms', 'smsCodeLength', '短信验证码长度', '6', 80, '2025-11-22 00:20:04', '2025-12-07 23:22:36');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (15, 'payment', 'defaultCurrency', '默认货币单位', 'CNY', 80, '2025-11-22 00:20:04', '2025-12-07 23:22:36');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (16, 'payment', 'supportedCurrencies', '支持的货币单位', '[\"CNY\",\"USD\",\"EUR\",\"JPY\",\"GBP\",\"HKD\"]', 80, '2025-11-22 00:20:04', '2025-12-07 23:22:36');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (17, 'payment', 'orderExpireMinutes', '订单过期时间(分钟)', '30', 80, '2025-11-22 00:20:04', '2025-12-07 23:22:36');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (18, 'payment', 'enablePaymentNotification', '是否启用支付通知', 'true', 80, '2025-11-22 00:20:04', '2025-12-07 23:22:36');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (19, 'payment', 'maxRefundDays', '最大退款天数', '30', 80, '2025-11-22 00:20:04', '2025-12-07 23:22:36');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (20, 'shipping', 'defaultShippingFee', '默认运费', '0.00', 80, '2025-11-22 00:20:04', '2025-12-07 23:22:36');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (21, 'shipping', 'freeShippingAmount', '免运费金额', '99.00', 80, '2025-11-22 00:20:04', '2025-12-07 23:22:36');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (22, 'shipping', 'enableShippingTracking', '是否启用物流跟踪', 'true', 80, '2025-11-22 00:20:04', '2025-12-07 23:22:36');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (23, 'wechat', 'wechat.env', '微信支付环境选择器: dev-开发环境, test-测试环境, production-生产环境', 'dev', 80, '2025-12-06 00:21:47', '2025-12-07 23:22:36');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (24, 'wechat', 'dev.wechat.appid', '微信应用ID（开发环境）', 'wx4ebba35004081b0d', 80, '2025-12-06 00:21:47', '2025-12-07 23:21:59');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (25, 'wechat', 'dev.wechat.mch_id', '微信支付商户号（开发环境）', '1652781062', 80, '2025-12-06 00:21:47', '2025-12-07 23:21:59');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (26, 'wechat', 'dev.wechat.notify_url', '微信支付回调URL（开发环境）', 'https://frp.example.com/api/payment/callback/wechat', 80, '2025-12-06 00:21:47', '2025-12-07 23:21:59');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (27, 'wechat', 'dev.wechat.api_v3_key', '微信支付APIv3密钥（开发环境）', '', 80, '2025-12-06 00:21:47', '2025-12-07 23:21:59');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (28, 'wechat', 'dev.wechat.cert_serial_no', '微信支付商户证书序列号（开发环境）', '', 80, '2025-12-06 00:21:47', '2025-12-07 23:21:59');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (29, 'wechat', 'dev.wechat.pub_key_id', '微信支付公钥ID', 'PUB_KEY_ID_0116527810622025110500292307001601', 80, '2025-12-06 00:21:47', '2025-12-07 23:21:59');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (30, 'wechat', 'dev.wechat.apiclient_cert', '微信支付平台证书内容（开发环境）', '-----BEGIN CERTIFICATE-----\n\n-----END CERTIFICATE-----', 80, '2025-12-06 00:21:47', '2025-12-07 23:21:59');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (31, 'wechat', 'dev.wechat.apiclient_key', '微信支付商户私钥内容（开发环境）', '-----BEGIN PRIVATE KEY-----\n\n-----END PRIVATE KEY-----', 80, '2025-12-06 00:21:47', '2025-12-07 23:21:59');
INSERT INTO `config` (`id`, `group`, `key`, `description`, `value`, `status`, `created_at`, `updated_at`) VALUES (32, 'wechat', 'dev.wechat.pub_key', '微信支付公钥', '-----BEGIN PUBLIC KEY-----\n\n-----END PUBLIC KEY-----', 80, '2025-12-06 00:21:47', '2025-12-07 23:21:59');
COMMIT;

-- ----------------------------
-- Table structure for coupon
-- ----------------------------
DROP TABLE IF EXISTS `coupon`;
CREATE TABLE `coupon` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '优惠券ID',
  `code` varchar(64) NOT NULL DEFAULT '' COMMENT '优惠券代码',
  `name` varchar(128) NOT NULL DEFAULT '' COMMENT '优惠券名称',
  `description` varchar(512) NOT NULL DEFAULT '' COMMENT '优惠券描述',
  `type` varchar(16) NOT NULL DEFAULT '' COMMENT '优惠券类型:discount=折扣券,cash=现金券,shipping=运费券',
  `discount_type` varchar(16) NOT NULL DEFAULT '' COMMENT '折扣类型:percentage=百分比,fixed=固定金额',
  `discount_value` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '折扣值',
  `min_amount` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '最低消费金额',
  `max_discount` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '最大折扣金额',
  `usage_limit` int NOT NULL DEFAULT '0' COMMENT '使用次数限制',
  `user_limit` int NOT NULL DEFAULT '0' COMMENT '每用户使用次数限制',
  `applicable_products` json NOT NULL COMMENT '适用商品ID列表(JSON数组)',
  `applicable_categories` json NOT NULL COMMENT '适用分类ID列表(JSON数组)',
  `exclude_products` json NOT NULL COMMENT '排除商品ID列表(JSON数组)',
  `valid_from` timestamp NULL DEFAULT NULL COMMENT '有效期开始时间',
  `valid_to` timestamp NULL DEFAULT NULL COMMENT '有效期结束时间',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态:10=激活,20=已过期,30=禁用',
  `used_count` int NOT NULL DEFAULT '0' COMMENT '已使用次数',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_code` (`code`),
  KEY `idx_type` (`type`),
  KEY `idx_status` (`status`),
  KEY `idx_valid_from` (`valid_from`),
  KEY `idx_valid_until` (`valid_to`),
  KEY `idx_type_status` (`type`,`status`),
  KEY `idx_status_validity` (`status`,`valid_from`,`valid_to`),
  KEY `idx_discount_status` (`discount_type`,`discount_value`,`status`),
  KEY `idx_usage_limit_status` (`usage_limit`,`used_count`,`status`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='优惠券表';

-- ----------------------------
-- Records of coupon
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for group_buy
-- ----------------------------
DROP TABLE IF EXISTS `group_buy`;
CREATE TABLE `group_buy` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '拼团活动ID',
  `promotion_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '促销活动ID',
  `product_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '商品ID',
  `sku_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT 'SKU ID',
  `original_price` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '原价',
  `group_price` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '拼团价',
  `required_count` int NOT NULL DEFAULT '0' COMMENT '所需人数',
  `current_count` int NOT NULL DEFAULT '0' COMMENT '当前人数',
  `max_groups` int NOT NULL DEFAULT '0' COMMENT '最大成团数',
  `start_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '开始时间',
  `end_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '结束时间',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态:10=草稿,20=进行中,30=已结束',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  KEY `idx_promotion_id` (`promotion_id`),
  KEY `idx_product_id` (`product_id`),
  KEY `idx_sku_id` (`sku_id`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='拼团活动表';

-- ----------------------------
-- Records of group_buy
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for group_buy_participant
-- ----------------------------
DROP TABLE IF EXISTS `group_buy_participant`;
CREATE TABLE `group_buy_participant` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '参与记录ID',
  `group_buy_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '拼团活动ID',
  `user_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '用户ID',
  `order_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '订单ID',
  `group_price` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '拼团价格',
  `original_price` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '原价',
  `discount_amount` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '优惠金额',
  `joined_at` timestamp NULL DEFAULT NULL COMMENT '参与时间',
  `payment_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '支付时间',
  `complete_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '完成时间',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态:10=待支付,20=已支付,30=拼团成功,40=拼团失败,50=已取消',
  `remark` varchar(512) NOT NULL DEFAULT '' COMMENT '备注',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_group_buy_user_active` (`group_buy_id`,`user_id`,`status`),
  KEY `idx_group_buy_id` (`group_buy_id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_order_id` (`order_id`),
  KEY `idx_status_join_at` (`status`,`joined_at`),
  KEY `idx_user_status` (`user_id`,`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='拼团参与记录表';

-- ----------------------------
-- Records of group_buy_participant
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for i18n
-- ----------------------------
DROP TABLE IF EXISTS `i18n`;
CREATE TABLE `i18n` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `language` varchar(16) NOT NULL DEFAULT '' COMMENT '语言代码',
  `module` varchar(64) NOT NULL DEFAULT '' COMMENT '模块',
  `key` varchar(255) NOT NULL DEFAULT '' COMMENT '翻译键',
  `value` text NOT NULL COMMENT '翻译值',
  `description` varchar(512) NOT NULL DEFAULT '' COMMENT '描述',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态:80=启用,99=禁用',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_translation` (`language`,`module`,`key`),
  KEY `idx_language` (`language`),
  KEY `idx_module` (`module`),
  KEY `idx_status` (`status`),
  KEY `idx_language_module_key` (`language`,`module`,`key`),
  KEY `idx_module_status` (`module`,`status`),
  KEY `idx_language_status` (`language`,`status`)
) ENGINE=InnoDB AUTO_INCREMENT=1 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='国际化翻译表';

-- ----------------------------
-- Table structure for inventory_alert
-- ----------------------------
DROP TABLE IF EXISTS `inventory_alert`;
CREATE TABLE `inventory_alert` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '预警ID',
  `name` varchar(255) NOT NULL DEFAULT '' COMMENT '预警名称',
  `type` varchar(64) NOT NULL DEFAULT '' COMMENT '预警类型(low_stock,over_stock,expiry_stock,abnormal,safety_stock)',
  `level` varchar(16) NOT NULL DEFAULT '' COMMENT '预警级别(info,warning,error,critical)',
  `product_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '商品ID',
  `sku_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT 'SKU ID',
  `warehouse_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '仓库ID',
  `trigger_condition` varchar(64) NOT NULL DEFAULT '' COMMENT '触发条件(less_than,less_equal,greater_than,greater_equal,equal)',
  `threshold_value` decimal(15,2) NOT NULL DEFAULT '0.00' COMMENT '阈值',
  `notification_method` text NOT NULL COMMENT '通知方式(JSON数组)',
  `is_active` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否启用',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态:80=启用,20=禁用,30=待处理,40=已解决,50=已忽略',
  `last_triggered_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '最后触发时间',
  `trigger_count` int NOT NULL DEFAULT '0' COMMENT '触发次数',
  `description` text NOT NULL COMMENT '预警描述',
  `created_by` bigint unsigned NOT NULL DEFAULT '0' COMMENT '创建人ID',
  `updated_by` bigint unsigned NOT NULL DEFAULT '0' COMMENT '更新人ID',
  `is_deleted` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否删除',
  `deleted_by` bigint unsigned NOT NULL DEFAULT '0' COMMENT '删除人ID',
  `deleted_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '删除时间',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_type_status` (`type`,`status`),
  KEY `idx_product_id` (`product_id`),
  KEY `idx_sku_id` (`sku_id`),
  KEY `idx_warehouse_id` (`warehouse_id`),
  KEY `idx_is_active` (`is_active`),
  KEY `idx_is_deleted` (`is_deleted`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='库存预警规则表';

-- ----------------------------
-- Records of inventory_alert
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for inventory_alert_history
-- ----------------------------
DROP TABLE IF EXISTS `inventory_alert_history`;
CREATE TABLE `inventory_alert_history` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '历史ID',
  `alert_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '预警ID',
  `alert_name` varchar(255) NOT NULL DEFAULT '' COMMENT '预警名称',
  `type` varchar(64) NOT NULL DEFAULT '' COMMENT '预警类型',
  `level` varchar(16) NOT NULL DEFAULT '' COMMENT '预警级别',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态:10=待处理,20=处理中,30=已解决,50=已忽略',
  `trigger_type` varchar(64) NOT NULL DEFAULT '' COMMENT '触发类型',
  `trigger_data` json NOT NULL COMMENT '触发数据',
  `product_data` json NOT NULL COMMENT '产品数据',
  `message` text NOT NULL COMMENT '预警消息',
  `process_remark` text NOT NULL COMMENT '处理备注',
  `processor_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '处理人ID',
  `processed_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '处理时间',
  `trigger_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '触发时间',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  KEY `idx_alert_id` (`alert_id`),
  KEY `idx_type_status` (`type`,`status`),
  KEY `idx_trigger_at` (`trigger_at`),
  KEY `idx_processed_at` (`processed_at`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='库存预警历史表';

-- ----------------------------
-- Records of inventory_alert_history
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for inventory_analysis
-- ----------------------------
DROP TABLE IF EXISTS `inventory_analysis`;
CREATE TABLE `inventory_analysis` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '分析ID',
  `name` varchar(255) NOT NULL DEFAULT '' COMMENT '分析名称',
  `type` varchar(16) NOT NULL DEFAULT '' COMMENT '分析周期(daily,weekly,monthly,quarterly,yearly)',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态:10=待处理,20=运行中,80=已完成,99=失败',
  `start_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '开始时间',
  `end_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '结束时间',
  `product_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '商品ID',
  `category_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '分类ID',
  `warehouse_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '仓库ID',
  `supplier_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '供应商ID',
  `metrics` json NOT NULL COMMENT '分析指标',
  `parameters` json NOT NULL COMMENT '分析参数',
  `result_data` json NOT NULL COMMENT '分析结果',
  `progress` decimal(5,2) NOT NULL DEFAULT '0.00' COMMENT '分析进度',
  `description` text NOT NULL COMMENT '分析描述',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  KEY `idx_type_status` (`type`,`status`),
  KEY `idx_product_id` (`product_id`),
  KEY `idx_category_id` (`category_id`),
  KEY `idx_warehouse_id` (`warehouse_id`),
  KEY `idx_supplier_id` (`supplier_id`),
  KEY `idx_start_at` (`start_at`),
  KEY `idx_end_at` (`end_at`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='库存分析表';

-- ----------------------------
-- Records of inventory_analysis
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for oauth2_client
-- ----------------------------
DROP TABLE IF EXISTS `oauth2_client`;
CREATE TABLE `oauth2_client` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `partner_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '合作商ID',
  `client_id` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL DEFAULT '' COMMENT '客户端ID',
  `client_secret` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL DEFAULT '' COMMENT '客户端密钥',
  `name` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL DEFAULT '' COMMENT '客户端名称',
  `description` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL DEFAULT '' COMMENT '客户端描述',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态 80=启用 20=暂停 99=禁用',
  `expires_in` int NOT NULL DEFAULT '0' COMMENT '令牌过期时间（秒）',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE KEY `uk_client_id` (`client_id`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='OAuth2客户端表';

-- ----------------------------
-- Records of oauth2_client
-- ----------------------------
BEGIN;
INSERT INTO `oauth2_client` (`id`, `partner_id`, `client_id`, `client_secret`, `name`, `description`, `status`, `expires_in`, `created_at`, `updated_at`, `deleted_at`) VALUES (1, 1, '1111111', '1111111', 'Default Client', 'Default OAuth2 Client for Testing', 80, 3600, '2025-11-26 18:03:22', '2025-11-28 23:26:05', NULL);
COMMIT;

-- ----------------------------
-- Table structure for order
-- ----------------------------
DROP TABLE IF EXISTS `order`;
CREATE TABLE `order` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '订单ID',
  `order_no` varchar(64) NOT NULL DEFAULT '' COMMENT '订单号',
  `user_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '用户ID',
  `business_type` varchar(16) NOT NULL DEFAULT '' COMMENT '业务类型:physical=实体商品,virtual=虚拟商品,subscription=订阅服务,gaming=游戏道具',
  `order_type` varchar(16) NOT NULL DEFAULT '' COMMENT '订单类型:normal=普通订单,prescription=预售订单,custom=定制订单',
  `subtotal` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '商品小计',
  `shipping_fee` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '运费',
  `tax_amount` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '税费',
  `discount_amount` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '优惠金额',
  `total_amount` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '订单总金额',
  `paid_amount` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '已付金额',
  `currency` varchar(16) NOT NULL DEFAULT '' COMMENT '货币单位',
  `receiver_name` varchar(64) NOT NULL DEFAULT '' COMMENT '收货人姓名',
  `receiver_phone` varchar(16) NOT NULL DEFAULT '' COMMENT '收货人电话',
  `receiver_address` json NOT NULL COMMENT '收货地址(JSON格式)',
  `invoice_type` varchar(16) NOT NULL DEFAULT '' COMMENT '发票类型:none=不开发票,personal=个人发票,company=企业发票',
  `invoice_info` json NOT NULL COMMENT '发票信息(JSON格式)',
  `buyer_remark` varchar(512) NOT NULL DEFAULT '' COMMENT '买家备注',
  `seller_remark` varchar(512) NOT NULL DEFAULT '' COMMENT '卖家备注',
  `confirm_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '确认时间',
  `payment_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '支付时间',
  `shipping_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '发货时间',
  `completion_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '完成时间',
  `cancel_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '取消时间',
  `refund_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '退款时间',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '订单状态:10=待付款,20=已付款,30=已发货,40=已送达,50=已完成,99=已取消,98=已退款',
  `payment_status` tinyint NOT NULL DEFAULT '0' COMMENT '支付状态:10=未支付,20=支付中,30=已支付,40=支付失败,50=已退款',
  `shipping_status` tinyint NOT NULL DEFAULT '0' COMMENT '物流状态:10=未发货,20=已发货,30=运输中,40=已送达,50=已退回',
  `source` varchar(16) NOT NULL DEFAULT '' COMMENT '订单来源:web=网页,mobile=手机端,app=应用,api=接口',
  `client_ip` varchar(45) NOT NULL DEFAULT '' COMMENT '客户端IP',
  `expires_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '订单过期时间',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_order_no` (`order_no`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_status` (`status`),
  KEY `idx_payment_status` (`payment_status`),
  KEY `idx_business_type` (`business_type`),
  KEY `idx_created_at` (`created_at`),
  KEY `idx_total_amount` (`total_amount`),
  KEY `idx_expires_at` (`expires_at`),
  KEY `idx_user_status_created` (`user_id`,`status`,`created_at`),
  KEY `idx_status_payment` (`status`,`payment_status`),
  KEY `idx_business_status` (`business_type`,`status`),
  KEY `idx_payment_created` (`payment_status`,`created_at`),
  KEY `idx_shipping_status` (`shipping_status`,`status`),
  KEY `idx_expires_status` (`expires_at`,`status`),
  KEY `idx_amount_created` (`total_amount`,`created_at`),
  KEY `idx_order_no_status` (`order_no`,`status`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB AUTO_INCREMENT=1 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='订单表';

-- ----------------------------
-- Table structure for order_item
-- ----------------------------
DROP TABLE IF EXISTS `order_item`;
CREATE TABLE `order_item` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '订单商品ID',
  `order_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '订单ID',
  `product_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '产品ID',
  `sku_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT 'SKU ID',
  `product_name` varchar(255) NOT NULL DEFAULT '' COMMENT '商品名称',
  `product_image` varchar(512) NOT NULL DEFAULT '' COMMENT '商品图片',
  `spec_info` json NOT NULL COMMENT '规格信息(JSON格式)',
  `quantity` int NOT NULL DEFAULT '0' COMMENT '购买数量',
  `unit_price` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '单价',
  `total_price` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '小计',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  KEY `idx_order_id` (`order_id`),
  KEY `idx_product_id` (`product_id`),
  KEY `idx_sku_id` (`sku_id`),
  KEY `idx_order_product` (`order_id`,`product_id`),
  KEY `idx_product_created` (`product_id`,`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='订单商品表';

-- ----------------------------
-- Records of order_item
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for payment
-- ----------------------------
DROP TABLE IF EXISTS `payment`;
CREATE TABLE `payment` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '支付记录ID',
  `payment_no` varchar(64) NOT NULL DEFAULT '' COMMENT '支付流水号',
  `order_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '订单ID',
  `user_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '用户ID',
  `payment_method_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '支付方式ID',
  `amount` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '支付金额',
  `currency` varchar(16) NOT NULL DEFAULT '' COMMENT '货币单位',
  `exchange_rate` decimal(10,4) NOT NULL DEFAULT '1.0000' COMMENT '汇率',
  `third_party_trade_no` varchar(128) NOT NULL DEFAULT '' COMMENT '第三方交易号',
  `third_party_response` json NOT NULL COMMENT '第三方支付响应(JSON格式)',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '支付状态:10=待支付,20=处理中,30=支付成功,40=支付失败,50=已取消,60=已退款',
  `failure_reason` varchar(512) NOT NULL DEFAULT '' COMMENT '失败原因',
  `payment_details` json NOT NULL COMMENT '支付详情(JSON格式)',
  `client_ip` varchar(45) NOT NULL DEFAULT '' COMMENT '客户端IP',
  `user_agent` varchar(512) NOT NULL DEFAULT '' COMMENT '用户代理',
  `paid_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '支付成功时间',
  `failed_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '支付失败时间',
  `expires_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '支付过期时间',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_payment_no` (`payment_no`),
  KEY `idx_order_id` (`order_id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_payment_method_id` (`payment_method_id`),
  KEY `idx_third_party_trade_no` (`third_party_trade_no`),
  KEY `idx_status` (`status`),
  KEY `idx_created_at` (`created_at`),
  KEY `idx_expires_at` (`expires_at`),
  KEY `idx_order_status` (`order_id`,`status`),
  KEY `idx_user_status_created` (`user_id`,`status`,`created_at`),
  KEY `idx_method_status_created` (`payment_method_id`,`status`,`created_at`),
  KEY `idx_third_party_status` (`third_party_trade_no`,`status`),
  KEY `idx_expires_status` (`expires_at`,`status`),
  KEY `idx_amount_created` (`amount`,`created_at`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB AUTO_INCREMENT=1 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='支付记录表';

-- ----------------------------
-- Table structure for payment_method
-- ----------------------------
DROP TABLE IF EXISTS `payment_method`;
CREATE TABLE `payment_method` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '支付方式ID',
  `code` varchar(64) NOT NULL DEFAULT '' COMMENT '支付方式编码',
  `name` varchar(64) NOT NULL DEFAULT '' COMMENT '支付方式名称',
  `provider` varchar(64) NOT NULL DEFAULT '' COMMENT '支付提供商:wechat=微信,alipay=支付宝,stripe=Stripe',
  `type` varchar(16) NOT NULL DEFAULT '' COMMENT '支付类型:online=在线支付,offline=线下支付',
  `description` varchar(255) NOT NULL DEFAULT '' COMMENT '支付方式描述',
  `icon` varchar(512) NOT NULL DEFAULT '' COMMENT '支付方式图标',
  `config` json NOT NULL COMMENT '支付配置(JSON格式)',
  `enabled` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否启用',
  `sort_order` int NOT NULL DEFAULT '0' COMMENT '排序',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_code` (`code`),
  KEY `idx_provider` (`provider`),
  KEY `idx_enabled` (`enabled`),
  KEY `idx_sort_order` (`sort_order`),
  KEY `idx_provider_enabled` (`provider`,`enabled`),
  KEY `idx_enabled_sort` (`enabled`,`sort_order`)
) ENGINE=InnoDB AUTO_INCREMENT=6 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='支付方式表';

-- ----------------------------
-- Records of payment_method
-- ----------------------------
BEGIN;
INSERT INTO `payment_method` (`id`, `code`, `name`, `provider`, `type`, `description`, `icon`, `config`, `enabled`, `sort_order`, `created_at`, `updated_at`, `deleted_at`) VALUES (1, 'wechat_jsapi', '微信支付', 'wechat', 'online', '微信JSAPI支付适用于小程序和公众号内支付', '/assets/icons/we-chat-pay.png', '{}', 1, 1, '2025-11-22 00:20:04', '2025-12-06 00:21:49', NULL);
INSERT INTO `payment_method` (`id`, `code`, `name`, `provider`, `type`, `description`, `icon`, `config`, `enabled`, `sort_order`, `created_at`, `updated_at`, `deleted_at`) VALUES (2, 'alipay', '支付宝', 'alipay', 'online', '支付宝支持网页支付、手机支付等多种方式', '/assets/icons/alipay.png', '{}', 1, 2, '2025-11-22 00:20:04', '2025-11-22 00:20:04', NULL);
INSERT INTO `payment_method` (`id`, `code`, `name`, `provider`, `type`, `description`, `icon`, `config`, `enabled`, `sort_order`, `created_at`, `updated_at`, `deleted_at`) VALUES (3, 'stripe', 'Stripe信用卡', 'stripe', 'online', '支持Visa、MasterCard等国际信用卡支付', '/assets/icons/stripe.png', '{}', 1, 3, '2025-11-22 00:20:04', '2025-11-22 00:20:04', NULL);
INSERT INTO `payment_method` (`id`, `code`, `name`, `provider`, `type`, `description`, `icon`, `config`, `enabled`, `sort_order`, `created_at`, `updated_at`, `deleted_at`) VALUES (4, 'paypal', 'PayPal', 'paypal', 'online', '全球最大的在线支付平台之一', '/assets/icons/paypal.png', '{}', 0, 4, '2025-11-22 00:20:04', '2025-11-22 00:20:04', NULL);
INSERT INTO `payment_method` (`id`, `code`, `name`, `provider`, `type`, `description`, `icon`, `config`, `enabled`, `sort_order`, `created_at`, `updated_at`, `deleted_at`) VALUES (5, 'wechat_h5', '微信H5支付', 'wechat', 'online', '微信H5支付适用于手机浏览器支付', '/assets/icons/we-chat-pay.png', '{\"type\": \"h5\"}', 1, 5, '2025-12-06 00:21:49', '2025-12-06 00:21:49', NULL);
COMMIT;

-- ----------------------------
-- Table structure for permission
-- ----------------------------
DROP TABLE IF EXISTS `permission`;
CREATE TABLE `permission` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '权限ID',
  `name` varchar(128) NOT NULL DEFAULT '' COMMENT '权限名称',
  `code` varchar(128) NOT NULL DEFAULT '' COMMENT '权限编码',
  `type` varchar(16) NOT NULL DEFAULT '' COMMENT '权限类型: menu=菜单, button=按钮, api=接口',
  `path` varchar(255) NOT NULL DEFAULT '' COMMENT '路径',
  `method` varchar(16) NOT NULL DEFAULT '' COMMENT 'HTTP方法',
  `parent_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '父级ID',
  `sort_order` int NOT NULL DEFAULT '0' COMMENT '排序',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态:80=启用,99=禁用',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_code` (`code`),
  KEY `idx_parent_id` (`parent_id`),
  KEY `idx_type` (`type`),
  KEY `idx_status` (`status`),
  KEY `idx_parent_type_status` (`parent_id`,`type`,`status`),
  KEY `idx_type_status` (`type`,`status`)
) ENGINE=InnoDB AUTO_INCREMENT=17 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='权限表';

-- ----------------------------
-- Records of permission
-- ----------------------------
BEGIN;
INSERT INTO `permission` (`id`, `name`, `code`, `type`, `path`, `method`, `parent_id`, `sort_order`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (1, '系统管理', 'system', 'menu', '/system', '', 0, 1, 10, '2025-11-22 00:20:04', '2025-11-22 00:20:04', '2025-11-22 00:20:04');
INSERT INTO `permission` (`id`, `name`, `code`, `type`, `path`, `method`, `parent_id`, `sort_order`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (2, '用户管理', 'system:user', 'menu', '/system/user', '', 1, 1, 10, '2025-11-22 00:20:04', '2025-11-22 00:20:04', '2025-11-22 00:20:04');
INSERT INTO `permission` (`id`, `name`, `code`, `type`, `path`, `method`, `parent_id`, `sort_order`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (3, '用户查询', 'system:user:list', 'api', '/api/casbin/user/list', 'GET', 2, 1, 10, '2025-11-22 00:20:04', '2025-11-22 00:20:04', '2025-11-22 00:20:04');
INSERT INTO `permission` (`id`, `name`, `code`, `type`, `path`, `method`, `parent_id`, `sort_order`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (4, '用户新增', 'system:user:create', 'api', '/api/casbin/user/create', 'POST', 2, 2, 10, '2025-11-22 00:20:04', '2025-11-22 00:20:04', '2025-11-22 00:20:04');
INSERT INTO `permission` (`id`, `name`, `code`, `type`, `path`, `method`, `parent_id`, `sort_order`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (5, '用户编辑', 'system:user:update', 'api', '/api/casbin/user/update', 'PUT', 2, 3, 10, '2025-11-22 00:20:04', '2025-11-22 00:20:04', '2025-11-22 00:20:04');
INSERT INTO `permission` (`id`, `name`, `code`, `type`, `path`, `method`, `parent_id`, `sort_order`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (6, '用户删除', 'system:user:delete', 'api', '/api/casbin/user/delete', 'DELETE', 2, 4, 10, '2025-11-22 00:20:04', '2025-11-22 00:20:04', '2025-11-22 00:20:04');
INSERT INTO `permission` (`id`, `name`, `code`, `type`, `path`, `method`, `parent_id`, `sort_order`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (7, '角色管理', 'system:role', 'menu', '/system/role', '', 1, 2, 10, '2025-11-22 00:20:04', '2025-11-22 00:20:04', '2025-11-22 00:20:04');
INSERT INTO `permission` (`id`, `name`, `code`, `type`, `path`, `method`, `parent_id`, `sort_order`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (8, '角色查询', 'system:role:list', 'api', '/api/casbin/role/list', 'GET', 7, 1, 10, '2025-11-22 00:20:04', '2025-11-22 00:20:04', '2025-11-22 00:20:04');
INSERT INTO `permission` (`id`, `name`, `code`, `type`, `path`, `method`, `parent_id`, `sort_order`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (9, '角色新增', 'system:role:create', 'api', '/api/casbin/role/create', 'POST', 7, 2, 10, '2025-11-22 00:20:04', '2025-11-22 00:20:04', '2025-11-22 00:20:04');
INSERT INTO `permission` (`id`, `name`, `code`, `type`, `path`, `method`, `parent_id`, `sort_order`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (10, '角色编辑', 'system:role:update', 'api', '/api/casbin/role/update', 'PUT', 7, 3, 10, '2025-11-22 00:20:04', '2025-11-22 00:20:04', '2025-11-22 00:20:04');
INSERT INTO `permission` (`id`, `name`, `code`, `type`, `path`, `method`, `parent_id`, `sort_order`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (11, '角色删除', 'system:role:delete', 'api', '/api/casbin/role/delete', 'DELETE', 7, 4, 10, '2025-11-22 00:20:04', '2025-11-22 00:20:04', '2025-11-22 00:20:04');
INSERT INTO `permission` (`id`, `name`, `code`, `type`, `path`, `method`, `parent_id`, `sort_order`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (12, '权限管理', 'system:permission', 'menu', '/system/permission', '', 1, 3, 10, '2025-11-22 00:20:04', '2025-11-22 00:20:04', '2025-11-22 00:20:04');
INSERT INTO `permission` (`id`, `name`, `code`, `type`, `path`, `method`, `parent_id`, `sort_order`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (13, '权限查询', 'system:permission:list', 'api', '/api/casbin/permission/list', 'GET', 12, 1, 10, '2025-11-22 00:20:04', '2025-11-22 00:20:04', '2025-11-22 00:20:04');
INSERT INTO `permission` (`id`, `name`, `code`, `type`, `path`, `method`, `parent_id`, `sort_order`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (14, '权限新增', 'system:permission:create', 'api', '/api/casbin/permission/create', 'POST', 12, 2, 10, '2025-11-22 00:20:04', '2025-11-22 00:20:04', '2025-11-22 00:20:04');
INSERT INTO `permission` (`id`, `name`, `code`, `type`, `path`, `method`, `parent_id`, `sort_order`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (15, '权限编辑', 'system:permission:update', 'api', '/api/casbin/permission/update', 'PUT', 12, 3, 10, '2025-11-22 00:20:04', '2025-11-22 00:20:04', '2025-11-22 00:20:04');
INSERT INTO `permission` (`id`, `name`, `code`, `type`, `path`, `method`, `parent_id`, `sort_order`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (16, '权限删除', 'system:permission:delete', 'api', '/api/casbin/permission/delete', 'DELETE', 12, 4, 10, '2025-11-22 00:20:04', '2025-11-22 00:20:04', '2025-11-22 00:20:04');
COMMIT;

-- ----------------------------
-- Table structure for product
-- ----------------------------
DROP TABLE IF EXISTS `product`;
CREATE TABLE `product` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '产品ID',
  `category_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '分类ID',
  `name` varchar(255) NOT NULL DEFAULT '' COMMENT '产品名称',
  `code` varchar(128) NOT NULL DEFAULT '' COMMENT '产品编码',
  `description` text NOT NULL COMMENT '产品描述',
  `short_description` varchar(512) NOT NULL DEFAULT '' COMMENT '产品简述',
  `images` json NOT NULL COMMENT '产品图片列表(JSON数组)',
  `video_url` varchar(512) NOT NULL DEFAULT '' COMMENT '产品视频URL',
  `business_type` varchar(16) NOT NULL DEFAULT 'physical' COMMENT '业务类型:physical=实体商品,virtual=虚拟商品,subscription=订阅服务,gaming=游戏道具',
  `product_type` varchar(16) NOT NULL DEFAULT 'standard' COMMENT '产品类型:standard=标准产品,custom=定制产品,bundle=套餐产品',
  `price_type` varchar(16) NOT NULL DEFAULT 'fixed' COMMENT '价格类型:fixed=固定价格,range=价格区间,custom=自定义价格',
  `price` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '标准价格',
  `original_price` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '原价',
  `min_price` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '最低价格(当price_type为range时)',
  `max_price` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '最高价格(当price_type为range时)',
  `currency` varchar(16) NOT NULL DEFAULT 'CNY' COMMENT '货币单位',
  `stock_type` varchar(16) NOT NULL DEFAULT 'unlimited' COMMENT '库存类型:limited=有限库存,unlimited=无限库存',
  `stock_quantity` int NOT NULL DEFAULT '0' COMMENT '库存数量',
  `stock_alert_threshold` int NOT NULL DEFAULT '0' COMMENT '库存预警阈值',
  `sold_count` int NOT NULL DEFAULT '0' COMMENT '已售数量',
  `subscription_period` varchar(16) NOT NULL DEFAULT '' COMMENT '订阅周期:day,week,month,quarter,year',
  `subscription_duration` int NOT NULL DEFAULT '0' COMMENT '订阅周期数量',
  `trial_period_days` int NOT NULL DEFAULT '0' COMMENT '试用天数',
  `auto_renew` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否自动续订',
  `virtual_type` varchar(64) NOT NULL DEFAULT '' COMMENT '虚拟商品类型:software=软件,course=课程,ebook=电子书,music=音乐,video=视频',
  `download_url` varchar(512) NOT NULL DEFAULT '' COMMENT '下载链接',
  `access_url` varchar(512) NOT NULL DEFAULT '' COMMENT '访问链接',
  `game_item_type` varchar(64) NOT NULL DEFAULT '' COMMENT '游戏道具类型:weapon=武器,skin=皮肤,currency=游戏币,prop=道具',
  `game_item_rarity` varchar(16) NOT NULL DEFAULT '' COMMENT '稀有度:common=普通,rare=稀有,epic=史诗,legendary=传说',
  `game_effect` json NOT NULL COMMENT '游戏效果(JSON格式)',
  `weight` decimal(8,2) NOT NULL DEFAULT '0.00' COMMENT '重量(kg)',
  `dimensions` json NOT NULL COMMENT '尺寸:{"length":10,"width":10,"height":10}',
  `tags` json NOT NULL COMMENT '标签(JSON数组)',
  `attributes` json NOT NULL COMMENT '自定义属性(JSON)',
  `is_featured` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否推荐',
  `is_digital` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否数字商品',
  `requires_shipping` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否需要物流',
  `tax_inclusive` tinyint(1) NOT NULL DEFAULT '0' COMMENT '价格是否含税',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态:10=上架,20=下架,30=草稿,99=删除',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_code` (`code`),
  KEY `idx_category_id` (`category_id`),
  KEY `idx_business_type` (`business_type`),
  KEY `idx_status` (`status`),
  KEY `idx_price` (`price`),
  KEY `idx_is_featured` (`is_featured`),
  KEY `idx_created_at` (`created_at`),
  KEY `idx_category_status` (`category_id`,`status`),
  KEY `idx_status_featured` (`status`,`is_featured`),
  KEY `idx_business_type_status` (`business_type`,`status`),
  KEY `idx_price_range_status` (`price`,`status`),
  KEY `idx_created_status` (`created_at`,`status`),
  KEY `idx_stock_alert` (`stock_type`,`stock_quantity`,`stock_alert_threshold`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='产品表';

-- ----------------------------
-- Records of product
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for product_category
-- ----------------------------
DROP TABLE IF EXISTS `product_category`;
CREATE TABLE `product_category` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '分类ID',
  `parent_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '父分类ID，0表示顶级分类',
  `name` varchar(128) NOT NULL DEFAULT '' COMMENT '分类名称',
  `code` varchar(64) NOT NULL DEFAULT '' COMMENT '分类编码',
  `description` varchar(512) NOT NULL DEFAULT '' COMMENT '分类描述',
  `icon` varchar(255) NOT NULL DEFAULT '' COMMENT '分类图标',
  `sort_order` int NOT NULL DEFAULT '0' COMMENT '排序',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态:80=启用,20=禁用,99=删除',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_code` (`code`),
  KEY `idx_parent_id` (`parent_id`),
  KEY `idx_status` (`status`),
  KEY `idx_sort_order` (`sort_order`),
  KEY `idx_parent_status` (`parent_id`,`status`),
  KEY `idx_status_sort` (`status`,`sort_order`)
) ENGINE=InnoDB AUTO_INCREMENT=7 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='产品分类表';

-- ----------------------------
-- Records of product_category
-- ----------------------------
BEGIN;
INSERT INTO `product_category` (`id`, `parent_id`, `name`, `code`, `description`, `icon`, `sort_order`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (1, 0, '电子产品', 'electronics', '各类电子设备和配件', '', 1, 10, '2025-11-22 00:20:04', '2025-11-22 00:20:04', NULL);
INSERT INTO `product_category` (`id`, `parent_id`, `name`, `code`, `description`, `icon`, `sort_order`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (2, 0, '服装鞋帽', 'clothing', '时尚服装和配饰', '', 2, 10, '2025-11-22 00:20:04', '2025-11-22 00:20:04', NULL);
INSERT INTO `product_category` (`id`, `parent_id`, `name`, `code`, `description`, `icon`, `sort_order`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (3, 0, '家居用品', 'home', '家居装饰和生活用品', '', 3, 10, '2025-11-22 00:20:04', '2025-11-22 00:20:04', NULL);
INSERT INTO `product_category` (`id`, `parent_id`, `name`, `code`, `description`, `icon`, `sort_order`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (4, 0, '图书音像', 'books', '图书、音乐、影视等文化产品', '', 4, 10, '2025-11-22 00:20:04', '2025-11-22 00:20:04', NULL);
INSERT INTO `product_category` (`id`, `parent_id`, `name`, `code`, `description`, `icon`, `sort_order`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (5, 0, '虚拟服务', 'virtual', '软件、课程、会员等虚拟产品', '', 5, 10, '2025-11-22 00:20:04', '2025-11-22 00:20:04', NULL);
INSERT INTO `product_category` (`id`, `parent_id`, `name`, `code`, `description`, `icon`, `sort_order`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (6, 0, '游戏道具', 'gaming', '游戏内虚拟道具和货币', '', 6, 10, '2025-11-22 00:20:04', '2025-11-22 00:20:04', NULL);
COMMIT;

-- ----------------------------
-- Table structure for product_review
-- ----------------------------
DROP TABLE IF EXISTS `product_review`;
CREATE TABLE `product_review` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '评价ID',
  `product_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '商品ID',
  `order_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '订单ID',
  `order_item_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '订单项ID',
  `user_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '用户ID',
  `rating` tinyint(1) NOT NULL DEFAULT '5' COMMENT '评分:1-5星',
  `title` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '评价标题',
  `content` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '评价内容',
  `images` json NOT NULL COMMENT '评价图片(JSON数组)',
  `tags` varchar(512) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '评价标签(逗号分隔)',
  `is_anonymous` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否匿名评价:0=否,1=是',
  `is_verified_purchase` tinyint(1) NOT NULL DEFAULT '1' COMMENT '是否已验证购买:0=否,1=是',
  `helpful_count` int unsigned NOT NULL DEFAULT '0' COMMENT '有用数',
  `not_helpful_count` int unsigned NOT NULL DEFAULT '0' COMMENT '无用数',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态:0=待审核,1=已发布,2=已拒绝,3=已隐藏',
  `admin_reply` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '管理员回复',
  `admin_reply_at` timestamp NULL DEFAULT NULL COMMENT '管理员回复时间',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_product_order_user` (`product_id`,`order_id`,`user_id`),
  KEY `idx_product_id` (`product_id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_order_id` (`order_id`),
  KEY `idx_rating` (`rating`),
  KEY `idx_status` (`status`),
  KEY `idx_created_at` (`created_at`),
  KEY `idx_helpful_count` (`helpful_count`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='产品评价表';

-- ----------------------------
-- Records of product_review
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for product_review_helpful
-- ----------------------------
DROP TABLE IF EXISTS `product_review_helpful`;
CREATE TABLE `product_review_helpful` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '记录ID',
  `review_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '评价ID',
  `user_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '用户ID',
  `is_helpful` tinyint(1) NOT NULL DEFAULT '1' COMMENT '是否有用:0=否,1=是',
  `ip_address` varchar(45) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT 'IP地址',
  `user_agent` varchar(512) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '用户代理',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_review_user` (`review_id`,`user_id`),
  KEY `idx_review_id` (`review_id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='评价有用记录表';

-- ----------------------------
-- Records of product_review_helpful
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for product_review_report
-- ----------------------------
DROP TABLE IF EXISTS `product_review_report`;
CREATE TABLE `product_review_report` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '举报ID',
  `review_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '评价ID',
  `user_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '举报用户ID',
  `reason` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '举报原因',
  `description` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '举报描述',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '处理状态:0=待处理,1=已处理,2=已忽略',
  `admin_note` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '管理员备注',
  `processed_by` bigint unsigned NOT NULL DEFAULT '0' COMMENT '处理人ID',
  `processed_at` timestamp NULL DEFAULT NULL COMMENT '处理时间',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  KEY `idx_review_id` (`review_id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_status` (`status`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='评价举报表';

-- ----------------------------
-- Records of product_review_report
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for product_review_stats
-- ----------------------------
DROP TABLE IF EXISTS `product_review_stats`;
CREATE TABLE `product_review_stats` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '统计ID',
  `product_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '商品ID',
  `total_reviews` int unsigned NOT NULL DEFAULT '0' COMMENT '总评价数',
  `average_rating` decimal(3,2) unsigned NOT NULL DEFAULT '0.00' COMMENT '平均评分',
  `rating_1_count` int unsigned NOT NULL DEFAULT '0' COMMENT '1星评价数',
  `rating_2_count` int unsigned NOT NULL DEFAULT '0' COMMENT '2星评价数',
  `rating_3_count` int unsigned NOT NULL DEFAULT '0' COMMENT '3星评价数',
  `rating_4_count` int unsigned NOT NULL DEFAULT '0' COMMENT '4星评价数',
  `rating_5_count` int unsigned NOT NULL DEFAULT '0' COMMENT '5星评价数',
  `verified_purchase_count` int unsigned NOT NULL DEFAULT '0' COMMENT '已验证购买评价数',
  `image_review_count` int unsigned NOT NULL DEFAULT '0' COMMENT '有图评价数',
  `last_review_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '最后一条评价ID',
  `last_review_at` timestamp NULL DEFAULT NULL COMMENT '最后评价时间',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_product_id` (`product_id`),
  KEY `idx_average_rating` (`average_rating`),
  KEY `idx_total_reviews` (`total_reviews`),
  KEY `idx_last_review_at` (`last_review_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='产品评价统计表';

-- ----------------------------
-- Records of product_review_stats
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for product_sku
-- ----------------------------
DROP TABLE IF EXISTS `product_sku`;
CREATE TABLE `product_sku` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT 'SKU ID',
  `product_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '产品ID',
  `sku_code` varchar(128) NOT NULL DEFAULT '' COMMENT 'SKU编码',
  `spec_combination` json NOT NULL COMMENT '规格组合(JSON格式)',
  `name` varchar(255) NOT NULL DEFAULT '' COMMENT 'SKU名称',
  `price` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT 'SKU价格',
  `original_price` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT 'SKU原价',
  `stock_quantity` int NOT NULL DEFAULT '0' COMMENT 'SKU库存',
  `image_url` varchar(512) NOT NULL DEFAULT '' COMMENT 'SKU主图',
  `weight` decimal(8,2) NOT NULL DEFAULT '0.00' COMMENT '重量(kg)',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态:80=启用,20=禁用',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_sku_code` (`sku_code`),
  KEY `idx_product_id` (`product_id`),
  KEY `idx_price` (`price`),
  KEY `idx_stock_quantity` (`stock_quantity`),
  KEY `idx_product_status` (`product_id`,`status`),
  KEY `idx_price_stock` (`price`,`stock_quantity`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='产品SKU表';

-- ----------------------------
-- Records of product_sku
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for product_spec
-- ----------------------------
DROP TABLE IF EXISTS `product_spec`;
CREATE TABLE `product_spec` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '规格ID',
  `product_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '产品ID',
  `name` varchar(128) NOT NULL DEFAULT '' COMMENT '规格名称，如颜色、尺寸',
  `type` varchar(16) NOT NULL DEFAULT '' COMMENT '规格类型:option=选项,text=文本,number=数字,image=图片',
  `required` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否必选',
  `sort_order` int NOT NULL DEFAULT '0' COMMENT '排序',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态:80=启用,20=禁用',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  KEY `idx_product_id` (`product_id`),
  KEY `idx_sort_order` (`sort_order`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='产品规格表';

-- ----------------------------
-- Records of product_spec
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for product_spec_value
-- ----------------------------
DROP TABLE IF EXISTS `product_spec_value`;
CREATE TABLE `product_spec_value` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '规格值ID',
  `spec_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '规格ID',
  `value` varchar(255) NOT NULL DEFAULT '' COMMENT '规格值',
  `display_value` varchar(255) NOT NULL DEFAULT '' COMMENT '显示值',
  `image_url` varchar(512) NOT NULL DEFAULT '' COMMENT '图片URL(当规格类型为image时)',
  `price_adjustment` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '价格调整',
  `stock_adjustment` int NOT NULL DEFAULT '0' COMMENT '库存调整',
  `sort_order` int NOT NULL DEFAULT '0' COMMENT '排序',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态:80=启用,20=禁用',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  KEY `idx_spec_id` (`spec_id`),
  KEY `idx_sort_order` (`sort_order`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='产品规格值表';

-- ----------------------------
-- Records of product_spec_value
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for promotion
-- ----------------------------
DROP TABLE IF EXISTS `promotion`;
CREATE TABLE `promotion` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '促销活动ID',
  `name` varchar(255) NOT NULL DEFAULT '' COMMENT '促销活动名称',
  `type` varchar(64) NOT NULL DEFAULT '' COMMENT '促销类型(discount,flash_sale,bargain,group_buy,gift,coupon)',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态:10=草稿,20=启用,30=暂停,40=过期,99=取消',
  `description` text NOT NULL COMMENT '促销描述',
  `start_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '开始时间',
  `end_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '结束时间',
  `priority` int NOT NULL DEFAULT '0' COMMENT '优先级',
  `is_active` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否启用',
  `config` json NOT NULL COMMENT '促销配置(JSON)',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  KEY `idx_type_status` (`type`,`status`),
  KEY `idx_at` (`start_at`,`end_at`),
  KEY `idx_priority` (`priority` DESC),
  KEY `idx_is_active` (`is_active`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='促销活动表';

-- ----------------------------
-- Records of promotion
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for promotion_product
-- ----------------------------
DROP TABLE IF EXISTS `promotion_product`;
CREATE TABLE `promotion_product` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '促销商品关联ID',
  `promotion_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '促销活动ID',
  `product_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '商品ID',
  `sku_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT 'SKU ID (0表示适用于该商品所有SKU)',
  `discount_type` varchar(64) NOT NULL DEFAULT '' COMMENT '折扣类型(percentage,fixed_amount,price)',
  `discount_value` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '折扣值',
  `max_discount_amount` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '最大折扣金额',
  `stock_limit` int NOT NULL DEFAULT '0' COMMENT '库存限制',
  `user_limit` int NOT NULL DEFAULT '0' COMMENT '用户购买限制',
  `is_active` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否启用',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_promotion_product` (`promotion_id`,`product_id`,`sku_id`),
  KEY `idx_promotion_id` (`promotion_id`),
  KEY `idx_product_id` (`product_id`),
  KEY `idx_sku_id` (`sku_id`),
  KEY `idx_promotion_active` (`promotion_id`,`is_active`),
  KEY `idx_product_active` (`product_id`,`is_active`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='促销商品关联表';

-- ----------------------------
-- Records of promotion_product
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for refund
-- ----------------------------
DROP TABLE IF EXISTS `refund`;
CREATE TABLE `refund` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '退款记录ID',
  `refund_no` varchar(64) NOT NULL DEFAULT '' COMMENT '退款流水号',
  `refund_request_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '退款申请ID',
  `payment_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '原支付记录ID',
  `user_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '用户ID',
  `amount` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '退款金额',
  `currency` varchar(16) NOT NULL DEFAULT '' COMMENT '货币单位',
  `exchange_rate` decimal(10,4) NOT NULL DEFAULT '1.0000' COMMENT '汇率',
  `third_party_refund_no` varchar(128) NOT NULL DEFAULT '' COMMENT '第三方退款单号',
  `third_party_response` json NOT NULL COMMENT '第三方退款响应(JSON格式)',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '退款状态:10=待退款,20=退款中,30=退款成功,40=退款失败',
  `failure_reason` varchar(512) NOT NULL DEFAULT '' COMMENT '失败原因',
  `refunded_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '退款成功时间',
  `failed_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '退款失败时间',
  `refund_details` json NOT NULL COMMENT '退款详情(JSON格式)',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_refund_no` (`refund_no`),
  KEY `idx_refund_request_id` (`refund_request_id`),
  KEY `idx_payment_id` (`payment_id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_third_party_refund_no` (`third_party_refund_no`),
  KEY `idx_status` (`status`),
  KEY `idx_created_at` (`created_at`),
  KEY `idx_request_status` (`refund_request_id`,`status`),
  KEY `idx_payment_status_created` (`payment_id`,`status`,`created_at`),
  KEY `idx_third_party_status` (`third_party_refund_no`,`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='退款记录表';

-- ----------------------------
-- Records of refund
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for refund_request
-- ----------------------------
DROP TABLE IF EXISTS `refund_request`;
CREATE TABLE `refund_request` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '退款申请ID',
  `refund_no` varchar(64) NOT NULL DEFAULT '' COMMENT '退款单号',
  `order_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '订单ID',
  `user_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '用户ID',
  `payment_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '原支付记录ID',
  `refund_amount` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '退款金额',
  `refund_reason` varchar(255) NOT NULL DEFAULT '' COMMENT '退款原因',
  `refund_type` varchar(16) NOT NULL DEFAULT '' COMMENT '退款类型:full=全额退款,partial=部分退款',
  `description` text NOT NULL COMMENT '退款描述',
  `refund_items` json NOT NULL COMMENT '退款商品列表(JSON格式)',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '退款状态:10=待审核,20=已同意,30=已拒绝,40=处理中,50=已完成,60=已取消',
  `processor_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '处理人ID',
  `process_remark` varchar(512) NOT NULL DEFAULT '' COMMENT '处理备注',
  `refund_method` varchar(16) NOT NULL DEFAULT '' COMMENT '退款方式:original=原路退回,balance=退到余额,bank=银行转账',
  `refund_account_info` json NOT NULL COMMENT '退款账户信息(JSON格式)',
  `applied_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '申请时间',
  `processed_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '处理时间',
  `completed_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '完成时间',
  `rejected_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '拒绝时间',
  `evidence_images` json NOT NULL COMMENT '证据图片(JSON数组)',
  `evidence_description` text NOT NULL COMMENT '证据描述',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_refund_no` (`refund_no`),
  KEY `idx_order_id` (`order_id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_payment_id` (`payment_id`),
  KEY `idx_status` (`status`),
  KEY `idx_applied_at` (`applied_at`),
  KEY `idx_order_status` (`order_id`,`status`),
  KEY `idx_user_status_applied` (`user_id`,`status`,`applied_at`),
  KEY `idx_payment_status` (`payment_id`,`status`),
  KEY `idx_status_processed` (`status`,`processed_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='退款申请表';

-- ----------------------------
-- Records of refund_request
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for replenishment
-- ----------------------------
DROP TABLE IF EXISTS `replenishment`;
CREATE TABLE `replenishment` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '补货记录ID',
  `product_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '商品ID',
  `sku_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT 'SKU ID',
  `warehouse_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '仓库ID',
  `replenishment_type` varchar(16) NOT NULL DEFAULT '' COMMENT '补货策略(manual,auto,scheduled,predictive,vendor)',
  `quantity` int NOT NULL DEFAULT '0' COMMENT '补货数量',
  `received_quantity` int NOT NULL DEFAULT '0' COMMENT '实际收货数量',
  `supplier_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '供应商ID',
  `estimated_cost` decimal(15,2) NOT NULL DEFAULT '0.00' COMMENT '预估成本',
  `actual_cost` decimal(15,2) NOT NULL DEFAULT '0.00' COMMENT '实际成本',
  `priority` int NOT NULL DEFAULT '0' COMMENT '优先级(1-10)',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态:10=待处理,20=已批准,30=已订购,40=已发货,50=已送达,99=已取消',
  `expected_date` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '预计到货日期',
  `actual_date` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '实际到货日期',
  `lead_at` int NOT NULL DEFAULT '0' COMMENT '前置时间(天)',
  `reason` varchar(512) NOT NULL DEFAULT '' COMMENT '补货原因',
  `internal_remark` text NOT NULL COMMENT '内部备注',
  `external_remark` text NOT NULL COMMENT '外部备注',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  KEY `idx_product_id` (`product_id`),
  KEY `idx_sku_id` (`sku_id`),
  KEY `idx_warehouse_id` (`warehouse_id`),
  KEY `idx_supplier_id` (`supplier_id`),
  KEY `idx_status` (`status`),
  KEY `idx_replenishment_type` (`replenishment_type`),
  KEY `idx_expected_date` (`expected_date`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='补货记录表';

-- ----------------------------
-- Records of replenishment
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for role
-- ----------------------------
DROP TABLE IF EXISTS `role`;
CREATE TABLE `role` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '角色ID',
  `name` varchar(64) NOT NULL DEFAULT '' COMMENT '角色名称',
  `code` varchar(64) NOT NULL DEFAULT '' COMMENT '角色编码',
  `description` varchar(255) NOT NULL DEFAULT '' COMMENT '角色描述',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态:80=启用,99=禁用',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_code` (`code`),
  KEY `idx_status` (`status`),
  KEY `idx_status_created` (`status`,`created_at`)
) ENGINE=InnoDB AUTO_INCREMENT=4 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='角色表';

-- ----------------------------
-- Records of role
-- ----------------------------
BEGIN;
INSERT INTO `role` (`id`, `name`, `code`, `description`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (1, '超级管理员', 'super_admin', '系统超级管理员，拥有所有权限', 10, '2025-11-22 00:20:04', '2025-11-22 00:20:04', '2025-11-22 00:20:04');
INSERT INTO `role` (`id`, `name`, `code`, `description`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (2, '管理员', 'admin', '系统管理员，拥有部分管理权限', 10, '2025-11-22 00:20:04', '2025-11-22 00:20:04', '2025-11-22 00:20:04');
INSERT INTO `role` (`id`, `name`, `code`, `description`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (3, '普通用户', 'user', '普通用户，拥有基本权限', 10, '2025-11-22 00:20:04', '2025-11-22 00:20:04', '2025-11-22 00:20:04');
COMMIT;

-- ----------------------------
-- Table structure for role_permission
-- ----------------------------
DROP TABLE IF EXISTS `role_permission`;
CREATE TABLE `role_permission` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `role_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '角色ID',
  `permission_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '权限ID',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_role_permission` (`role_id`,`permission_id`),
  KEY `fk_role_permission_permission_id` (`permission_id`)
) ENGINE=InnoDB AUTO_INCREMENT=64 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='角色权限关联表';

-- ----------------------------
-- Records of role_permission
-- ----------------------------
BEGIN;
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (1, 1, 1, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (2, 1, 2, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (3, 1, 3, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (4, 1, 4, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (5, 1, 5, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (6, 1, 6, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (7, 1, 7, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (8, 1, 8, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (9, 1, 9, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (10, 1, 10, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (11, 1, 11, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (12, 1, 12, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (13, 1, 13, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (14, 1, 14, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (15, 1, 15, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (16, 1, 16, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (32, 2, 1, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (33, 2, 2, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (34, 2, 3, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (35, 2, 4, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (36, 2, 5, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (37, 2, 6, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (38, 2, 7, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (39, 2, 8, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (40, 2, 9, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (41, 2, 10, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (42, 2, 11, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (43, 2, 12, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (44, 2, 13, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (45, 2, 14, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (46, 2, 15, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (47, 2, 16, '2025-11-22 00:20:04');
INSERT INTO `role_permission` (`id`, `role_id`, `permission_id`, `created_at`) VALUES (63, 3, 3, '2025-11-22 00:20:04');
COMMIT;

-- ----------------------------
-- Table structure for safety_stock
-- ----------------------------
DROP TABLE IF EXISTS `safety_stock`;
CREATE TABLE `safety_stock` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '安全库存ID',
  `product_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '商品ID',
  `sku_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT 'SKU ID',
  `warehouse_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '仓库ID',
  `method` varchar(16) NOT NULL DEFAULT '' COMMENT '计算方法(fixed,percentage,statistical,min_max,service_level,demand)',
  `min_level` int NOT NULL DEFAULT '0' COMMENT '最低库存',
  `max_level` int NOT NULL DEFAULT '0' COMMENT '最高库存',
  `current_stock` int NOT NULL DEFAULT '0' COMMENT '当前库存',
  `reorder_point` int NOT NULL DEFAULT '0' COMMENT '再订货点',
  `reorder_quantity` int NOT NULL DEFAULT '0' COMMENT '再订货量',
  `lead_at` int NOT NULL DEFAULT '0' COMMENT '前置时间',
  `service_level` decimal(3,2) NOT NULL DEFAULT '0.00' COMMENT '服务水平',
  `safety_factor` decimal(5,2) NOT NULL DEFAULT '0.00' COMMENT '安全系数',
  `demand_forecast` json NOT NULL COMMENT '需求预测',
  `is_active` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否启用',
  `description` text NOT NULL COMMENT '描述',
  `last_optimized_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '最后优化时间',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_product_sku_warehouse` (`product_id`,`sku_id`,`warehouse_id`),
  KEY `idx_product_id` (`product_id`),
  KEY `idx_sku_id` (`sku_id`),
  KEY `idx_warehouse_id` (`warehouse_id`),
  KEY `idx_is_active` (`is_active`),
  KEY `idx_reorder_point` (`reorder_point`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='安全库存表';

-- ----------------------------
-- Records of safety_stock
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for shipping
-- ----------------------------
DROP TABLE IF EXISTS `shipping`;
CREATE TABLE `shipping` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '物流记录ID',
  `shipping_no` varchar(64) NOT NULL DEFAULT '' COMMENT '物流单号',
  `order_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '订单ID',
  `shipping_company_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '物流公司ID',
  `sender_info` json NOT NULL COMMENT '发件人信息(JSON格式)',
  `receiver_info` json NOT NULL COMMENT '收件人信息(JSON格式)',
  `package_info` json NOT NULL COMMENT '包裹信息(JSON格式)',
  `weight` decimal(8,2) NOT NULL DEFAULT '0.00' COMMENT '重量(kg)',
  `dimensions` json NOT NULL COMMENT '尺寸(JSON格式)',
  `shipping_fee` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '运费',
  `currency` varchar(16) NOT NULL DEFAULT '' COMMENT '货币单位',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '物流状态:10=待发货,20=已发货,30=运输中,40=派送中,50=已送达,60=配送失败,70=已退回',
  `shipped_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '发货时间',
  `delivered_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '送达时间',
  `returned_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '退回时间',
  `remark` varchar(512) NOT NULL DEFAULT '' COMMENT '备注',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_shipping_no` (`shipping_no`),
  KEY `idx_order_id` (`order_id`),
  KEY `idx_shipping_company_id` (`shipping_company_id`),
  KEY `idx_status` (`status`),
  KEY `idx_shipped_at` (`shipped_at`),
  KEY `idx_order_status` (`order_id`,`status`),
  KEY `idx_company_status_shipped` (`shipping_company_id`,`status`,`shipped_at`),
  KEY `idx_status_delivered` (`status`,`delivered_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='物流记录表';

-- ----------------------------
-- Records of shipping
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for shipping_company
-- ----------------------------
DROP TABLE IF EXISTS `shipping_company`;
CREATE TABLE `shipping_company` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '物流公司ID',
  `code` varchar(64) NOT NULL DEFAULT '' COMMENT '物流公司编码',
  `name` varchar(128) NOT NULL DEFAULT '' COMMENT '物流公司名称',
  `website` varchar(255) NOT NULL DEFAULT '' COMMENT '官方网站',
  `phone` varchar(64) NOT NULL DEFAULT '' COMMENT '客服电话',
  `description` varchar(512) NOT NULL DEFAULT '' COMMENT '描述',
  `tracking_url_template` varchar(512) NOT NULL DEFAULT '' COMMENT '物流查询URL模板',
  `enabled` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否启用',
  `sort_order` int NOT NULL DEFAULT '0' COMMENT '排序',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_code` (`code`),
  KEY `idx_enabled` (`enabled`),
  KEY `idx_sort_order` (`sort_order`),
  KEY `idx_enabled_sort` (`enabled`,`sort_order`)
) ENGINE=InnoDB AUTO_INCREMENT=6 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='物流公司表';

-- ----------------------------
-- Records of shipping_company
-- ----------------------------
BEGIN;
INSERT INTO `shipping_company` (`id`, `code`, `name`, `website`, `phone`, `description`, `tracking_url_template`, `enabled`, `sort_order`, `created_at`, `updated_at`) VALUES (1, 'sf_express', '顺丰速运', 'https://www.sf-express.com', '95338', '', 'https://www.sf-express.com/sf-service-owf-web/main/waybill?searchType=1&searchLanguage=zh&encode=utf-8&waybillNo={trackingNo}', 1, 1, '2025-11-22 00:20:04', '2025-11-22 00:20:04');
INSERT INTO `shipping_company` (`id`, `code`, `name`, `website`, `phone`, `description`, `tracking_url_template`, `enabled`, `sort_order`, `created_at`, `updated_at`) VALUES (2, 'sto', '申通快递', 'https://www.sto.cn', '95543', '', 'https://www.sto.cn/queryBill?waybillNo={trackingNo}', 1, 2, '2025-11-22 00:20:04', '2025-11-22 00:20:04');
INSERT INTO `shipping_company` (`id`, `code`, `name`, `website`, `phone`, `description`, `tracking_url_template`, `enabled`, `sort_order`, `created_at`, `updated_at`) VALUES (3, 'yt', '圆通速递', 'https://www.yto.net.cn', '95554', '', 'https://www.yto.net.cn/sort?waybillNo={trackingNo}', 1, 3, '2025-11-22 00:20:04', '2025-11-22 00:20:04');
INSERT INTO `shipping_company` (`id`, `code`, `name`, `website`, `phone`, `description`, `tracking_url_template`, `enabled`, `sort_order`, `created_at`, `updated_at`) VALUES (4, 'zto', '中通快递', 'https://www.zto.com', '95311', '', 'https://www.zto.com/QueryBill/waybillNo/{trackingNo}', 1, 4, '2025-11-22 00:20:04', '2025-11-22 00:20:04');
INSERT INTO `shipping_company` (`id`, `code`, `name`, `website`, `phone`, `description`, `tracking_url_template`, `enabled`, `sort_order`, `created_at`, `updated_at`) VALUES (5, 'jd_logistics', '京东物流', 'https://www.jdl.com', '950616', '', 'https://www.jdl.com/cn/query?billCode={trackingNo}', 1, 5, '2025-11-22 00:20:04', '2025-11-22 00:20:04');
COMMIT;

-- ----------------------------
-- Table structure for shipping_track
-- ----------------------------
DROP TABLE IF EXISTS `shipping_track`;
CREATE TABLE `shipping_track` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '物流轨迹ID',
  `shipping_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '物流记录ID',
  `tracking_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '轨迹时间',
  `tracking_status` varchar(64) NOT NULL DEFAULT '' COMMENT '轨迹状态',
  `tracking_description` varchar(512) NOT NULL DEFAULT '' COMMENT '轨迹描述',
  `tracking_location` varchar(255) NOT NULL DEFAULT '' COMMENT '轨迹位置',
  `operator_name` varchar(64) NOT NULL DEFAULT '' COMMENT '操作员',
  `operator_contact` varchar(128) NOT NULL DEFAULT '' COMMENT '联系方式',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  KEY `idx_shipping_id` (`shipping_id`),
  KEY `idx_tracking_at` (`tracking_at`),
  KEY `idx_shipping_at` (`shipping_id`,`tracking_at`),
  KEY `idx_tracking_status_at` (`tracking_status`,`tracking_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='物流轨迹表';

-- ----------------------------
-- Records of shipping_track
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for stock_movement
-- ----------------------------
DROP TABLE IF EXISTS `stock_movement`;
CREATE TABLE `stock_movement` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '记录ID',
  `product_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '商品ID',
  `sku_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT 'SKU ID',
  `warehouse_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '仓库ID',
  `change_type` varchar(64) NOT NULL DEFAULT '' COMMENT '变动类型(in,out,adjust,transfer,damage,expired,return)',
  `quantity` int NOT NULL DEFAULT '0' COMMENT '变动数量(正数为入库，负数为出库)',
  `before_stock` int NOT NULL DEFAULT '0' COMMENT '变动前库存',
  `after_stock` int NOT NULL DEFAULT '0' COMMENT '变动后库存',
  `reason` varchar(255) NOT NULL DEFAULT '' COMMENT '变动原因',
  `reference_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '关联ID(订单ID、补货ID等)',
  `reference_type` varchar(64) NOT NULL DEFAULT '' COMMENT '关联类型(order,replenishment,adjust等)',
  `operator_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '操作人ID',
  `remark` text NOT NULL COMMENT '备注',
  `operate_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '操作时间',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  KEY `idx_product_id` (`product_id`),
  KEY `idx_sku_id` (`sku_id`),
  KEY `idx_warehouse_id` (`warehouse_id`),
  KEY `idx_change_type` (`change_type`),
  KEY `idx_operator_id` (`operator_id`),
  KEY `idx_reference` (`reference_id`,`reference_type`),
  KEY `idx_operate_at` (`operate_at`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='库存变动记录表';

-- ----------------------------
-- Records of stock_movement
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for user
-- ----------------------------
DROP TABLE IF EXISTS `user`;
CREATE TABLE `user` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '用户ID',
  `username` varchar(64) NOT NULL DEFAULT '' COMMENT '用户名',
  `password` varchar(255) NOT NULL DEFAULT '' COMMENT '密码',
  `email` varchar(128) NOT NULL DEFAULT '' COMMENT '邮箱',
  `phone` varchar(16) NOT NULL DEFAULT '' COMMENT '手机号',
  `partner_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '合作商ID',
  `partner_user` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL DEFAULT '' COMMENT '合作商用户ID',
  `name` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL DEFAULT '' COMMENT '用户昵称',
  `avatar` varchar(255) NOT NULL DEFAULT '' COMMENT '头像',
  `age` int unsigned NOT NULL DEFAULT '0' COMMENT '用户年龄',
  `profile` json NOT NULL COMMENT '用户画像',
  `language` varchar(16) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL DEFAULT '' COMMENT '用户语言偏好(zh/en)',
  `register_ip` varchar(45) NOT NULL DEFAULT '' COMMENT '注册时IP地址',
  `register_client_timestamp` timestamp(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '注册时客户端UTC时间戳(毫秒)',
  `register_client_timezone_offset` int NOT NULL DEFAULT '0' COMMENT '注册时客户端时区偏移(分钟)',
  `last_login_ip` varchar(45) NOT NULL DEFAULT '' COMMENT '最后登录IP地址',
  `last_login_client_timestamp` timestamp(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '最后登录客户端UTC时间戳(毫秒)',
  `last_login_client_timezone_offset` int NOT NULL DEFAULT '0' COMMENT '最后登录客户端时区偏移(分钟)',
  `preferred_timezone` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL DEFAULT '' COMMENT '用户设置的偏好时区',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '用户状态:80=启用,99=禁用',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_username` (`username`),
  KEY `idx_status` (`status`),
  KEY `idx_created_at` (`created_at`),
  KEY `idx_user_preferred_timezone` (`preferred_timezone`),
  KEY `idx_user_register_ip` (`register_ip`),
  KEY `idx_user_last_login_ip` (`last_login_ip`),
  KEY `idx_user_register_timestamp` (`register_client_timestamp`),
  KEY `idx_user_last_login_timestamp` (`last_login_client_timestamp`),
  KEY `idx_status_created` (`status`,`created_at`),
  KEY `idx_email_status` (`email`,`status`),
  KEY `idx_phone_status` (`phone`,`status`),
  KEY `idx_partner_status` (`partner_id`,`status`),
  KEY `idx_login_time_status` (`last_login_client_timestamp`,`status`),
  KEY `uk_email` (`email`) USING BTREE,
  KEY `uk_phone` (`phone`) USING BTREE,
  KEY `partner_id` (`partner_id`,`partner_user`) USING BTREE,
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户表';

-- ----------------------------
-- Records of user
-- ----------------------------
BEGIN;
INSERT INTO `user` (`id`, `username`, `password`, `email`, `phone`, `partner_id`, `partner_user`, `name`, `avatar`, `age`, `profile`, `language`, `register_ip`, `register_client_timestamp`, `register_client_timezone_offset`, `last_login_ip`, `last_login_client_timestamp`, `last_login_client_timezone_offset`, `preferred_timezone`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES (1, 'admin', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'admin@example.com', '', 0, '', '', '', 0, '{}', '', '', '2025-11-22 00:20:04.631', 0, '', '2025-11-22 00:20:04.631', 0, '', 80, '2025-11-22 00:20:04', '2025-11-29 00:31:22', NULL);
COMMIT;

-- ----------------------------
-- Table structure for user_coupon
-- ----------------------------
DROP TABLE IF EXISTS `user_coupon`;
CREATE TABLE `user_coupon` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '用户优惠券ID',
  `user_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '用户ID',
  `coupon_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '优惠券ID',
  `order_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '使用的订单ID',
  `status` tinyint NOT NULL DEFAULT '0' COMMENT '状态:10=可用,20=已使用,30=已过期',
  `used_at` timestamp NULL DEFAULT NULL COMMENT '使用时间',
  `expires_at` timestamp NULL DEFAULT NULL COMMENT '过期时间',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_user_coupon` (`user_id`,`coupon_id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_coupon_id` (`coupon_id`),
  KEY `idx_order_id` (`order_id`),
  KEY `idx_status` (`status`),
  KEY `idx_expires_at` (`expires_at`),
  KEY `idx_user_status` (`user_id`,`status`),
  KEY `idx_status_expires` (`status`,`expires_at`),
  KEY `idx_order_used` (`order_id`,`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户优惠券表';

-- ----------------------------
-- Records of user_coupon
-- ----------------------------
BEGIN;
COMMIT;

-- ----------------------------
-- Table structure for user_role
-- ----------------------------
DROP TABLE IF EXISTS `user_role`;
CREATE TABLE `user_role` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `user_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '用户ID',
  `role_id` bigint unsigned NOT NULL DEFAULT '0' COMMENT '角色ID',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_user_role` (`user_id`,`role_id`),
  KEY `fk_user_role_role_id` (`role_id`)
) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户角色关联表';

-- ----------------------------
-- Records of user_role
-- ----------------------------
BEGIN;
INSERT INTO `user_role` (`id`, `user_id`, `role_id`, `created_at`) VALUES (1, 1, 1, '2025-11-22 00:20:04');
COMMIT;