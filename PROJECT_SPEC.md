# 实验仪器校准与运行记录服务

## 项目目标
这是一个基于 Go 的后端服务，帮助实验管理员登记实验仪器、记录运行批次、安排校准周期，并让维护人员及时处理由异常运行产生的提醒。服务使用内存存储，适合本地演示与自动化测试。

## 用户角色
- 实验管理员：登记仪器、记录运行、查看运行历史。
- 维护人员：安排校准、完成校准、确认异常提醒。

## 核心实体
- Instrument：仪器的编号、名称、实验室位置和生命周期状态。
- RunRecord：仪器的一次运行记录、操作者、结果和持续时间。
- CalibrationPlan：仪器的校准计划、到期时间和执行状态。
- Alert：由异常运行或临近校准触发的提醒。

## 业务流程
1. register-instrument：通过 POST /instruments 校验唯一编号并登记可用仪器；未知状态或重复编号返回明确错误。
2. record-run：通过 POST /runs 校验仪器状态和运行参数，写入运行记录；异常结果会同步生成提醒。
3. schedule-calibration：通过 POST /calibrations 为仪器安排校准，拒绝不存在或已停用的仪器。
4. complete-calibration：通过 POST /calibrations/{id}/complete 完成校准，更新仪器最近校准时间并关闭相关提醒。
5. review-alerts：通过 GET /alerts 查询未处理提醒，通过 POST /alerts/{id}/acknowledge 确认提醒。

## 状态与规则
仪器状态为 active、paused、retired；只有 active 仪器可以记录运行和安排校准。运行结果为 passed、failed、aborted；failed 和 aborted 会生成提醒。校准计划状态为 scheduled、in_progress、completed、cancelled。所有时间使用 RFC3339，服务启动时使用 UTC 时钟。

## 接口与验证
GET /healthz 返回服务状态。仪器、运行、校准、提醒接口返回 JSON，并使用统一错误结构。测试覆盖创建、状态校验、异常提醒、校准完成和提醒确认。运行清单会启动服务、检查健康接口并调用每个业务 workflow。
