import { useState } from 'react';
import { Modal, Form, Select, Button, Card, Space, message, Input, Drawer, Checkbox } from 'antd';
import { RightOutlined, RedoOutlined } from '@ant-design/icons';
import { QUESTION_TYPES, LANGUAGE_TYPES, DIFFICULTY_LEVELS } from '../../utils/constants';
import AILogo from '../../assets/kingsoft-ai.ico';
import api from '../../utils/api';
import { QuestionForm } from '../QuestionModal';
import './index.css';

const { Option } = Select;
const { TextArea } = Input;

const AIGenerateModal = ({ visible, onCancel, onSuccess, courseId }) => {
  const [showPreview, setShowPreview] = useState(false);
  const [previewList, setPreviewList] = useState([]);
  const [checkedKeys, setCheckedKeys] = useState([]);
  const [loading, setLoading] = useState(false);
  const [saveLoading, setSaveLoading] = useState(false);
  const [drawerVisible, setDrawerVisible] = useState(false);
  const [currentItem, setCurrentItem] = useState(null);
  const [savePieceLoading, setSavePieceLoading] = useState(false);
  const [settingForm] = Form.useForm();
  const [previewForm] = Form.useForm();

  const openDrawer = (item) => {
    setCurrentItem(item);
    // 单选题的answer需要转换为字符串，多选题保持数组格式
    const answerValue = item.type === '单选题' && Array.isArray(item.answer)
      ? item.answer[0]
      : item.answer;

    previewForm.setFieldsValue({
      title: item.title,
      content: item.content,
      type: item.type,
      option_a: item.option_a,
      option_b: item.option_b,
      option_c: item.option_c,
      option_d: item.option_d,
      answer: answerValue,
      language: item.language || [],
    });
    setDrawerVisible(true);
  };

  const closeDrawer = () => {
    // Check if form has been modified
    const currentValues = previewForm.getFieldsValue();
    const hasChanges =
      currentValues.title !== currentItem.title ||
      currentValues.content !== currentItem.content ||
      currentValues.type !== currentItem.type ||
      currentValues.option_a !== currentItem.option_a ||
      currentValues.option_b !== currentItem.option_b ||
      currentValues.option_c !== currentItem.option_c ||
      currentValues.option_d !== currentItem.option_d ||
      JSON.stringify(currentValues.answer) !== JSON.stringify(currentItem.answer) ||
      JSON.stringify(currentValues.language) !== JSON.stringify(currentItem.language);

    if (hasChanges) {
      Modal.confirm({
        title: '是否保存修改？',
        content: '您对题目进行了修改，是否保存？',
        okText: '保存',
        cancelText: '不保存',
        onOk: () => {
          // Save changes to preview list
          const updatedValues = previewForm.getFieldsValue();
          setPreviewList(previewList.map(item =>
            item.id === currentItem.id ? { ...item, ...updatedValues } : item
          ));
          setDrawerVisible(false);
          setCurrentItem(null);
          previewForm.resetFields();
          message.success('修改已保存到预览列表');
        },
        onCancel: () => {
          setDrawerVisible(false);
          setCurrentItem(null);
          previewForm.resetFields();
        }
      });
    } else {
      setDrawerVisible(false);
      setCurrentItem(null);
      previewForm.resetFields();
    }
  };

  // 生成题目（流式接收）
  const handleGenerate = async () => {
    const runGenerate = async () => {
      try {
        const params = await settingForm.validateFields();

        setLoading(true);
        setShowPreview(true);
        setSaveLoading(false);
        setPreviewList([]); // 清空之前的列表
        setCheckedKeys([]); // 清空勾选

        // 使用fetch进行SSE流式请求
        const response = await fetch('/api/v1/admin/questions/ai-generate', {
          method: 'POST',
          headers: {
            'Content-Type': 'application/json',
          },
          body: JSON.stringify({
            count: params.count,
            type: params.type,
            difficulty: params.difficulty,
            language: params.language || [],
            course_id: courseId,
            additional_requirements: params.additional_requirements || '',
          }),
        });

        if (!response.ok) {
          throw new Error(`HTTP error! status: ${response.status}`);
        }

        const reader = response.body.getReader();
        const decoder = new TextDecoder();
        let buffer = '';
        let questionIndex = 0;

        while (true) {
          const { done, value } = await reader.read();

          if (done) {
            setLoading(false);
            message.success('AI生成题目完成');
            break;
          }

          // 解码数据
          buffer += decoder.decode(value, { stream: true });

          // 按行分割SSE数据
          const lines = buffer.split('\n');
          buffer = lines.pop() || ''; // 保留最后一个不完整的行

          for (const line of lines) {
            if (line.startsWith('data: ')) {
              const data = line.slice(6).trim();

              if (data === '[DONE]') {
                setLoading(false);
                message.success('AI生成题目完成');
                return;
              }

              try {
                const question = JSON.parse(data);
                const currentId = questionIndex;
                // 逐个添加题目到列表
                setPreviewList(prev => {
                  const newList = [...prev, {
                    ...question,
                    id: currentId,
                  }];
                  return newList;
                });
                setCheckedKeys(prev => {
                  const newKeys = [...prev, currentId];
                  return newKeys;
                });
                questionIndex++;
              } catch (e) {
                console.error('解析题目数据失败:', e, data);
              }
            }
          }
        }
      } catch (err) {
        setLoading(false);
        if (err.errorFields) {
          message.warning('题目设置不能为空');
        } else {
          message.error('生成题目失败: ' + (err.message || '未知错误'));
        }
      }
    };

    if (showPreview) {
      Modal.confirm({
        title: '确认重新生成题目吗？',
        content: '重新生成后，当前预览的题目将会丢失。',
        okText: '确认',
        cancelText: '返回',
        onOk: () => {
          setShowPreview(false);
          runGenerate();
        },
      });
      return;
    }

    await runGenerate();
  };

  // 提交题目
  const handleSubmit = async () => {
    if (checkedKeys.length === 0) {
      message.warning('请至少勾选一道题目');
      return;
    }
    setSaveLoading(true);
    try {
      // 筛选勾选的题目
      const selectedQuestions = previewList.filter((item) =>
        checkedKeys.includes(item.id)
      );

      console.log('准备保存题目:', { checkedKeys, selectedCount: selectedQuestions.length, selectedQuestions });

      // 批量添加到数据库
      const results = await Promise.all(
        selectedQuestions.map(async (item) => {
          try {
            const response = await api.post('/admin/questions', {
              title: item.title,
              content: item.content,
              option_a: item.option_a || '',
              option_b: item.option_b || '',
              option_c: item.option_c || '',
              option_d: item.option_d || '',
              answer: item.answer,
              type: item.type,
              language: item.language || [],
              course_id: courseId,
            });
            console.log('题目保存成功:', item.title);
            return { success: true, item };
          } catch (error) {
            console.error('题目保存失败:', item.title, error);
            return { success: false, item, error };
          }
        })
      );

      const successCount = results.filter(r => r.success).length;
      const failCount = results.filter(r => !r.success).length;

      if (failCount > 0) {
        message.warning(`保存完成：成功${successCount}题，失败${failCount}题`);
      } else {
        message.success(`成功保存${successCount}题到题库`);
      }

      onSuccess();
      handleClose();
    } catch (err) {
      message.error('提交失败: ' + (err.response?.data?.message || err.message));
    } finally {
      setSaveLoading(false);
    }
  };

  const handleSubmitPiece = async () => {
    try {
      setSavePieceLoading(true);
      const values = previewForm.getFieldsValue();

      // 单选题的answer需要转换为数组格式，多选题已经是数组
      const answerValue = values.type === '单选题' && !Array.isArray(values.answer)
        ? [values.answer]
        : values.answer;

      // Save changes to preview list
      setPreviewList(previewList.map(item =>
        item.id === currentItem.id ? { ...item, ...values, answer: answerValue } : item
      ));

      message.success('修改已保存到预览列表');
      setDrawerVisible(false);
      setCurrentItem(null);
      previewForm.resetFields();
    } catch (err) {
      message.error('保存失败: ' + (err.response?.data?.message || err.message));
    } finally {
      setSavePieceLoading(false);
    }
  };

  const handleDeletePiece = () => {
    Modal.confirm({
      title: '确认删除本条题目吗？',
      content: '删除后，题目将无法恢复。',
      okText: '确认',
      cancelText: '返回',
      onOk: () => {
        setPreviewList(previewList.filter(item => item.id !== currentItem.id));
        setCheckedKeys(checkedKeys.filter(key => key !== currentItem.id));
        message.success('题目已删除');
        setDrawerVisible(false);
        setCurrentItem(null);
        previewForm.resetFields();
      }
    });
  };

  // 全选/取消全选
  const handleCheckAll = (e) => {
    if (e.target.checked) {
      setCheckedKeys(previewList.map((item) => item.id));
    } else {
      setCheckedKeys([]);
    }
  };

  const handleClose = () => {
    setShowPreview(false);
    setPreviewList([]);
    setCheckedKeys([]);
    settingForm.resetFields();
    previewForm.resetFields();
    onCancel();
  };

  const SettingCard = () => (
    <Card style={{ flex: 2 }}>
      <Space>
        <img src={AILogo} alt="AI Logo" style={{ width: 20, height: 20, marginTop: 5 }} />
        <b className="agm-card-title">AI生成试题</b>
      </Space>
      <Form form={settingForm} style={{ marginTop: 15 }}>
        <Form.Item
          name="type"
          label="题型"
          rules={[{ required: true, message: '请选择题型' }]}
          layout="horizontal"
          style={{ width: '44%', marginRight: '2%' }}
        >
          <Select placeholder="请选择...">
            {QUESTION_TYPES.map((item) => (
              <Option key={item.value} value={item.value}>
                <span style={{ fontSize: '14.5px' }}>{item.label}</span>
              </Option>
            ))}
          </Select>
        </Form.Item>

        <Form.Item
          name="difficulty"
          label="难度"
          rules={[{ required: true, message: '请选择难度' }]}
          layout="horizontal"
          style={{ display: 'inline-block', width: '44%', marginRight: '2%' }}
        >
          <Select placeholder="请选择...">
            {DIFFICULTY_LEVELS.map((item) => (
              <Option key={item.value} value={item.value}>
                <span style={{ fontSize: '14.5px' }}>{item.label}</span>
              </Option>
            ))}
          </Select>
        </Form.Item>

        <Form.Item
          name="count"
          label="题目数量"
          rules={[{ required: true, message: '请选择数量' }]}
          layout="horizontal"
          style={{ display: 'inline-block', width: '52%' }}
        >
          <Select placeholder="请选择...">
            {[...Array(10).keys()].map((num) => (
              <Option key={num + 1} value={num + 1}>
                <span style={{ fontSize: '14.5px' }}>{num + 1}</span>
              </Option>
            ))}
          </Select>
        </Form.Item>

        <Form.Item
          name="language"
          label="语言"
          layout="horizontal"
          style={{ display: 'inline-block', width: '95%', marginLeft: '11px' }}
        >
          <Select mode="multiple" placeholder="请选择编程语言，为空则语言不限">
            {LANGUAGE_TYPES.map((item) => (
              <Option key={item.value} value={item.value}>
                <span style={{ fontSize: '14.5px' }}>{item.label}</span>
              </Option>
            ))}
          </Select>
        </Form.Item>

        <Form.Item
          name="additional_requirements"
          label="补充要求"
          layout="horizontal"
          style={{ width: '95%', marginLeft: '11px' }}
        >
          <TextArea
            rows={3}
            placeholder="可以输入补充的出题要求，例如：题目要包含数组操作、需要考察递归等"
          />
        </Form.Item>

        <Form.Item style={{ textAlign: 'center', marginTop: 50 }}>
          <Button type="primary" onClick={handleGenerate} loading={loading}>
            生成并预览题库
          </Button>
        </Form.Item>
      </Form>
    </Card>
  );

  const EmptyPreviewCard = () => (
    <Card style={{ flex: 3, display: 'flex', justifyContent: 'center', alignItems: 'center' }}>
      <div className="agm-ai-text">AI生成区域</div>
    </Card>
  );

  const PreviewCard = () => (
    <Card style={{ flex: 3 }}>
      <Space>
        <RightOutlined style={{ marginRight: '-5px', color: '#1890ff' }} />
        <b className="agm-card-title">题目预览</b>
        {loading && <span style={{ color: '#1890ff', fontSize: '14px' }}>正在生成中...</span>}
      </Space>
      <Card className="agm-preview-list">
        {previewList.map((item, index) => {
          return (
          <Card
            key={item.id}
            type="inner"
            style={{
              marginTop: 10,
              marginBottom: 10,
              paddingBottom: 8,
              width: '99%',
              maxWidth: '70vh',
              animation: 'slideIn 0.3s ease-out',
            }}
            hoverable={true}
            title={
              <div style={{ display: 'flex', gap: '3px', alignItems: 'center' }}>
                <Checkbox
                  disabled={loading}
                  style={{ transform: 'scale(0.85)' }}
                  checked={checkedKeys.includes(item.id)}
                  onChange={(e) => {
                    const newCheckedKeys = e.target.checked
                      ? [...checkedKeys, item.id]
                      : checkedKeys.filter((key) => key !== item.id);
                    setCheckedKeys(newCheckedKeys);
                  }}
                />
                <span style={{ whiteSpace: 'pre-wrap' }}>
                  {`${index + 1}. ${item.title}`}
                </span>
              </div>
            }
            extra={
              <span
                onClick={() => openDrawer(item)}
                style={{
                  marginLeft: '10px',
                  cursor: 'pointer',
                  color: '#1890ff',
                }}
              >
                预览详情
              </span>
            }
          >
            <span style={{ padding: '0', margin: '0px', marginBottom: '6px', whiteSpace: 'pre-wrap' }}>
              {item.content?.length > 150 ? item.content.slice(0, 150) + '...' : item.content}
            </span>
            {(item.type === '单选题' || item.type === '多选题') && (
              <>
                <hr
                  style={{
                    margin: '6px 0',
                    border: 'none',
                    height: '1px',
                    backgroundColor: '#e8e8e8',
                    borderColor: '#e8e8e8',
                  }}
                />
                <span style={{ padding: '0', margin: '0', whiteSpace: 'pre-wrap' }}>
                  A: {(item.option_a || '').slice(0, 50)}
                </span>
                <br />
                <span style={{ padding: '0', margin: '0', whiteSpace: 'pre-wrap' }}>
                  B: {(item.option_b || '').slice(0, 50)}
                </span>
                <br />
                <span style={{ padding: '0', margin: '0', whiteSpace: 'pre-wrap' }}>
                  C: {(item.option_c || '').slice(0, 50)}
                </span>
                <br />
                <span style={{ padding: '0', margin: '0', whiteSpace: 'pre-wrap' }}>
                  D: {(item.option_d || '').slice(0, 50)}
                </span>
              </>
            )}
          </Card>
          );
        })}
        {loading && (
          <Card
            type="inner"
            style={{
              marginTop: 10,
              marginBottom: 10,
              paddingBottom: 8,
              width: '99%',
              maxWidth: '70vh',
            }}
            loading={true}
          />
        )}
      </Card>

      <Checkbox
        disabled={loading}
        onChange={handleCheckAll}
        checked={checkedKeys.length === previewList.length && previewList.length > 0 && !loading}
        indeterminate={checkedKeys.length > 0 && checkedKeys.length < previewList.length}
        style={{ marginLeft: '23px', transform: 'scale(0.9)', marginTop: '10px' }}
      >
        全选，已选{loading ? '_' : checkedKeys.length}题，共{loading ? '_' : previewList.length}题
      </Checkbox>

      <Space style={{ marginLeft: '8px', marginTop: '5px' }}>
        <Button color="red" variant="outlined" onClick={handleClose}>
          取消
        </Button>
        <Button disabled={loading} onClick={handleGenerate}>
          <RedoOutlined />
          重新生成
        </Button>
        <Button disabled={loading} type="primary" loading={saveLoading} onClick={handleSubmit}>
          保存到题库
        </Button>
      </Space>

      <Drawer
        title={currentItem ? `题目详情 - ${previewList.findIndex(q => q.id === currentItem.id) + 1}` : "题目详情"}
        placement="right"
        closable={true}
        onClose={closeDrawer}
        open={drawerVisible}
        width={450}
        extra={
          <Space>
            <Button color="red" variant="outlined" onClick={handleDeletePiece}>删除</Button>
            <Button type="primary" onClick={handleSubmitPiece} loading={savePieceLoading}>
              保存修改
            </Button>
          </Space>
        }
      >
        <QuestionForm form={previewForm} />
      </Drawer>
    </Card>
  );

  return (
    <Modal
      className="agm-modal"
      open={visible}
      onCancel={handleClose}
      width={1000}
      footer={null}
      centered
    >
      <div className="agm-content-div">
        <SettingCard />
        {showPreview ? <PreviewCard /> : <EmptyPreviewCard />}
      </div>
    </Modal>
  );
};

export default AIGenerateModal;
