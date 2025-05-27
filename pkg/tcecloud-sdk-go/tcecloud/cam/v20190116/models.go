// All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package v20190116

import (
	"encoding/json"

	tchttp "github.com/tencentyun/tcecloud-sdk-go/tcecloud/common/http"
)

type AccountDetail struct {

	// 敏感操作标识
	ActionFlag *ActionLoginFlag `json:"ActionFlag,omitempty" name:"ActionFlag"`

	// 是否允许控制台登录
	ConsoleLogin *string `json:"ConsoleLogin,omitempty" name:"ConsoleLogin"`

	// 登录保护
	LoginFlag *ActionLoginFlag `json:"LoginFlag,omitempty" name:"LoginFlag"`

	// 是否需要重置密码
	NeedResetPassword *string `json:"NeedResetPassword,omitempty" name:"NeedResetPassword"`

	// 用户密码
	Password *string `json:"Password,omitempty" name:"Password"`

	// 使用Api
	UseApi *string `json:"UseApi,omitempty" name:"UseApi"`

	// 分配到设备类型
	TokenType *int64 `json:"TokenType,omitempty" name:"TokenType"`
}

type ActionLoginFlag struct {

	// 电话
	Phone *string `json:"Phone,omitempty" name:"Phone"`

	// 软Token
	Stoken *string `json:"Stoken,omitempty" name:"Stoken"`

	// 硬Token
	Token *string `json:"Token,omitempty" name:"Token"`
}

type AddAttributeValuesRequest struct {
	*tchttp.BaseRequest

	// 属性列表
	Attributes []*AttributeInfo `json:"Attributes,omitempty" name:"Attributes" list`
}

