import { Modal, Form, Input, Select, Radio, Checkbox, Space, message } from 'antd';
import { useEffect, useState } from 'react';
import { QUESTION_TYPES, LANGUAGE_TYPES } from '../../utils/constants';
import api from '../../utils/api';
import './index.css';

const { Option } = Select;
const { TextArea } = Input;

export const QuestionForm = ({ form }) => {
  // 实时获取内容长度
  const content = Form.useWatch('content', form) || '';
  const contentLength = content.length;

  return (
    <Form form={form} layout="vertical">
      {/* 题型 */}
      <Form.Item
        name="type"
        label="题型"
        rules={[{ required: true, message: '请选择题型' }]}
        style={{ display: 'inline-block', width: '48%', marginRight: '4%' }}
      >
        <Select placeholder="请选择题型">
          {QUESTION_TYPES.map((item) => (
            <Option key={item.value} value={item.value}>
              {item.label}
            </Option>
          ))}
        </Select>
      </Form.Item>

      {/* 编程语言 */}
      <Form.Item
        name="language"
        label="编程语言"
        style={{ display: 'inline-block', width: '48%' }}
      >
        <Select mode="multiple" placeholder="请选择编程语言">
          {LANGUAGE_TYPES.map((item) => (
            <Option key={item.value} value={item.value}>
              {item.label}
            </Option>
          ))}
        </Select>
      </Form.Item>

      {/* 标题 */}
      <Form.Item
        name="title"
        label="题目标题"
        rules={[{ required: true, message: '请输入题目标题' }]}
      >
        <TextArea
          autoSize={{ minRows: 1, maxRows: 3 }}
          placeholder="请输入题目标题"
          style={{ resize: 'none' }}
        />
      </Form.Item>

      {/* 题目内容 */}
      <Form.Item label="题目内容">
        <div className="qmo-content-div">
          <Form.Item name="content" noStyle>
            <TextArea
              rows={7}
              placeholder="请输入题目内容"
              className="qmo-content-textarea"
            />
          </Form.Item>
          <span className="qmo-char-count">字符数：{contentLength}</span>
        </div>
      </Form.Item>

      {/* 选项 & 答案（仅单选/多选题显示） */}
      <Form.Item noStyle dependencies={['type']}>
        {({ getFieldValue }) => {
          const type = getFieldValue('type');
          if (type === '单选题' || type === '多选题') {
            return (
              <Space direction="vertical" style={{ width: '100%' }} size="small">
                {/* A选项 */}
                <Form.Item
                  name="option_a"
                  label="选项A"
                  rules={[{ required: true, message: '请输入选项A内容' }]}
                >
                  <TextArea
                    autoSize={{ minRows: 1, maxRows: 3 }}
                    placeholder="请输入选项A内容"
                  />
                </Form.Item>

                {/* B选项 */}
                <Form.Item
                  name="option_b"
                  label="选项B"
                  rules={[{ required: true, message: '请输入选项B内容' }]}
                >
                  <TextArea
                    autoSize={{ minRows: 1, maxRows: 3 }}
                    placeholder="请输入选项B内容"
                  />
                </Form.Item>

                {/* C选项 */}
                <Form.Item
                  name="option_c"
                  label="选项C"
                  rules={[{ required: true, message: '请输入选项C内容' }]}
                >
                  <TextArea
                    autoSize={{ minRows: 1, maxRows: 3 }}
                    placeholder="请输入选项C内容"
                  />
                </Form.Item>

                {/* D选项 */}
                <Form.Item
                  name="option_d"
                  label="选项D"
                  rules={[{ required: true, message: '请输入选项D内容' }]}
                >
                  <TextArea
                    autoSize={{ minRows: 1, maxRows: 3 }}
                    placeholder="请输入选项D内容"
                  />
                </Form.Item>

                {/* 答案 */}
                <Form.Item label="答案" dependencies={['type']}>
                  {({ getFieldValue }) => {
                    const type = getFieldValue('type');
                    if (type === '单选题') {
                      return (
                        <Form.Item
                          name="answer"
                          noStyle
                          rules={[{ required: true, message: '请选择答案' }]}
                        >
                          <Radio.Group>
                            <Radio value="A">A</Radio>
                            <Radio value="B">B</Radio>
                            <Radio value="C">C</Radio>
                            <Radio value="D">D</Radio>
                          </Radio.Group>
                        </Form.Item>
                      );
                    } else if (type === '多选题') {
                      return (
                        <Form.Item
                          name="answer"
                          noStyle
                          rules={[
                            { required: true, message: '请选择答案' },
                            {
                              validator: (_, value) => {
                                if (type === '多选题' && (!value || value.length < 2)) {
                                  return Promise.reject(new Error('多选题请至少选择两个答案'));
                                }
                                return Promise.resolve();
                              },
                            },
                          ]}
                        >
                          <Checkbox.Group>
                            <Checkbox value="A">A</Checkbox>
                            <Checkbox value="B">B</Checkbox>
                            <Checkbox value="C">C</Checkbox>
                            <Checkbox value="D">D</Checkbox>
                          </Checkbox.Group>
                        </Form.Item>
                      );
                    }
                    return null;
                  }}
                </Form.Item>
              </Space>
            );
          }
          return null;
        }}
      </Form.Item>
    </Form>
  );
};