func (r *AddAttributeValuesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *AddAttributeValuesRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AddAttributeValuesResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *AddAttributeValuesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *AddAttributeValuesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AddReceiverRequest struct {
	*tchttp.BaseRequest

	// 用户名
	Name *string `json:"Name,omitempty" name:"Name"`

	// 备注
	Remark *string `json:"Remark,omitempty" name:"Remark"`

	// 手机号
	PhoneNumber *string `json:"PhoneNumber,omitempty" name:"PhoneNumber"`

	// 国家编码
	CountryCode *string `json:"CountryCode,omitempty" name:"CountryCode"`

	// 电子邮件
	Email *string `json:"Email,omitempty" name:"Email"`

	// 是否是微信接收者
	IsReceiverWechat *int64 `json:"IsReceiverWechat,omitempty" name:"IsReceiverWechat"`

	// 身份认证类型
	IdentifyType *int64 `json:"IdentifyType,omitempty" name:"IdentifyType"`

	// 是否需要重置密码
	NeedResetPassword *int64 `json:"NeedResetPassword,omitempty" name:"NeedResetPassword"`

	// 是否是主账户
	IsReceiverOwner *int64 `json:"IsReceiverOwner,omitempty" name:"IsReceiverOwner"`
}

func (r *AddReceiverRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *AddReceiverRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AddReceiverResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// uid
		Uid *uint64 `json:"Uid,omitempty" name:"Uid"`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *AddReceiverResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *AddReceiverResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AddSubAccountRequest struct {
	*tchttp.BaseRequest

	// 用户信息
	UserInfo []*UserInfo `json:"UserInfo,omitempty" name:"UserInfo" list`

	// 语言
	Lang *string `json:"Lang,omitempty" name:"Lang"`

	// 是否在白名单
	InWhiteList *bool `json:"InWhiteList,omitempty" name:"InWhiteList"`

	// 从Api创建
	FromAPI *int64 `json:"FromAPI,omitempty" name:"FromAPI"`
}

func (r *AddSubAccountRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *AddSubAccountRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AddSubAccountResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *AddSubAccountResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *AddSubAccountResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AddUserRequest struct {
	*tchttp.BaseRequest

	// 密码
	Password *string `json:"Password,omitempty" name:"Password"`

	// 控制台登陆，是-1
	ConsoleLogin *int64 `json:"ConsoleLogin,omitempty" name:"ConsoleLogin"`

	// 是否需要重置密码
	NeedResetPassword *int64 `json:"NeedResetPassword,omitempty" name:"NeedResetPassword"`

	// 是否通过api请求，是-1
	UseApi *int64 `json:"UseApi,omitempty" name:"UseApi"`

	// 用户名
	Name *string `json:"Name,omitempty" name:"Name"`

	// 手机号
	PhoneNumber *string `json:"PhoneNumber,omitempty" name:"PhoneNumber"`

	// 邮箱
	Mail *string `json:"Mail,omitempty" name:"Mail"`

	// 手机号归属地国家编码
	CountryCode *string `json:"CountryCode,omitempty" name:"CountryCode"`
}

func (r *AddUserRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *AddUserRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AddUserResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 账户唯一id
		Uin *uint64 `json:"Uin,omitempty" name:"Uin"`

		// 用户名
		Name *string `json:"Name,omitempty" name:"Name"`

		// 密码
		Password *string `json:"Password,omitempty" name:"Password"`

		// 密钥id
		SecretId *string `json:"SecretId,omitempty" name:"SecretId"`

		// 密钥
		SecretKey *string `json:"SecretKey,omitempty" name:"SecretKey"`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *AddUserResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *AddUserResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AddUserToGroupRequest struct {
	*tchttp.BaseRequest

	// 更新类型，1-增加，2-删除
	UpdateType *int64 `json:"UpdateType,omitempty" name:"UpdateType"`

	// 待更新用户列表
	Info []*GroupMember `json:"Info,omitempty" name:"Info" list`
}

func (r *AddUserToGroupRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *AddUserToGroupRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AddUserToGroupResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *AddUserToGroupResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *AddUserToGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ApiEnNameList struct {

	// API名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitempty" name:"Name"`

	// 是否需要关联对象
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsNeedObject *string `json:"IsNeedObject,omitempty" name:"IsNeedObject"`

	// 是否可见
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsSeen *string `json:"IsSeen,omitempty" name:"IsSeen"`
}

type ApiKey struct {

	// 密钥ID
	SecretId *string `json:"SecretId,omitempty" name:"SecretId"`

	// 创建时间(时间戳)
	CreateTime *uint64 `json:"CreateTime,omitempty" name:"CreateTime"`

	// 状态(2:有效, 3:禁用)
	Status *uint64 `json:"Status,omitempty" name:"Status"`
}

type ApiKeyDetail struct {

	// 密钥ID
	SecretId *string `json:"SecretId,omitempty" name:"SecretId"`

	// 密钥Key
	SecretKey *string `json:"SecretKey,omitempty" name:"SecretKey"`

	// 创建时间(时间戳)
	CreateTime *uint64 `json:"CreateTime,omitempty" name:"CreateTime"`

	// 状态(2:有效, 3:禁用)
	Status *uint64 `json:"Status,omitempty" name:"Status"`
}

type AttachEntityOfPolicy struct {

	// 实体ID
	Id *string `json:"Id,omitempty" name:"Id"`

	// 实体名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitempty" name:"Name"`

	// 实体Uin
	// 注意：此字段可能返回 null，表示取不到有效值。
	Uin *uint64 `json:"Uin,omitempty" name:"Uin"`

	// 关联类型。1 用户关联 ； 2 用户组关联
	RelatedType *uint64 `json:"RelatedType,omitempty" name:"RelatedType"`
}

type AttachGroupPoliciesRequest struct {
	*tchttp.BaseRequest

	// 策略ID list
	PolicyId []*uint64 `json:"PolicyId,omitempty" name:"PolicyId" list`

	// 用户组ID
	GroupId *uint64 `json:"GroupId,omitempty" name:"GroupId"`
}

func (r *AttachGroupPoliciesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *AttachGroupPoliciesRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AttachGroupPoliciesResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *AttachGroupPoliciesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *AttachGroupPoliciesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AttachGroupsPolicyRequest struct {
	*tchttp.BaseRequest

	// 策略ID
	PolicyId *uint64 `json:"PolicyId,omitempty" name:"PolicyId"`

	// 用户组ID list
	GroupId []*uint64 `json:"GroupId,omitempty" name:"GroupId" list`
}

func (r *AttachGroupsPolicyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *AttachGroupsPolicyRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AttachGroupsPolicyResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *AttachGroupsPolicyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *AttachGroupsPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AttachPolicyInfo struct {

	// 策略id
	PolicyId *uint64 `json:"PolicyId,omitempty" name:"PolicyId"`

	// 策略名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	PolicyName *string `json:"PolicyName,omitempty" name:"PolicyName"`

	// 创建时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	AddTime *string `json:"AddTime,omitempty" name:"AddTime"`

	// 创建来源，1 通过控制台创建, 2 通过策略语法创建。
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateMode *uint64 `json:"CreateMode,omitempty" name:"CreateMode"`
}

type AttachRolePoliciesRequest struct {
	*tchttp.BaseRequest

	// 角色ID(与角色名称必传一项)
	RoleId *uint64 `json:"RoleId,omitempty" name:"RoleId"`

	// 角色名称(与角色ID必传一项)
	RoleName *string `json:"RoleName,omitempty" name:"RoleName"`

	// 策略ID list(与策略名 list必传一项)
	PolicyId []*uint64 `json:"PolicyId,omitempty" name:"PolicyId" list`

	// 策略名 list(与策略ID list必传一项)
	PolicyName []*string `json:"PolicyName,omitempty" name:"PolicyName" list`
}

func (r *AttachRolePoliciesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *AttachRolePoliciesRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AttachRolePoliciesResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *AttachRolePoliciesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *AttachRolePoliciesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AttachRolePolicyRequest struct {
	*tchttp.BaseRequest

	// 策略ID，入参PolicyId与PolicyName二选一
	PolicyId *uint64 `json:"PolicyId,omitempty" name:"PolicyId"`

	// 角色ID，用于指定角色，入参 AttachRoleId 与 AttachRoleName 二选一
	AttachRoleId *string `json:"AttachRoleId,omitempty" name:"AttachRoleId"`

	// 角色名称，用于指定角色，入参 AttachRoleId 与 AttachRoleName 二选一
	AttachRoleName *string `json:"AttachRoleName,omitempty" name:"AttachRoleName"`

	// 策略名，入参PolicyId与PolicyName二选一
	PolicyName *string `json:"PolicyName,omitempty" name:"PolicyName"`
}

func (r *AttachRolePolicyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *AttachRolePolicyRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AttachRolePolicyResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *AttachRolePolicyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *AttachRolePolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AttachUserPoliciesRequest struct {
	*tchttp.BaseRequest

	// 策略ID list
	PolicyId []*uint64 `json:"PolicyId,omitempty" name:"PolicyId" list`

	// 用户ID
	TargetUin *uint64 `json:"TargetUin,omitempty" name:"TargetUin"`
}

func (r *AttachUserPoliciesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *AttachUserPoliciesRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AttachUserPoliciesResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *AttachUserPoliciesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *AttachUserPoliciesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AttachUsersPolicyRequest struct {
	*tchttp.BaseRequest

	// 策略ID
	PolicyId *uint64 `json:"PolicyId,omitempty" name:"PolicyId"`

	// 用户ID list
	TargetUin []*uint64 `json:"TargetUin,omitempty" name:"TargetUin" list`
}

func (r *AttachUsersPolicyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *AttachUsersPolicyRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AttachUsersPolicyResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *AttachUsersPolicyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *AttachUsersPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AttachedPolicyOfRole struct {

	// 策略ID
	PolicyId *uint64 `json:"PolicyId,omitempty" name:"PolicyId"`

	// 策略名称
	PolicyName *string `json:"PolicyName,omitempty" name:"PolicyName"`

	// 绑定时间
	AddTime *string `json:"AddTime,omitempty" name:"AddTime"`

	// 策略类型，User表示自定义策略，QCS表示预设策略
	// 注意：此字段可能返回 null，表示取不到有效值。
	PolicyType *string `json:"PolicyType,omitempty" name:"PolicyType"`

	// 策略创建方式，1表示按产品功能或项目权限创建，其他表示按策略语法创建
	CreateMode *uint64 `json:"CreateMode,omitempty" name:"CreateMode"`
}

type AttachedStrategyInfo struct {

	// 策略ID。
	PolicyId *uint64 `json:"PolicyId,omitempty" name:"PolicyId"`

	// 策略名称。
	PolicyName *string `json:"PolicyName,omitempty" name:"PolicyName"`

	// 策略创建时间。
	// 注意：此字段可能返回 null，表示取不到有效值。
	AddTime *string `json:"AddTime,omitempty" name:"AddTime"`

	// 创建来源，1 通过控制台创建, 2 通过策略语法创建。
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateMode *uint64 `json:"CreateMode,omitempty" name:"CreateMode"`

	// 策略描述。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Description *string `json:"Description,omitempty" name:"Description"`
}

type AttachedStrategyInfoPack struct {

	// 策略数组，数组每个成员包括 policyId、policyName、addTime、type、description、 createMode 字段。其中：
	List []*AttachedStrategyInfo `json:"List,omitempty" name:"List" list`

	// 策略数
	TotalNum *uint64 `json:"TotalNum,omitempty" name:"TotalNum"`

	// 入参Type=1时表示uin，2时表示groupId
	Id *uint64 `json:"Id,omitempty" name:"Id"`
}

type AttachedUserPolicy struct {

	// 策略ID
	PolicyId *uint64 `json:"PolicyId,omitempty" name:"PolicyId"`

	// 策略名
	PolicyName *string `json:"PolicyName,omitempty" name:"PolicyName"`

	// 策略描述
	Description *string `json:"Description,omitempty" name:"Description"`

	// 创建时间
	AddTime *string `json:"AddTime,omitempty" name:"AddTime"`

	// 策略类型(1表示自定义策略，2表示预设策略)
	StrategyType *uint64 `json:"StrategyType,omitempty" name:"StrategyType"`

	// 创建模式(1表示按产品或项目权限创建的策略，其他表示策略语法创建的策略)
	CreateMode *uint64 `json:"CreateMode,omitempty" name:"CreateMode"`

	// 随组关联信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	Groups []*AttachedUserPolicyGroupInfo `json:"Groups,omitempty" name:"Groups" list`
}

type AttachedUserPolicyGroupInfo struct {

	// 分组ID
	GroupId *uint64 `json:"GroupId,omitempty" name:"GroupId"`

	// 分组名称
	GroupName *string `json:"GroupName,omitempty" name:"GroupName"`
}

type AttributeInfo struct {

	// 属性名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	AttributeName *string `json:"AttributeName,omitempty" name:"AttributeName"`

	// 属性
	// 注意：此字段可能返回 null，表示取不到有效值。
	Attribute *string `json:"Attribute,omitempty" name:"Attribute"`

	// 属性值
	// 注意：此字段可能返回 null，表示取不到有效值。
	AttributeValue *string `json:"AttributeValue,omitempty" name:"AttributeValue"`
}

type BatchOperateCamStrategyRequest struct {
	*tchttp.BaseRequest

	// 策略ID
	StrategyId []*uint64 `json:"StrategyId,omitempty" name:"StrategyId" list`

	// 操作类型：1绑定，2解绑
	ActionType *uint64 `json:"ActionType,omitempty" name:"ActionType"`

	// 子账号列表
	RelateUin []*uint64 `json:"RelateUin,omitempty" name:"RelateUin" list`

	// 语言：en，中文空
	Lang *string `json:"Lang,omitempty" name:"Lang"`
}

func (r *BatchOperateCamStrategyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *BatchOperateCamStrategyRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type BatchOperateCamStrategyResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *BatchOperateCamStrategyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *BatchOperateCamStrategyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CheckPolicyRequest struct {
	*tchttp.BaseRequest

	// 策略文档，示例：{"version":"2.0","statement":[{"action":"name/sts:AssumeRole","effect":"allow","principal":{"service":["cloudaudit.cloud.tencent.com","cls.cloud.tencent.com"]}}]}，principal用于指定角色的授权对象。获取该参数可参阅 获取角色详情（https://cloud.tencent.com/document/product/598/36221） 输出参数RoleInfo
	PolicyDocument *string `json:"PolicyDocument,omitempty" name:"PolicyDocument"`
}

func (r *CheckPolicyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CheckPolicyRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CheckPolicyResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *CheckPolicyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CheckPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CheckResourceRequest struct {
	*tchttp.BaseRequest

	// Arn资源描述符
	Arn *string `json:"Arn,omitempty" name:"Arn"`
}

func (r *CheckResourceRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CheckResourceRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CheckResourceResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 是否正确，正确：1，不正确：0
		Right *int64 `json:"Right,omitempty" name:"Right"`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *CheckResourceResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CheckResourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CheckUserPolicyAttachmentRequest struct {
	*tchttp.BaseRequest

	// 子账号uin
	TargetUin *uint64 `json:"TargetUin,omitempty" name:"TargetUin"`

	// 策略id
	PolicyId *uint64 `json:"PolicyId,omitempty" name:"PolicyId"`
}

func (r *CheckUserPolicyAttachmentRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CheckUserPolicyAttachmentRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CheckUserPolicyAttachmentResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 0表示未关联，1表示关联
		ExistAttachment *uint64 `json:"ExistAttachment,omitempty" name:"ExistAttachment"`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *CheckUserPolicyAttachmentResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CheckUserPolicyAttachmentResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CopyUserPolicyRequest struct {
	*tchttp.BaseRequest

	// 来源子账号uin
	FromUin *uint64 `json:"FromUin,omitempty" name:"FromUin"`

	// 目标子账号uin
	ToUin []*uint64 `json:"ToUin,omitempty" name:"ToUin" list`
}

func (r *CopyUserPolicyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CopyUserPolicyRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CopyUserPolicyResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *CopyUserPolicyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CopyUserPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateApiKeyRequest struct {
	*tchttp.BaseRequest

	// 用户Uin
	ApiUin *uint64 `json:"ApiUin,omitempty" name:"ApiUin"`
}

func (r *CreateApiKeyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreateApiKeyRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateApiKeyResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 持久密钥
		IdKeys []*ApiKey `json:"IdKeys,omitempty" name:"IdKeys" list`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *CreateApiKeyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreateApiKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateCollApiKeyRequest struct {
	*tchttp.BaseRequest
}

func (r *CreateCollApiKeyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreateCollApiKeyRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateCollApiKeyResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 持久密钥
		IdKeys []*ApiKey `json:"IdKeys,omitempty" name:"IdKeys" list`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *CreateCollApiKeyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreateCollApiKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateGroupRequest struct {
	*tchttp.BaseRequest

	// 待更新的组id，-1表示创建一个新的用户组
	GroupId *int64 `json:"GroupId,omitempty" name:"GroupId"`

	// 用户组名称
	GroupName *string `json:"GroupName,omitempty" name:"GroupName"`

	// 备注
	Remark *string `json:"Remark,omitempty" name:"Remark"`

	// 消息接收渠道 0:无 1: 短信 2：邮件 3：短信+邮件
	Channel *int64 `json:"Channel,omitempty" name:"Channel"`
}

func (r *CreateGroupRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreateGroupRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateGroupResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 用户组id，创建新组的时候返回
		GroupId *int64 `json:"GroupId,omitempty" name:"GroupId"`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *CreateGroupResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreateGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreatePolicyRequest struct {
	*tchttp.BaseRequest

	// 策略名
	PolicyName *string `json:"PolicyName,omitempty" name:"PolicyName"`

	// 策略文档，示例：{"version":"2.0","statement":[{"action":"name/sts:AssumeRole","effect":"allow","principal":{"service":["cloudaudit.cloud.tencent.com","cls.cloud.tencent.com"]}}]}，principal用于指定角色的授权对象。获取该参数可参阅 获取角色详情（https://cloud.tencent.com/document/product/598/36221） 输出参数RoleInfo
	PolicyDocument *string `json:"PolicyDocument,omitempty" name:"PolicyDocument"`

	// 策略描述
	Description *string `json:"Description,omitempty" name:"Description"`

	// 创建模式
	CreateMode *uint64 `json:"CreateMode,omitempty" name:"CreateMode"`
}

func (r *CreatePolicyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreatePolicyRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreatePolicyResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *CreatePolicyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreatePolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateRoleRequest struct {
	*tchttp.BaseRequest

	// 角色名称
	RoleName *string `json:"RoleName,omitempty" name:"RoleName"`

	// 策略文档，示例：{"version":"2.0","statement":[{"action":"name/sts:AssumeRole","effect":"allow","principal":{"service":["cloudaudit.cloud.tencent.com","cls.cloud.tencent.com"]}}]}，principal用于指定角色的授权对象。获取该参数可参阅 获取角色详情（https://cloud.tencent.com/document/product/598/36221） 输出参数RoleInfo
	PolicyDocument *string `json:"PolicyDocument,omitempty" name:"PolicyDocument"`

	// 角色描述
	Description *string `json:"Description,omitempty" name:"Description"`

	// 是否允许登录 1 为允许 0 为不允许
	ConsoleLogin *uint64 `json:"ConsoleLogin,omitempty" name:"ConsoleLogin"`

	// 申请角色临时密钥的最长有效期限制(范围：0~43200)
	SessionDuration *uint64 `json:"SessionDuration,omitempty" name:"SessionDuration"`

	// 角色类型(system|user)
	RoleType *string `json:"RoleType,omitempty" name:"RoleType"`
}

func (r *CreateRoleRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreateRoleRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateRoleResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 角色ID
		RoleId *string `json:"RoleId,omitempty" name:"RoleId"`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *CreateRoleResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *CreateRoleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteApiKeyRequest struct {
	*tchttp.BaseRequest

	// 密钥所属用户Uin
	ApiUin *uint64 `json:"ApiUin,omitempty" name:"ApiUin"`

	// 密钥Id
	ApiSecretId *string `json:"ApiSecretId,omitempty" name:"ApiSecretId"`
}

func (r *DeleteApiKeyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteApiKeyRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteApiKeyResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *DeleteApiKeyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteApiKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteCollApiKeyRequest struct {
	*tchttp.BaseRequest

	// 持久密钥Id
	ApiSecretId *string `json:"ApiSecretId,omitempty" name:"ApiSecretId"`
}

func (r *DeleteCollApiKeyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteCollApiKeyRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteCollApiKeyResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *DeleteCollApiKeyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteCollApiKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteGroupListRequest struct {
	*tchttp.BaseRequest

	// 用户组id
	GroupId *uint64 `json:"GroupId,omitempty" name:"GroupId"`
}

func (r *DeleteGroupListRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteGroupListRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteGroupListResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *DeleteGroupListResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteGroupListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteGroupRequest struct {
	*tchttp.BaseRequest

	// 用户组id
	GroupId *int64 `json:"GroupId,omitempty" name:"GroupId"`
}

func (r *DeleteGroupRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteGroupRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteGroupResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *DeleteGroupResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeletePolicyRequest struct {
	*tchttp.BaseRequest

	// 数组，数组成员是策略 id，支持批量删除策略
	PolicyId []*uint64 `json:"PolicyId,omitempty" name:"PolicyId" list`
}

func (r *DeletePolicyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeletePolicyRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeletePolicyResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *DeletePolicyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeletePolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteRoleRequest struct {
	*tchttp.BaseRequest

	// 角色ID，用于指定角色，入参 RoleId 与 RoleName 二选一
	RoleId *string `json:"RoleId,omitempty" name:"RoleId"`

	// 角色名称，用于指定角色，入参 RoleId 与 RoleName 二选一
	RoleName *string `json:"RoleName,omitempty" name:"RoleName"`
}

func (r *DeleteRoleRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteRoleRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteRoleResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *DeleteRoleResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteRoleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteSubAccountRequest struct {
	*tchttp.BaseRequest

	// 用户信息
	UserInfo []*GroupUidUinInfo `json:"UserInfo,omitempty" name:"UserInfo" list`

	// 语言
	Lang *string `json:"Lang,omitempty" name:"Lang"`

	// Api调用
	FromAPI *uint64 `json:"FromAPI,omitempty" name:"FromAPI"`
}

func (r *DeleteSubAccountRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteSubAccountRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteSubAccountResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *DeleteSubAccountResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DeleteSubAccountResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeAttachedEntityPoliciesRequest struct {
	*tchttp.BaseRequest

	// 查询类型(1:用户，2:用户组)
	Type *uint64 `json:"Type,omitempty" name:"Type"`

	// 每页数量，默认值是 20，必须大于 0 且小于或等于 200
	Rp *uint64 `json:"Rp,omitempty" name:"Rp"`

	// 页码，默认值是 1，从 1开始，不能大于 200
	Page *uint64 `json:"Page,omitempty" name:"Page"`

	// 目标用户ID (当Type=1时必传)
	TargetUin []*uint64 `json:"TargetUin,omitempty" name:"TargetUin" list`

	// 用户组ID (当Type=2时必传)
	GroupId []*uint64 `json:"GroupId,omitempty" name:"GroupId" list`
}

func (r *DescribeAttachedEntityPoliciesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeAttachedEntityPoliciesRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeAttachedEntityPoliciesResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 策略分组列表
		List []*AttachedStrategyInfoPack `json:"List,omitempty" name:"List" list`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *DescribeAttachedEntityPoliciesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeAttachedEntityPoliciesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeCamServiceAndPermRequest struct {
	*tchttp.BaseRequest
}

func (r *DescribeCamServiceAndPermRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeCamServiceAndPermRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeCamServiceAndPermResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 业务信息列表
		List []*ServiceAndPerm `json:"List,omitempty" name:"List" list`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *DescribeCamServiceAndPermResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeCamServiceAndPermResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeGroupsRequest struct {
	*tchttp.BaseRequest

	// 用户组列表，列表长度小于等于10
	GroupId []*uint64 `json:"GroupId,omitempty" name:"GroupId" list`

	// 分页偏移量，缺省为0
	Offset *uint64 `json:"Offset,omitempty" name:"Offset"`

	// 分页条数，缺省为10
	Limit *uint64 `json:"Limit,omitempty" name:"Limit"`

	// 用户组类型，0-自定义用户组，1-预设用户组
	GroupType *int64 `json:"GroupType,omitempty" name:"GroupType"`
}

func (r *DescribeGroupsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeGroupsRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeGroupsResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 用户组信息
		GroupInfo []*GroupInfo `json:"GroupInfo,omitempty" name:"GroupInfo" list`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *DescribeGroupsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeRoleListRequest struct {
	*tchttp.BaseRequest

	// 页码，从1开始
	Page *uint64 `json:"Page,omitempty" name:"Page"`

	// 每页行数，不能大于200
	Rp *uint64 `json:"Rp,omitempty" name:"Rp"`

	// 按角色的服务账号载体过滤
	Service *string `json:"Service,omitempty" name:"Service"`

	// 按角色名或角色描述过滤
	Keyword []*string `json:"Keyword,omitempty" name:"Keyword" list`
}

func (r *DescribeRoleListRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeRoleListRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeRoleListResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 角色详情列表。
		List []*RoleInfo `json:"List,omitempty" name:"List" list`

		// 角色总数
		TotalNum *uint64 `json:"TotalNum,omitempty" name:"TotalNum"`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *DescribeRoleListResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeRoleListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeSubAccountContactsRequest struct {
	*tchttp.BaseRequest

	// 分页偏移量
	Offset *uint64 `json:"Offset,omitempty" name:"Offset"`

	// 分页限制数目
	Limit *uint64 `json:"Limit,omitempty" name:"Limit"`
}

func (r *DescribeSubAccountContactsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeSubAccountContactsRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeSubAccountContactsResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 联系方式列表。
		Contacts []*Receiver `json:"Contacts,omitempty" name:"Contacts" list`

		// 总数量。
		TotalCount *int64 `json:"TotalCount,omitempty" name:"TotalCount"`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *DescribeSubAccountContactsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeSubAccountContactsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeSubReceiverRequest struct {
	*tchttp.BaseRequest
}

func (r *DescribeSubReceiverRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeSubReceiverRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeSubReceiverResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// uid
		Uid *uint64 `json:"Uid,omitempty" name:"Uid"`

		// uin
		Uin *uint64 `json:"Uin,omitempty" name:"Uin"`

		// 主账号uin
		OwnerUin *uint64 `json:"OwnerUin,omitempty" name:"OwnerUin"`

		// 名字
		Name *string `json:"Name,omitempty" name:"Name"`

		// 手机号码
		PhoneNum *string `json:"PhoneNum,omitempty" name:"PhoneNum"`

		// 手机号码是否验证 0：未验证  1：验证
		PhoneFlag *int64 `json:"PhoneFlag,omitempty" name:"PhoneFlag"`

		// 邮箱
		Email *string `json:"Email,omitempty" name:"Email"`

		// 邮箱是否验证 0：未验证  1：验证
		EmailFlag *int64 `json:"EmailFlag,omitempty" name:"EmailFlag"`

		// 国家代码
		CountryCode *string `json:"CountryCode,omitempty" name:"CountryCode"`

		// 能否登录
		CanLogin *int64 `json:"CanLogin,omitempty" name:"CanLogin"`

		// 控制台登录
		ConsoleLogin *int64 `json:"ConsoleLogin,omitempty" name:"ConsoleLogin"`

		// 账号类型
		SystemType *string `json:"SystemType,omitempty" name:"SystemType"`

		// 微信通知状态
		WxzsStatus *int64 `json:"WxzsStatus,omitempty" name:"WxzsStatus"`

		// 是否需要重置密码
		NeedResetPassword *int64 `json:"NeedResetPassword,omitempty" name:"NeedResetPassword"`

		// 用户属性
		ExtAttr []*ExtAttr `json:"ExtAttr,omitempty" name:"ExtAttr" list`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *DescribeSubReceiverResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DescribeSubReceiverResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DetachGroupPoliciesRequest struct {
	*tchttp.BaseRequest

	// 用户组ID
	GroupId *uint64 `json:"GroupId,omitempty" name:"GroupId"`

	// 策略ID list
	PolicyId []*uint64 `json:"PolicyId,omitempty" name:"PolicyId" list`
}

func (r *DetachGroupPoliciesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DetachGroupPoliciesRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DetachGroupPoliciesResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *DetachGroupPoliciesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DetachGroupPoliciesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DetachGroupsPolicyRequest struct {
	*tchttp.BaseRequest

	// 用户组ID list
	GroupId []*uint64 `json:"GroupId,omitempty" name:"GroupId" list`

	// 策略ID
	PolicyId *uint64 `json:"PolicyId,omitempty" name:"PolicyId"`
}

func (r *DetachGroupsPolicyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DetachGroupsPolicyRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DetachGroupsPolicyResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *DetachGroupsPolicyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DetachGroupsPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DetachRolePoliciesRequest struct {
	*tchttp.BaseRequest

	// 角色ID(与角色名称必填一个)
	RoleId *uint64 `json:"RoleId,omitempty" name:"RoleId"`

	// 角色名称(与角色ID必填一个)
	RoleName *string `json:"RoleName,omitempty" name:"RoleName"`

	// 策略ID list(与策略名 list必填一个)
	PolicyId []*uint64 `json:"PolicyId,omitempty" name:"PolicyId" list`

	// 策略名 list(与策略ID list必填一个)
	PolicyName []*string `json:"PolicyName,omitempty" name:"PolicyName" list`
}

func (r *DetachRolePoliciesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DetachRolePoliciesRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DetachRolePoliciesResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *DetachRolePoliciesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DetachRolePoliciesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DetachUserPoliciesRequest struct {
	*tchttp.BaseRequest

	// 策略ID list
	PolicyId []*uint64 `json:"PolicyId,omitempty" name:"PolicyId" list`

	// 目标用户ID
	TargetUin *uint64 `json:"TargetUin,omitempty" name:"TargetUin"`
}

func (r *DetachUserPoliciesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DetachUserPoliciesRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DetachUserPoliciesResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *DetachUserPoliciesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DetachUserPoliciesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DetachUsersPolicyRequest struct {
	*tchttp.BaseRequest

	// 目标用户ID list
	TargetUin []*uint64 `json:"TargetUin,omitempty" name:"TargetUin" list`

	// 策略ID
	PolicyId *uint64 `json:"PolicyId,omitempty" name:"PolicyId"`
}

func (r *DetachUsersPolicyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DetachUsersPolicyRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DetachUsersPolicyResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *DetachUsersPolicyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DetachUsersPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DisableApiKeyRequest struct {
	*tchttp.BaseRequest

	// 密钥所属用户Uin
	ApiUin *uint64 `json:"ApiUin,omitempty" name:"ApiUin"`

	// 密钥Id
	ApiSecretId *string `json:"ApiSecretId,omitempty" name:"ApiSecretId"`
}

func (r *DisableApiKeyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DisableApiKeyRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DisableApiKeyResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *DisableApiKeyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DisableApiKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DisableCollApiKeyRequest struct {
	*tchttp.BaseRequest

	// 密钥Id
	ApiSecretId *string `json:"ApiSecretId,omitempty" name:"ApiSecretId"`
}

func (r *DisableCollApiKeyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DisableCollApiKeyRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DisableCollApiKeyResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *DisableCollApiKeyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *DisableCollApiKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type EnableApiKeyRequest struct {
	*tchttp.BaseRequest

	// 密钥所属用户Uin
	ApiUin *uint64 `json:"ApiUin,omitempty" name:"ApiUin"`

	// 密钥Id
	ApiSecretId *string `json:"ApiSecretId,omitempty" name:"ApiSecretId"`
}

func (r *EnableApiKeyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *EnableApiKeyRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type EnableApiKeyResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *EnableApiKeyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *EnableApiKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type EnableCollApiKeyRequest struct {
	*tchttp.BaseRequest

	// 持久密钥Id
	ApiSecretId *string `json:"ApiSecretId,omitempty" name:"ApiSecretId"`
}

func (r *EnableCollApiKeyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *EnableCollApiKeyRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type EnableCollApiKeyResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *EnableCollApiKeyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *EnableCollApiKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ExtAttr struct {

	// 需要重置mfa的token
	NeedResetToken *int64 `json:"NeedResetToken,omitempty" name:"NeedResetToken"`

	// 需要重置mfa的stoken
	NeedResetStoken *int64 `json:"NeedResetStoken,omitempty" name:"NeedResetStoken"`
}

type Filter struct {

	// 过滤条件组合
	Keywords []*FilterItem `json:"Keywords,omitempty" name:"Keywords" list`

	// 操作符
	Operator *string `json:"Operator,omitempty" name:"Operator"`
}

type FilterItem struct {

	// 操作符
	Operator *string `json:"Operator,omitempty" name:"Operator"`

	// 属性
	Attr *string `json:"Attr,omitempty" name:"Attr"`

	// 匹配值
	Value *string `json:"Value,omitempty" name:"Value"`
}

type GetApiKeyRequest struct {
	*tchttp.BaseRequest

	// 用户Uin
	ApiUin *uint64 `json:"ApiUin,omitempty" name:"ApiUin"`

	// 密钥Id
	ApiSecretId *string `json:"ApiSecretId,omitempty" name:"ApiSecretId"`
}

func (r *GetApiKeyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetApiKeyRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetApiKeyResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// API密钥数据列表
		IdKeys []*ApiKeyDetail `json:"IdKeys,omitempty" name:"IdKeys" list`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *GetApiKeyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetApiKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetGroupListRequest struct {
	*tchttp.BaseRequest

	// 每页行数
	Rp *int64 `json:"Rp,omitempty" name:"Rp"`

	// 分页数
	Page *int64 `json:"Page,omitempty" name:"Page"`
}

func (r *GetGroupListRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetGroupListRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetGroupListResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 一共有多少行数据
		TotalNum *int64 `json:"TotalNum,omitempty" name:"TotalNum"`

		// 组信息列表
		GroupInfo []*GroupInfo `json:"GroupInfo,omitempty" name:"GroupInfo" list`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *GetGroupListResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetGroupListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetGroupsSubAccountRequest struct {
	*tchttp.BaseRequest

	// 用户组id
	GroupId *string `json:"GroupId,omitempty" name:"GroupId"`

	// 单页数量
	Rp *string `json:"Rp,omitempty" name:"Rp"`

	// 分页数
	Page *string `json:"Page,omitempty" name:"Page"`
}

func (r *GetGroupsSubAccountRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetGroupsSubAccountRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetGroupsSubAccountResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 用户数量
		TotalNum *int64 `json:"TotalNum,omitempty" name:"TotalNum"`

		// 用户信息列表
		UserInfo []*GroupUserInfo `json:"UserInfo,omitempty" name:"UserInfo" list`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *GetGroupsSubAccountResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetGroupsSubAccountResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetLoginDurationRequest struct {
	*tchttp.BaseRequest
}

func (r *GetLoginDurationRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetLoginDurationRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetLoginDurationResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 登陆态持续时间，单位秒
		Duration *int64 `json:"Duration,omitempty" name:"Duration"`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *GetLoginDurationResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetLoginDurationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetLoginRulesRequest struct {
	*tchttp.BaseRequest
}

func (r *GetLoginRulesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetLoginRulesRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetLoginRulesResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 登陆h会话持续时间，单位秒
		SessionDuration *int64 `json:"SessionDuration,omitempty" name:"SessionDuration"`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *GetLoginRulesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetLoginRulesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetPasswordRulesRequest struct {
	*tchttp.BaseRequest
}

func (r *GetPasswordRulesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetPasswordRulesRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetPasswordRulesResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 密码规则列表
		Rules *PasswordRules `json:"Rules,omitempty" name:"Rules"`

		// 更新时间
		UpdateTime *string `json:"UpdateTime,omitempty" name:"UpdateTime"`

		// 更新用户
		Modifier *string `json:"Modifier,omitempty" name:"Modifier"`

		// 黑名单字符串列表json string
		BlackList *string `json:"BlackList,omitempty" name:"BlackList"`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *GetPasswordRulesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetPasswordRulesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetPolicyRequest struct {
	*tchttp.BaseRequest

	// 策略Id
	PolicyId *uint64 `json:"PolicyId,omitempty" name:"PolicyId"`
}

func (r *GetPolicyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetPolicyRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetPolicyResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 策略名
		PolicyName *string `json:"PolicyName,omitempty" name:"PolicyName"`

		// 策略描述
		Description *string `json:"Description,omitempty" name:"Description"`

		// 1 表示自定义策略，2 表示预设策略
		Type *uint64 `json:"Type,omitempty" name:"Type"`

		// 创建时间
		AddTime *string `json:"AddTime,omitempty" name:"AddTime"`

		// 最近更新时间
		UpdateTime *string `json:"UpdateTime,omitempty" name:"UpdateTime"`

		// 策略文档
		PolicyDocument *string `json:"PolicyDocument,omitempty" name:"PolicyDocument"`

		// 备注
		PresetAlias *string `json:"PresetAlias,omitempty" name:"PresetAlias"`

		// 是否服务相关策略
		IsServiceLinkedRolePolicy *uint64 `json:"IsServiceLinkedRolePolicy,omitempty" name:"IsServiceLinkedRolePolicy"`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *GetPolicyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetPrincipalServiceRequest struct {
	*tchttp.BaseRequest

	// 类型（0：不隐藏；1：隐藏；缺省：所有）
	Shield *uint64 `json:"Shield,omitempty" name:"Shield"`
}

func (r *GetPrincipalServiceRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetPrincipalServiceRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetPrincipalServiceResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 账号列表
		PrinciPalService []*PrinciPalService `json:"PrinciPalService,omitempty" name:"PrinciPalService" list`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *GetPrincipalServiceResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetPrincipalServiceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetRoleRequest struct {
	*tchttp.BaseRequest

	// 角色 ID，用于指定角色，入参 RoleId 与 RoleName 二选一
	RoleId *string `json:"RoleId,omitempty" name:"RoleId"`

	// 角色名，用于指定角色，入参 RoleId 与 RoleName 二选一
	RoleName *string `json:"RoleName,omitempty" name:"RoleName"`
}

func (r *GetRoleRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetRoleRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetRoleResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 角色详情
		RoleInfo *RoleInfo `json:"RoleInfo,omitempty" name:"RoleInfo"`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *GetRoleResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetRoleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetServiceApiListRequest struct {
	*tchttp.BaseRequest

	// 是否返回api
	IsReturnApi *uint64 `json:"IsReturnApi,omitempty" name:"IsReturnApi"`
}

func (r *GetServiceApiListRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetServiceApiListRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetServiceApiListResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 服务以及API列表信息
		List []*ServiceApiInfo `json:"List,omitempty" name:"List" list`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *GetServiceApiListResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetServiceApiListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetServiceListRequest struct {
	*tchttp.BaseRequest

	// 服务名
	ServiceType *string `json:"ServiceType,omitempty" name:"ServiceType"`

	// 排序字段 默认updateTime
	Order *string `json:"Order,omitempty" name:"Order"`

	// 排序字段desc/asc 默认desc
	Sort *string `json:"Sort,omitempty" name:"Sort"`

	// 类型，api 或 menu
	Type *string `json:"Type,omitempty" name:"Type"`
}

func (r *GetServiceListRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetServiceListRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetServiceListResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *GetServiceListResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetServiceListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetServicePermListRequest struct {
	*tchttp.BaseRequest

	// 业务标识 如：cvm
	ServiceType *string `json:"ServiceType,omitempty" name:"ServiceType"`

	// 接口名
	InterfaceEnName *string `json:"InterfaceEnName,omitempty" name:"InterfaceEnName"`

	// 排序字段 默认updateTime
	Order *string `json:"Order,omitempty" name:"Order"`

	// 排序字段desc/asc  默认desc
	Sort *string `json:"Sort,omitempty" name:"Sort"`

	// 类型，api 或 menu
	Type *string `json:"Type,omitempty" name:"Type"`
}

func (r *GetServicePermListRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetServicePermListRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetServicePermListResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *GetServicePermListResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetServicePermListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetServiceRoleInfoRequest struct {
	*tchttp.BaseRequest

	// 角色名
	RoleName *string `json:"RoleName,omitempty" name:"RoleName"`

	// 策略名列表
	PolicyName []*string `json:"PolicyName,omitempty" name:"PolicyName" list`
}

func (r *GetServiceRoleInfoRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetServiceRoleInfoRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetServiceRoleInfoResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 角色名
		RoleName *string `json:"RoleName,omitempty" name:"RoleName"`

		// 业务类型
		ServiceType *string `json:"ServiceType,omitempty" name:"ServiceType"`

		// 英文业务类型
		ServiceTypeEn *string `json:"ServiceTypeEn,omitempty" name:"ServiceTypeEn"`

		// 角色描述
		RoleDesc *string `json:"RoleDesc,omitempty" name:"RoleDesc"`

		// 角色英文描述
		RoleDescEn *string `json:"RoleDescEn,omitempty" name:"RoleDescEn"`

		// 预设策略名
		PolicyName *string `json:"PolicyName,omitempty" name:"PolicyName"`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *GetServiceRoleInfoResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetServiceRoleInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetSubsGroupRequest struct {
	*tchttp.BaseRequest

	// 接收者用户id
	Uid *uint64 `json:"Uid,omitempty" name:"Uid"`

	// 单页数量
	Rp *int64 `json:"Rp,omitempty" name:"Rp"`

	// 分页数
	Page *int64 `json:"Page,omitempty" name:"Page"`
}

func (r *GetSubsGroupRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetSubsGroupRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetSubsGroupResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 总体数量
		TotalNum *string `json:"TotalNum,omitempty" name:"TotalNum"`

		// 用户信息列表
		GroupInfo []*GroupInfo `json:"GroupInfo,omitempty" name:"GroupInfo" list`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *GetSubsGroupResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetSubsGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetUserGroupListRequest struct {
	*tchttp.BaseRequest
}

func (r *GetUserGroupListRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetUserGroupListRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GetUserGroupListResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 返回数据
		GroupInfo []*UserGroup `json:"GroupInfo,omitempty" name:"GroupInfo" list`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *GetUserGroupListResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *GetUserGroupListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type GroupInfo struct {

	// 组id
	GroupId *uint64 `json:"GroupId,omitempty" name:"GroupId"`

	// 组名称
	GroupName *string `json:"GroupName,omitempty" name:"GroupName"`

	// 息接收渠道 0:无 1: 短信 2：邮件 3：短信+邮件
	// 注意：此字段可能返回 null，表示取不到有效值。
	Channel *int64 `json:"Channel,omitempty" name:"Channel"`

	// 备注
	// 注意：此字段可能返回 null，表示取不到有效值。
	Remark *string `json:"Remark,omitempty" name:"Remark"`

	// 创建时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitempty" name:"CreateTime"`
}

type GroupMember struct {

	// 用户id
	Uid *string `json:"Uid,omitempty" name:"Uid"`

	// 组id
	GroupId *string `json:"GroupId,omitempty" name:"GroupId"`
}

type GroupMeta struct {

	// 用户组id
	// 注意：此字段可能返回 null，表示取不到有效值。
	GroupId *int64 `json:"GroupId,omitempty" name:"GroupId"`

	// 用户组名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	GroupName *string `json:"GroupName,omitempty" name:"GroupName"`
}

type GroupUidUinInfo struct {

	// 子用户Uid
	Uid *uint64 `json:"Uid,omitempty" name:"Uid"`

	// 子用户Uin
	Uin *uint64 `json:"Uin,omitempty" name:"Uin"`

	// 用户组ID 如果没有任何组传递-1,传入指定组id表示将用户从组删除
	GroupId *int64 `json:"GroupId,omitempty" name:"GroupId"`
}

type GroupUserInfo struct {

	// 接收者用户id
	// 注意：此字段可能返回 null，表示取不到有效值。
	Uid *uint64 `json:"Uid,omitempty" name:"Uid"`

	// 账户唯一id
	// 注意：此字段可能返回 null，表示取不到有效值。
	Uin *uint64 `json:"Uin,omitempty" name:"Uin"`

	// 用户名
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitempty" name:"Name"`

	// 手机号
	// 注意：此字段可能返回 null，表示取不到有效值。
	PhoneNum *string `json:"PhoneNum,omitempty" name:"PhoneNum"`

	// 国家编码
	// 注意：此字段可能返回 null，表示取不到有效值。
	CountryCode *string `json:"CountryCode,omitempty" name:"CountryCode"`

	// 手机号标识
	// 注意：此字段可能返回 null，表示取不到有效值。
	PhoneFlag *string `json:"PhoneFlag,omitempty" name:"PhoneFlag"`

	// 邮箱
	// 注意：此字段可能返回 null，表示取不到有效值。
	Email *string `json:"Email,omitempty" name:"Email"`

	// 邮箱标识
	// 注意：此字段可能返回 null，表示取不到有效值。
	EmailFlag *string `json:"EmailFlag,omitempty" name:"EmailFlag"`

	// 用户类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	UserType *int64 `json:"UserType,omitempty" name:"UserType"`

	// 创建时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitempty" name:"CreateTime"`

	// 是否是主账户
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsReceiverOwner *string `json:"IsReceiverOwner,omitempty" name:"IsReceiverOwner"`

	// 账户类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	SystemType *string `json:"SystemType,omitempty" name:"SystemType"`
}

type ListAttachedGroupPoliciesRequest struct {
	*tchttp.BaseRequest

	// 用户组ID
	TargetGroupId *uint64 `json:"TargetGroupId,omitempty" name:"TargetGroupId"`

	// 页码，默认值是 1，从 1 开始
	Page *uint64 `json:"Page,omitempty" name:"Page"`

	// 每页大小，默认值是 20
	Rp *uint64 `json:"Rp,omitempty" name:"Rp"`
}

func (r *ListAttachedGroupPoliciesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ListAttachedGroupPoliciesRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListAttachedGroupPoliciesResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 策略总数
		TotalNum *uint64 `json:"TotalNum,omitempty" name:"TotalNum"`

		// 策略列表
		List []*AttachPolicyInfo `json:"List,omitempty" name:"List" list`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *ListAttachedGroupPoliciesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ListAttachedGroupPoliciesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListAttachedRolePoliciesRequest struct {
	*tchttp.BaseRequest

	// 页码，从 1 开始
	Page *uint64 `json:"Page,omitempty" name:"Page"`

	// 每页行数，不能大于200
	Rp *uint64 `json:"Rp,omitempty" name:"Rp"`

	// 角色 ID。用于指定角色，入参 RoleId 与 RoleName 二选一
	RoleId *string `json:"RoleId,omitempty" name:"RoleId"`

	// 角色名。用于指定角色，入参 RoleId 与 RoleName 二选一
	RoleName *string `json:"RoleName,omitempty" name:"RoleName"`

	// 按策略类型过滤，User表示仅查询自定义策略，QCS表示仅查询预设策略
	PolicyType *string `json:"PolicyType,omitempty" name:"PolicyType"`
}

func (r *ListAttachedRolePoliciesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ListAttachedRolePoliciesRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListAttachedRolePoliciesResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 角色关联的策略列表
		List []*AttachedPolicyOfRole `json:"List,omitempty" name:"List" list`

		// 角色关联的策略总数
		TotalNum *uint64 `json:"TotalNum,omitempty" name:"TotalNum"`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *ListAttachedRolePoliciesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ListAttachedRolePoliciesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListAttachedUserAllPoliciesRequest struct {
	*tchttp.BaseRequest

	// 目标用户ID
	TargetUin *uint64 `json:"TargetUin,omitempty" name:"TargetUin"`

	// 0:返回直接关联和随组关联策略，1:只返回直接关联策略，2:只返回随组关联策略
	AttachType *uint64 `json:"AttachType,omitempty" name:"AttachType"`

	// 每页数量，默认值是 20，必须大于 0 且小于或等于 200
	Rp *uint64 `json:"Rp,omitempty" name:"Rp"`

	// 页码，默认值是 1，从 1开始，不能大于 200
	Page *uint64 `json:"Page,omitempty" name:"Page"`

	// 策略类型
	StrategyType *uint64 `json:"StrategyType,omitempty" name:"StrategyType"`
}

func (r *ListAttachedUserAllPoliciesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ListAttachedUserAllPoliciesRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListAttachedUserAllPoliciesResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 策略列表数据
		PolicyList []*AttachedUserPolicy `json:"PolicyList,omitempty" name:"PolicyList" list`

		// 策略总数
		TotalNum *uint64 `json:"TotalNum,omitempty" name:"TotalNum"`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *ListAttachedUserAllPoliciesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ListAttachedUserAllPoliciesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListEntitiesForPolicyRequest struct {
	*tchttp.BaseRequest

	// 策略 id
	PolicyId *uint64 `json:"PolicyId,omitempty" name:"PolicyId"`

	// 页码，默认值是 1，从 1 开始
	Page *uint64 `json:"Page,omitempty" name:"Page"`

	// 每页大小，默认值是 20
	Rp *uint64 `json:"Rp,omitempty" name:"Rp"`

	// 可取值 'All'、'User'、'Group' 和 'Role'，'All' 表示获取所有实体类型，'User' 表示只获取子账号，'Group' 表示只获取用户组，'Role' 表示只获取角色，默认取 'All'
	EntityFilter *string `json:"EntityFilter,omitempty" name:"EntityFilter"`
}

func (r *ListEntitiesForPolicyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ListEntitiesForPolicyRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListEntitiesForPolicyResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 实体总数
		TotalNum *uint64 `json:"TotalNum,omitempty" name:"TotalNum"`

		// 实体列表
		List []*AttachEntityOfPolicy `json:"List,omitempty" name:"List" list`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *ListEntitiesForPolicyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ListEntitiesForPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListGroupsRequest struct {
	*tchttp.BaseRequest

	// 页码。默认为1。
	Page *uint64 `json:"Page,omitempty" name:"Page"`

	// 每页数量。默认为20。
	Rp *uint64 `json:"Rp,omitempty" name:"Rp"`

	// 按用户组名称匹配。
	Keyword *string `json:"Keyword,omitempty" name:"Keyword"`

	// 用户组类型，0-自定义用户组，1-预设用户组
	GroupType *int64 `json:"GroupType,omitempty" name:"GroupType"`

	// 过滤remark
	FilterRemark *bool `json:"FilterRemark,omitempty" name:"FilterRemark"`
}

func (r *ListGroupsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ListGroupsRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListGroupsResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 用户组总数。
		TotalNum *uint64 `json:"TotalNum,omitempty" name:"TotalNum"`

		// 用户组数组信息。
		GroupInfo []*GroupInfo `json:"GroupInfo,omitempty" name:"GroupInfo" list`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *ListGroupsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ListGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListPoliciesRequest struct {
	*tchttp.BaseRequest

	// 每页数量，默认值是 20，必须大于 0 且小于或等于 200
	Rp *uint64 `json:"Rp,omitempty" name:"Rp"`

	// 页码，默认值是 1，从 1开始，不能大于 200
	Page *uint64 `json:"Page,omitempty" name:"Page"`

	// 可取值 'All'、'QCS' 和 'Local'，'All' 获取所有策略，'QCS' 只获取预设策略，'Local' 只获取自定义策略，默认取 'All'
	Scope *string `json:"Scope,omitempty" name:"Scope"`

	// 按策略名匹配
	Keyword *string `json:"Keyword,omitempty" name:"Keyword"`

	// 按Uin匹配
	TargetUin *uint64 `json:"TargetUin,omitempty" name:"TargetUin"`

	// 按组Id匹配
	TargetGroupId *uint64 `json:"TargetGroupId,omitempty" name:"TargetGroupId"`

	// 按角色Id匹配
	TargetRoleId *uint64 `json:"TargetRoleId,omitempty" name:"TargetRoleId"`

	// 按产品Id匹配，如cvm
	ServiceType *string `json:"ServiceType,omitempty" name:"ServiceType"`

	// 调用来源，控制台为"console"
	Client *string `json:"Client,omitempty" name:"Client"`

	// 按Uin标记关联
	FlagUin *uint64 `json:"FlagUin,omitempty" name:"FlagUin"`

	// 按GroupId标记关联
	FlagGroupId *uint64 `json:"FlagGroupId,omitempty" name:"FlagGroupId"`

	// 按角色Id标记关联
	FlagRoleId *uint64 `json:"FlagRoleId,omitempty" name:"FlagRoleId"`

	// 创建类型：1.按产品功能或项目权限创建；2.按策略语法创建；3.按策略生成器创建；4.按标签授权创建；5.按权限边界规则创建
	CreateMode *uint64 `json:"CreateMode,omitempty" name:"CreateMode"`
}

func (r *ListPoliciesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ListPoliciesRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListPoliciesResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 策略总数
		TotalNum *uint64 `json:"TotalNum,omitempty" name:"TotalNum"`

		// 策略数组，数组每个成员包括 policyId、policyName、addTime、type、description、 createMode 字段。其中：
		// policyId：策略 id
		// policyName：策略名
		// addTime：策略创建时间
		// type：1 表示自定义策略，2 表示预设策略
		// description：策略描述
		// createMode：1 表示按业务权限创建的策略，其他值表示可以查看策略语法和通过策略语法更新策略
		// Attachments: 关联的用户数
		// ServiceType: 策略关联的产品
		// IsAttached: 当需要查询标记实体是否已经关联策略时不为null。0表示未关联策略，1表示已关联策略
		List []*StrategyInfo `json:"List,omitempty" name:"List" list`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *ListPoliciesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ListPoliciesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListSubAccountsRequest struct {
	*tchttp.BaseRequest

	// 查询关键字
	Keyword *string `json:"Keyword,omitempty" name:"Keyword"`

	// 子用户Uid
	Uid *uint64 `json:"Uid,omitempty" name:"Uid"`

	// 过滤类型
	IsFilter *int64 `json:"IsFilter,omitempty" name:"IsFilter"`

	// 过滤的用户组
	FilterGroups []*uint64 `json:"FilterGroups,omitempty" name:"FilterGroups" list`

	// 过滤的策略ID
	FilterPolicyId *uint64 `json:"FilterPolicyId,omitempty" name:"FilterPolicyId"`

	// 项目ID
	ProjectId []*uint64 `json:"ProjectId,omitempty" name:"ProjectId" list`

	// 用户类型
	UserType []*string `json:"UserType,omitempty" name:"UserType" list`

	// 类型
	Type *string `json:"Type,omitempty" name:"Type"`

	// 起始条数
	Offset *uint64 `json:"Offset,omitempty" name:"Offset"`

	// 返回条数
	Limit *uint64 `json:"Limit,omitempty" name:"Limit"`

	// 排查的用户
	ExcludeUids []*uint64 `json:"ExcludeUids,omitempty" name:"ExcludeUids" list`

	// 过滤条件组合
	Filter *Filter `json:"Filter,omitempty" name:"Filter"`
}

func (r *ListSubAccountsRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ListSubAccountsRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListSubAccountsResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 总数
		TotalNum *uint64 `json:"TotalNum,omitempty" name:"TotalNum"`

		// 用户信息
		UserInfo []*SubAccountFilter `json:"UserInfo,omitempty" name:"UserInfo" list`

		// 主帐号信息
		OwnerInfo []*OwnerInfo `json:"OwnerInfo,omitempty" name:"OwnerInfo" list`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *ListSubAccountsResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ListSubAccountsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListUsersForGroupRequest struct {
	*tchttp.BaseRequest

	// 用户组id
	GroupId *int64 `json:"GroupId,omitempty" name:"GroupId"`

	// 单页数量
	Rp *int64 `json:"Rp,omitempty" name:"Rp"`

	// 分页数
	Page *int64 `json:"Page,omitempty" name:"Page"`
}

func (r *ListUsersForGroupRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ListUsersForGroupRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListUsersForGroupResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 用户数量
		TotalNum *int64 `json:"TotalNum,omitempty" name:"TotalNum"`

		// 用户信息列表
		UserInfo []*GroupUserInfo `json:"UserInfo,omitempty" name:"UserInfo" list`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *ListUsersForGroupResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ListUsersForGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListUsersForPolicyRequest struct {
	*tchttp.BaseRequest

	// 策略id
	PolicyId *uint64 `json:"PolicyId,omitempty" name:"PolicyId"`

	// 页码
	Page *uint64 `json:"Page,omitempty" name:"Page"`

	// 每页行数
	Rp *uint64 `json:"Rp,omitempty" name:"Rp"`
}

func (r *ListUsersForPolicyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ListUsersForPolicyRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ListUsersForPolicyResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 总数
		TotalNum *uint64 `json:"TotalNum,omitempty" name:"TotalNum"`

		// 子账号列表
		List []*UserList `json:"List,omitempty" name:"List" list`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *ListUsersForPolicyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ListUsersForPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyEmailRequest struct {
	*tchttp.BaseRequest

	// 邮箱
	Email *string `json:"Email,omitempty" name:"Email"`

	// 验证码
	Code *string `json:"Code,omitempty" name:"Code"`
}

func (r *ModifyEmailRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ModifyEmailRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyEmailResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *ModifyEmailResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ModifyEmailResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyNicknameRequest struct {
	*tchttp.BaseRequest

	// 用户新昵称
	Nickname *string `json:"Nickname,omitempty" name:"Nickname"`
}

func (r *ModifyNicknameRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ModifyNicknameRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyNicknameResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *ModifyNicknameResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ModifyNicknameResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyPhoneNumRequest struct {
	*tchttp.BaseRequest

	// 手机号
	PhoneNum *string `json:"PhoneNum,omitempty" name:"PhoneNum"`

	// 手机号归属地编码
	CountryCode *string `json:"CountryCode,omitempty" name:"CountryCode"`

	// 验证码
	Code *string `json:"Code,omitempty" name:"Code"`
}

func (r *ModifyPhoneNumRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ModifyPhoneNumRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyPhoneNumResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *ModifyPhoneNumResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *ModifyPhoneNumResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Name struct {

	// 中文
	// 注意：此字段可能返回 null，表示取不到有效值。
	Zh *string `json:"Zh,omitempty" name:"Zh"`

	// 英文
	En *string `json:"En,omitempty" name:"En"`
}

type OwnerAccountAttribute struct {

	// 属性
	Remark *string `json:"Remark,omitempty" name:"Remark"`
}

type OwnerInfo struct {

	// 主帐号Uin
	// 注意：此字段可能返回 null，表示取不到有效值。
	Uin *uint64 `json:"Uin,omitempty" name:"Uin"`

	// 用户名
	// 注意：此字段可能返回 null，表示取不到有效值。
	UserName *string `json:"UserName,omitempty" name:"UserName"`

	// 校验状态
	CheckStatus *uint64 `json:"CheckStatus,omitempty" name:"CheckStatus"`
}

type PasswordRules struct {

	// 最小密码长度
	MinimumLength *int64 `json:"MinimumLength,omitempty" name:"MinimumLength"`

	// 最少包含
	MustContain *string `json:"MustContain,omitempty" name:"MustContain"`

	// 密码有效期
	ForcePasswordChange *int64 `json:"ForcePasswordChange,omitempty" name:"ForcePasswordChange"`

	// 密码重复次数
	ReusePasswordLimit *int64 `json:"ReusePasswordLimit,omitempty" name:"ReusePasswordLimit"`

	// 登陆最大密码失败次数
	RetryPasswordLimit *int64 `json:"RetryPasswordLimit,omitempty" name:"RetryPasswordLimit"`

	// 是否只有admin可以重置密码
	OnlyAdminCanResetPassword *int64 `json:"OnlyAdminCanResetPassword,omitempty" name:"OnlyAdminCanResetPassword"`
}

type PermList struct {

	// Id
	// 注意：此字段可能返回 null，表示取不到有效值。
	PermId *string `json:"PermId,omitempty" name:"PermId"`

	// API中文名
	// 注意：此字段可能返回 null，表示取不到有效值。
	ApiZhName *string `json:"ApiZhName,omitempty" name:"ApiZhName"`

	// API英文名信息列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	ApiEnName []*ApiEnNameList `json:"ApiEnName,omitempty" name:"ApiEnName" list`

	// 是否需要关联对象
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsNeedObject *string `json:"IsNeedObject,omitempty" name:"IsNeedObject"`

	// 是否支持实例级鉴权
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsSpResource *string `json:"IsSpResource,omitempty" name:"IsSpResource"`

	// pmService
	// 注意：此字段可能返回 null，表示取不到有效值。
	PmService *string `json:"PmService,omitempty" name:"PmService"`
}

type PrinciPalService struct {

	// 域名
	// 注意：此字段可能返回 null，表示取不到有效值。
	Domain *string `json:"Domain,omitempty" name:"Domain"`

	// 名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *Name `json:"Name,omitempty" name:"Name"`

	// 是否存在服务相关角色
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceLinkedRole *uint64 `json:"ServiceLinkedRole,omitempty" name:"ServiceLinkedRole"`

	// 角色场景信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	RoleCases *PrincipalServiceRoleCases `json:"RoleCases,omitempty" name:"RoleCases"`

	// 业务模块名
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceType *string `json:"ServiceType,omitempty" name:"ServiceType"`
}

type PrincipalServiceRoleCases struct {

	// 角色名
	RoleName *string `json:"RoleName,omitempty" name:"RoleName"`

	// 服务载体名
	ServiceName *string `json:"ServiceName,omitempty" name:"ServiceName"`

	// 场景中文名
	CaseName *string `json:"CaseName,omitempty" name:"CaseName"`

	// 场景英文名
	CaseEnName *string `json:"CaseEnName,omitempty" name:"CaseEnName"`

	// 角色描述
	RoleDesc *string `json:"RoleDesc,omitempty" name:"RoleDesc"`

	// 角色英文描述
	RoleEnDesc *string `json:"RoleEnDesc,omitempty" name:"RoleEnDesc"`
}

type QueryApiKeyRequest struct {
	*tchttp.BaseRequest

	// 待查询的账号(不填默认查当前账号)
	TargetUin *uint64 `json:"TargetUin,omitempty" name:"TargetUin"`
}

func (r *QueryApiKeyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *QueryApiKeyRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type QueryApiKeyResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// API密钥数据列表
		IdKeys []*ApiKey `json:"IdKeys,omitempty" name:"IdKeys" list`

		// 账号uin
		Uin *int64 `json:"Uin,omitempty" name:"Uin"`

		// SecretProjectId
		SecretProjectId *int64 `json:"SecretProjectId,omitempty" name:"SecretProjectId"`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *QueryApiKeyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *QueryApiKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type QueryCollApiKeyRequest struct {
	*tchttp.BaseRequest
}

func (r *QueryCollApiKeyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *QueryCollApiKeyRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type QueryCollApiKeyResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 密钥列表
		IdKeys []*ApiKey `json:"IdKeys,omitempty" name:"IdKeys" list`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *QueryCollApiKeyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *QueryCollApiKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type QueryKeyBySecretIdRequest struct {
	*tchttp.BaseRequest

	// 秘钥ID
	ApiSecretId *string `json:"ApiSecretId,omitempty" name:"ApiSecretId"`

	// 平台 (1:表示是云api ; 2:表示是多项目)
	Platform []*uint64 `json:"Platform,omitempty" name:"Platform" list`
}

func (r *QueryKeyBySecretIdRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *QueryKeyBySecretIdRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type QueryKeyBySecretIdResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 用户Uin
		Uin *uint64 `json:"Uin,omitempty" name:"Uin"`

		// 秘钥列表
		IdKeys []*ApiKey `json:"IdKeys,omitempty" name:"IdKeys" list`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *QueryKeyBySecretIdResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *QueryKeyBySecretIdResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Receiver struct {

	// id
	Uid *uint64 `json:"Uid,omitempty" name:"Uid"`

	// 名字
	Name *string `json:"Name,omitempty" name:"Name"`

	// 备注
	Remark *string `json:"Remark,omitempty" name:"Remark"`

	// 手机号码
	PhoneNumber *string `json:"PhoneNumber,omitempty" name:"PhoneNumber"`

	// 手机号码是否验证
	PhoneFlag *int64 `json:"PhoneFlag,omitempty" name:"PhoneFlag"`

	// 邮箱
	Email *string `json:"Email,omitempty" name:"Email"`

	// 邮箱是否验证
	EmailFlag *int64 `json:"EmailFlag,omitempty" name:"EmailFlag"`

	// 是否主联系人
	IsReceiverOwner *int64 `json:"IsReceiverOwner,omitempty" name:"IsReceiverOwner"`

	// 是否允许微信接收通知
	WechatFlag *int64 `json:"WechatFlag,omitempty" name:"WechatFlag"`

	// 账号uin
	Uin *uint64 `json:"Uin,omitempty" name:"Uin"`
}

type RemoveUserFromGroupRequest struct {
	*tchttp.BaseRequest

	// 传2
	UpdateType *int64 `json:"UpdateType,omitempty" name:"UpdateType"`

	// 待更新用户列表
	Info []*GroupMember `json:"Info,omitempty" name:"Info" list`
}

func (r *RemoveUserFromGroupRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *RemoveUserFromGroupRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RemoveUserFromGroupResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *RemoveUserFromGroupResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *RemoveUserFromGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RoleInfo struct {

	// 角色ID
	RoleId *string `json:"RoleId,omitempty" name:"RoleId"`

	// 角色名称
	RoleName *string `json:"RoleName,omitempty" name:"RoleName"`

	// 角色的策略文档
	PolicyDocument *string `json:"PolicyDocument,omitempty" name:"PolicyDocument"`

	// 角色描述
	Description *string `json:"Description,omitempty" name:"Description"`

	// 角色的创建时间
	AddTime *string `json:"AddTime,omitempty" name:"AddTime"`

	// 角色的最近一次时间
	UpdateTime *string `json:"UpdateTime,omitempty" name:"UpdateTime"`
}

type ServiceAndPerm struct {

	// 业务ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceType *string `json:"ServiceType,omitempty" name:"ServiceType"`

	// 业务名
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceName *string `json:"ServiceName,omitempty" name:"ServiceName"`

	// 是否分地域、分区
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsDisZone *string `json:"IsDisZone,omitempty" name:"IsDisZone"`

	// 是否分项目
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsDisProject *string `json:"IsDisProject,omitempty" name:"IsDisProject"`

	// 是否允许关联默认项目
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsAllowDefProj *string `json:"IsAllowDefProj,omitempty" name:"IsAllowDefProj"`

	// 灰度白名单 key
	// 注意：此字段可能返回 null，表示取不到有效值。
	WhiteKey *string `json:"WhiteKey,omitempty" name:"WhiteKey"`

	// 相关API列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	PermList []*PermList `json:"PermList,omitempty" name:"PermList" list`
}

type ServiceApiInfo struct {

	// 服务名称
	Name *string `json:"Name,omitempty" name:"Name"`

	// 服务ID
	ServiceType *string `json:"ServiceType,omitempty" name:"ServiceType"`

	// 服务介绍文档链接
	// 注意：此字段可能返回 null，表示取不到有效值。
	ArnDocument *string `json:"ArnDocument,omitempty" name:"ArnDocument"`

	// API信息列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	ApiList []*ServiceApiListInfo `json:"ApiList,omitempty" name:"ApiList" list`

	// 条件规则列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	ConditionKeyList []*string `json:"ConditionKeyList,omitempty" name:"ConditionKeyList" list`
}

type ServiceApiListInfo struct {

	// API名称
	Name *string `json:"Name,omitempty" name:"Name"`

	// 是否需要关联对象
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsNeedObject *string `json:"IsNeedObject,omitempty" name:"IsNeedObject"`

	// 描述
	// 注意：此字段可能返回 null，表示取不到有效值。
	Desc *string `json:"Desc,omitempty" name:"Desc"`

	// 接口类别：0.读取，1.写入，2.标记，3.列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	ReadWriteDetail *uint64 `json:"ReadWriteDetail,omitempty" name:"ReadWriteDetail"`

	// 授权粒度：0.接口级，1.资源级
	// 注意：此字段可能返回 null，表示取不到有效值。
	InterfaceLevel *uint64 `json:"InterfaceLevel,omitempty" name:"InterfaceLevel"`

	// 资源六段式范例
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResourceExample *string `json:"ResourceExample,omitempty" name:"ResourceExample"`
}

type SetAccountLoginStatusRequest struct {
	*tchttp.BaseRequest

	// 账户列表
	Accounts []*string `json:"Accounts,omitempty" name:"Accounts" list`

	// 登陆状态
	LoginStatus *int64 `json:"LoginStatus,omitempty" name:"LoginStatus"`
}

func (r *SetAccountLoginStatusRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *SetAccountLoginStatusRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SetAccountLoginStatusResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *SetAccountLoginStatusResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *SetAccountLoginStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SetLoginRulesRequest struct {
	*tchttp.BaseRequest

	// 登录态持续时间，单位秒
	SessionDuration *int64 `json:"SessionDuration,omitempty" name:"SessionDuration"`
}

func (r *SetLoginRulesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *SetLoginRulesRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type SetLoginRulesResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *SetLoginRulesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *SetLoginRulesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type StrategyInfo struct {

	// 策略ID。
	PolicyId *uint64 `json:"PolicyId,omitempty" name:"PolicyId"`

	// 策略名称。
	PolicyName *string `json:"PolicyName,omitempty" name:"PolicyName"`

	// 策略创建时间。
	// 注意：此字段可能返回 null，表示取不到有效值。
	AddTime *string `json:"AddTime,omitempty" name:"AddTime"`

	// 策略类型。1 表示自定义策略，2 表示预设策略。
	Type *uint64 `json:"Type,omitempty" name:"Type"`

	// 策略描述。
	// 注意：此字段可能返回 null，表示取不到有效值。
	Description *string `json:"Description,omitempty" name:"Description"`

	// 创建来源，1 通过控制台创建, 2 通过策略语法创建。
	CreateMode *uint64 `json:"CreateMode,omitempty" name:"CreateMode"`

	// 关联的用户数
	Attachments *uint64 `json:"Attachments,omitempty" name:"Attachments"`

	// 策略关联的产品
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceType *string `json:"ServiceType,omitempty" name:"ServiceType"`

	// 当需要查询标记实体是否已经关联策略时不为null。0表示未关联策略，1表示已关联策略
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsAttached *uint64 `json:"IsAttached,omitempty" name:"IsAttached"`

	// 是否已下线
	// 注意：此字段可能返回 null，表示取不到有效值。
	Deactived *uint64 `json:"Deactived,omitempty" name:"Deactived"`

	// 已下线产品列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	DeactivedDetail []*string `json:"DeactivedDetail,omitempty" name:"DeactivedDetail" list`
}

type SubAccountFilter struct {

	// 子用户Uid
	// 注意：此字段可能返回 null，表示取不到有效值。
	Uid *uint64 `json:"Uid,omitempty" name:"Uid"`

	// 用户Uin
	// 注意：此字段可能返回 null，表示取不到有效值。
	Uin *uint64 `json:"Uin,omitempty" name:"Uin"`

	// 用户Name
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitempty" name:"Name"`

	// 备注
	// 注意：此字段可能返回 null，表示取不到有效值。
	Remark *string `json:"Remark,omitempty" name:"Remark"`

	// 是都允许登录
	// 注意：此字段可能返回 null，表示取不到有效值。
	CanLogin *uint64 `json:"CanLogin,omitempty" name:"CanLogin"`

	// 电话号码
	// 注意：此字段可能返回 null，表示取不到有效值。
	PhoneNum *string `json:"PhoneNum,omitempty" name:"PhoneNum"`

	// 区号
	// 注意：此字段可能返回 null，表示取不到有效值。
	CountryCode *string `json:"CountryCode,omitempty" name:"CountryCode"`

	// 电话号码是否验证
	// 注意：此字段可能返回 null，表示取不到有效值。
	PhoneFlag *int64 `json:"PhoneFlag,omitempty" name:"PhoneFlag"`

	// 邮箱
	// 注意：此字段可能返回 null，表示取不到有效值。
	Email *string `json:"Email,omitempty" name:"Email"`

	// 邮箱是否验证
	// 注意：此字段可能返回 null，表示取不到有效值。
	EmailFlag *int64 `json:"EmailFlag,omitempty" name:"EmailFlag"`

	// 用户类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	UserType *int64 `json:"UserType,omitempty" name:"UserType"`

	// 创建时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitempty" name:"CreateTime"`

	// 是否消息接收人
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsReceiverOwner *int64 `json:"IsReceiverOwner,omitempty" name:"IsReceiverOwner"`

	// 类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	SystemType *string `json:"SystemType,omitempty" name:"SystemType"`

	// 是否需要重置密码
	// 注意：此字段可能返回 null，表示取不到有效值。
	NeedResetPassword *int64 `json:"NeedResetPassword,omitempty" name:"NeedResetPassword"`

	// 是否允许控制台登录
	// 注意：此字段可能返回 null，表示取不到有效值。
	ConsoleLogin *int64 `json:"ConsoleLogin,omitempty" name:"ConsoleLogin"`

	// 微信公众号关注状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	WxzsStatus *int64 `json:"WxzsStatus,omitempty" name:"WxzsStatus"`

	// 权限类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	PermType []*string `json:"PermType,omitempty" name:"PermType" list`

	// 用户昵称
	NickName *string `json:"NickName,omitempty" name:"NickName"`
}

type SubAccountInfo struct {

	// 能否登陆，0-否，1-可
	CanLogin *string `json:"CanLogin,omitempty" name:"CanLogin"`

	// 是否是控制台登陆，1-是
	ConsoleLogin *string `json:"ConsoleLogin,omitempty" name:"ConsoleLogin"`

	// 国家编码
	CountryCode *string `json:"CountryCode,omitempty" name:"CountryCode"`

	// 用户名
	Name *string `json:"Name,omitempty" name:"Name"`

	// 是否需要重置密码，1-是
	NeedResetPassword *string `json:"NeedResetPassword,omitempty" name:"NeedResetPassword"`

	// 手机号
	PhoneNum *string `json:"PhoneNum,omitempty" name:"PhoneNum"`

	// 备注
	Remark *string `json:"Remark,omitempty" name:"Remark"`

	// 账户类型
	SystemType *string `json:"SystemType,omitempty" name:"SystemType"`

	// 接收者用户ID
	Uid *string `json:"Uid,omitempty" name:"Uid"`

	// 账户唯一id
	Uin *string `json:"Uin,omitempty" name:"Uin"`

	// 密码
	Password *string `json:"Password,omitempty" name:"Password"`

	// 微信消息状态
	WxzsStatus *int64 `json:"WxzsStatus,omitempty" name:"WxzsStatus"`

	// 用户类型
	UserType *int64 `json:"UserType,omitempty" name:"UserType"`

	// 联系邮箱
	Email *string `json:"Email,omitempty" name:"Email"`

	// 用户名
	Account *string `json:"Account,omitempty" name:"Account"`

	// 语言
	Lang *string `json:"Lang,omitempty" name:"Lang"`

	// 昵称
	NickName *string `json:"NickName,omitempty" name:"NickName"`

	// 记录邮箱是否审核通过
	MailStatus *int64 `json:"MailStatus,omitempty" name:"MailStatus"`

	// 是否解除关联
	BindStatus *int64 `json:"BindStatus,omitempty" name:"BindStatus"`

	// 锁定状态，0:否 1：临时锁定 2:锁定
	LoginStatus *int64 `json:"LoginStatus,omitempty" name:"LoginStatus"`
}

type UpdateAssumeRolePolicyRequest struct {
	*tchttp.BaseRequest

	// 策略文档，示例：{"version":"2.0","statement":[{"action":"name/sts:AssumeRole","effect":"allow","principal":{"service":["cloudaudit.cloud.tencent.com","cls.cloud.tencent.com"]}}]}，principal用于指定角色的授权对象。获取该参数可参阅 获取角色详情（https://cloud.tencent.com/document/product/598/36221） 输出参数RoleInfo
	PolicyDocument *string `json:"PolicyDocument,omitempty" name:"PolicyDocument"`

	// 角色ID，用于指定角色，入参 RoleId 与 RoleName 二选一
	RoleId *string `json:"RoleId,omitempty" name:"RoleId"`

	// 角色名称，用于指定角色，入参 RoleId 与 RoleName 二选一
	RoleName *string `json:"RoleName,omitempty" name:"RoleName"`
}

func (r *UpdateAssumeRolePolicyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *UpdateAssumeRolePolicyRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateAssumeRolePolicyResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *UpdateAssumeRolePolicyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *UpdateAssumeRolePolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateGroupInfo struct {

	// 用户组id
	GroupId *uint64 `json:"GroupId,omitempty" name:"GroupId"`

	// 用户id
	Uid *uint64 `json:"Uid,omitempty" name:"Uid"`

	// 用户组名称
	GroupName *string `json:"GroupName,omitempty" name:"GroupName"`

	// 息接收渠道 0:无 1: 短信 2：邮件 3：短信+邮件
	Channel *int64 `json:"Channel,omitempty" name:"Channel"`
}

type UpdateGroupMemberRequest struct {
	*tchttp.BaseRequest

	// 更新类型，1-增加，2-删除
	UpdateType *int64 `json:"UpdateType,omitempty" name:"UpdateType"`

	// 待更新用户列表
	Info []*GroupMember `json:"Info,omitempty" name:"Info" list`
}

func (r *UpdateGroupMemberRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *UpdateGroupMemberRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateGroupMemberResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *UpdateGroupMemberResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *UpdateGroupMemberResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateGroupRequest struct {
	*tchttp.BaseRequest

	// 待更新的组id，非0，-1表示创建一个新的用户组
	GroupId *int64 `json:"GroupId,omitempty" name:"GroupId"`

	// 用户组名称
	GroupName *string `json:"GroupName,omitempty" name:"GroupName"`

	// 备注
	Remark *string `json:"Remark,omitempty" name:"Remark"`

	// 消息接收渠道 0:无 1: 短信 2：邮件 3：短信+邮件
	Channel *int64 `json:"Channel,omitempty" name:"Channel"`
}

func (r *UpdateGroupRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *UpdateGroupRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateGroupResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 用户组id，创建新组的时候返回
		GroupId *int64 `json:"GroupId,omitempty" name:"GroupId"`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *UpdateGroupResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *UpdateGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateOwnerAccountRequest struct {
	*tchttp.BaseRequest

	// 待更新待账户属性
	Detail *OwnerAccountAttribute `json:"Detail,omitempty" name:"Detail"`
}

func (r *UpdateOwnerAccountRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *UpdateOwnerAccountRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateOwnerAccountResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *UpdateOwnerAccountResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *UpdateOwnerAccountResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdatePasswordRulesRequest struct {
	*tchttp.BaseRequest

	// 密码设置规则
	Rules *PasswordRules `json:"Rules,omitempty" name:"Rules"`

	// 黑名单字符串列表json string
	BlackList *string `json:"BlackList,omitempty" name:"BlackList"`
}

func (r *UpdatePasswordRulesRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *UpdatePasswordRulesRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdatePasswordRulesResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *UpdatePasswordRulesResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *UpdatePasswordRulesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdatePolicyRequest struct {
	*tchttp.BaseRequest

	// 策略ID
	PolicyId *uint64 `json:"PolicyId,omitempty" name:"PolicyId"`

	// 策略名
	PolicyName *string `json:"PolicyName,omitempty" name:"PolicyName"`

	// 策略描述
	Description *string `json:"Description,omitempty" name:"Description"`

	// 策略文档，示例：{"version":"2.0","statement":[{"action":"name/sts:AssumeRole","effect":"allow","principal":{"service":["cloudaudit.cloud.tencent.com","cls.cloud.tencent.com"]}}]}，principal用于指定角色的授权对象。获取该参数可参阅 获取角色详情（https://cloud.tencent.com/document/product/598/36221） 输出参数RoleInfo
	PolicyDocument *string `json:"PolicyDocument,omitempty" name:"PolicyDocument"`
}

func (r *UpdatePolicyRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *UpdatePolicyRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdatePolicyResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *UpdatePolicyResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *UpdatePolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateRoleDescriptionRequest struct {
	*tchttp.BaseRequest

	// 角色描述
	Description *string `json:"Description,omitempty" name:"Description"`

	// 角色ID，用于指定角色，入参 RoleId 与 RoleName 二选一
	RoleId *string `json:"RoleId,omitempty" name:"RoleId"`

	// 角色名称，用于指定角色，入参 RoleId 与 RoleName 二选一
	RoleName *string `json:"RoleName,omitempty" name:"RoleName"`
}

func (r *UpdateRoleDescriptionRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *UpdateRoleDescriptionRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateRoleDescriptionResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *UpdateRoleDescriptionResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *UpdateRoleDescriptionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateRoleSessionDurationRequest struct {
	*tchttp.BaseRequest

	// 时长(秒)
	SessionDuration *uint64 `json:"SessionDuration,omitempty" name:"SessionDuration"`

	// 角色名(与角色ID必填一个)
	RoleName *string `json:"RoleName,omitempty" name:"RoleName"`

	// 角色ID(与角色名必填一个)
	RoleId *uint64 `json:"RoleId,omitempty" name:"RoleId"`
}

func (r *UpdateRoleSessionDurationRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *UpdateRoleSessionDurationRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateRoleSessionDurationResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *UpdateRoleSessionDurationResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *UpdateRoleSessionDurationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateSubAccountRequest struct {
	*tchttp.BaseRequest

	// 账户变更类型，1-变更用户类型，2-变更用户权限，3-变更用户的项目权限，4-变更用户个人信息
	UpdateType *int64 `json:"UpdateType,omitempty" name:"UpdateType"`

	// 用户信息
	UserInfo []*SubAccountInfo `json:"UserInfo,omitempty" name:"UserInfo" list`

	// 是否在白名单列表中， 是1
	InWhiteList *int64 `json:"InWhiteList,omitempty" name:"InWhiteList"`

	// 变更的用户类型
	UserType *int64 `json:"UserType,omitempty" name:"UserType"`

	// sessId
	SessId *string `json:"SessId,omitempty" name:"SessId"`

	// vcode
	Vcode *string `json:"Vcode,omitempty" name:"Vcode"`

	// ptappid
	PtAppId *string `json:"PtAppId,omitempty" name:"PtAppId"`

	// 用户组信息
	GroupInfo []*UpdateGroupInfo `json:"GroupInfo,omitempty" name:"GroupInfo" list`

	// skey
	Skey *string `json:"Skey,omitempty" name:"Skey"`
}

func (r *UpdateSubAccountRequest) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *UpdateSubAccountRequest) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateSubAccountResponse struct {
	*tchttp.BaseResponse
	Response *struct {

		// 新密码
		Password *string `json:"Password,omitempty" name:"Password"`

		// 唯一请求 ID，每次请求都会返回。定位问题时需要提供该次请求的 RequestId。
		RequestId *string `json:"RequestId,omitempty" name:"RequestId"`
	} `json:"Response"`
}

func (r *UpdateSubAccountResponse) ToJsonString() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (r *UpdateSubAccountResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UserGroup struct {

	// 接收者用户id
	// 注意：此字段可能返回 null，表示取不到有效值。
	Uid *uint64 `json:"Uid,omitempty" name:"Uid"`

	// 账户唯一id
	// 注意：此字段可能返回 null，表示取不到有效值。
	Uin *uint64 `json:"Uin,omitempty" name:"Uin"`

	// 用户名
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitempty" name:"Name"`

	// 是否是主账户
	// 注意：此字段可能返回 null，表示取不到有效值。
	IsReceiverOwner *int64 `json:"IsReceiverOwner,omitempty" name:"IsReceiverOwner"`

	// 用户组信息
	// 注意：此字段可能返回 null，表示取不到有效值。
	Group []*GroupMeta `json:"Group,omitempty" name:"Group" list`
}

type UserInfo struct {

	// 子账号类型
	CanLogin *string `json:"CanLogin,omitempty" name:"CanLogin"`

	// 区号
	CountryCode *string `json:"CountryCode,omitempty" name:"CountryCode"`

	// 详情
	Detail *AccountDetail `json:"Detail,omitempty" name:"Detail"`

	// 名称
	Name *string `json:"Name,omitempty" name:"Name"`

	// 电话号码
	PhoneNum *string `json:"PhoneNum,omitempty" name:"PhoneNum"`

	// 系统类型
	SystemType *string `json:"SystemType,omitempty" name:"SystemType"`

	// 安全邮箱
	Email *string `json:"Email,omitempty" name:"Email"`

	// 昵称
	NickName *string `json:"NickName,omitempty" name:"NickName"`

	// 备注
	Remark *string `json:"Remark,omitempty" name:"Remark"`

	// 微信登陆状态
	WxzsStatus *int64 `json:"WxzsStatus,omitempty" name:"WxzsStatus"`

	// 联系邮箱
	ContactMail *string `json:"ContactMail,omitempty" name:"ContactMail"`

	// 是否是主账号
	IsReceiverOwner *int64 `json:"IsReceiverOwner,omitempty" name:"IsReceiverOwner"`

	// 身份类型
	IdentifyType *int64 `json:"IdentifyType,omitempty" name:"IdentifyType"`
}

type UserList struct {

	// 子账号名称
	Name *string `json:"Name,omitempty" name:"Name"`

	// 子账号uin
	SubAccountUin *string `json:"SubAccountUin,omitempty" name:"SubAccountUin"`
}