export const QuestionModal = ({ visible, onCancel, onSuccess, editRecord, courseId }) => {
  const [form] = Form.useForm();
  const [submitLoading, setSubmitLoading] = useState(false);

  // 弹窗打开时初始化表单
  useEffect(() => {
    if (visible) {
      setSubmitLoading(false);
      if (editRecord) {
        // 编辑模式：填充现有数据
        // 单选题的answer需要转换为字符串，多选题保持数组格式
        const answerValue = editRecord.type === '单选题' && Array.isArray(editRecord.answer)
          ? editRecord.answer[0]
          : editRecord.answer;

        form.setFieldsValue({
          title: editRecord.title,
          content: editRecord.content,
          type: editRecord.type,
          option_a: editRecord.option_a,
          option_b: editRecord.option_b,
          option_c: editRecord.option_c,
          option_d: editRecord.option_d,
          answer: answerValue,
          language: editRecord.language || [],
        });
      } else {
        // 新增模式：重置表单
        form.resetFields();
      }
    }
  }, [visible, editRecord, form]);

  // 提交表单
  const handleSubmit = async () => {
    try {
      setSubmitLoading(true);
      const values = await form.validateFields();

      // 统一将答案处理为数组形式
      values.answer = Array.isArray(values.answer) ? values.answer : [values.answer];

      if (editRecord) {
        // 编辑
        await api.put('/admin/questions', {
          id: editRecord.id,
          title: values.title,
          content: values.content || '',
          type: values.type,
          option_a: values.option_a || '',
          option_b: values.option_b || '',
          option_c: values.option_c || '',
          option_d: values.option_d || '',
          answer: values.answer,
          language: values.language || [],
          course_id: courseId,
        });
        message.success('题目更新成功');
      } else {
        // 新增
        await api.post('/admin/questions', {
          title: values.title,
          content: values.content || '',
          type: values.type,
          option_a: values.option_a || '',
          option_b: values.option_b || '',
          option_c: values.option_c || '',
          option_d: values.option_d || '',
          answer: values.answer,
          language: values.language || [],
          course_id: courseId,
        });
        message.success('题目创建成功');
      }

      onSuccess();
    } catch (err) {
      console.error('提交失败:', err);
      message.error('提交失败: ' + (err.response?.data?.message || err.message));
    } finally {
      setSubmitLoading(false);
    }
  };

  return (
    <Modal
      title={editRecord ? '编辑题目' : '创建题目'}
      okText={editRecord ? '保存' : '确认'}
      cancelText="取消"
      open={visible}
      onCancel={onCancel}
      onOk={handleSubmit}
      destroyOnClose
      width="60%"
      className="qmo-modal"
      centered
      okButtonProps={{
        loading: submitLoading,
        disabled: submitLoading,
      }}
      cancelButtonProps={{
        disabled: submitLoading,
      }}
    >
      <QuestionForm form={form} />
    </Modal>
  );
};

export default QuestionModal;
