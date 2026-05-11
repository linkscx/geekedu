import { useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { Table, Button, Space, message, Modal, Card, Tag, Breadcrumb } from 'antd';
import { PlusOutlined, EditOutlined, DeleteOutlined, RobotOutlined, LeftOutlined } from '@ant-design/icons';
import api from '../../utils/api';
import AIGenerateModal from '../../components/AIGenerateModal';
import QuestionModal from '../../components/QuestionModal';

const AdminQuestions = () => {
  const { course_id } = useParams();
  const navigate = useNavigate();
  const [questions, setQuestions] = useState([]);
  const [loading, setLoading] = useState(false);
  const [showAIModal, setShowAIModal] = useState(false);
  const [showQuestionModal, setShowQuestionModal] = useState(false);
  const [editingQuestion, setEditingQuestion] = useState(null);
  const [courseTitle, setCourseTitle] = useState('');

  useEffect(() => {
    if (course_id) {
      fetchCourseInfo();
      fetchQuestions(course_id);
    }
  }, [course_id]);

  const fetchCourseInfo = async () => {
    try {
      const response = await api.get(`/courses/detail/${course_id}`);
      if (response.data) {
        setCourseTitle(response.data.title);
      }
    } catch (err) {
      console.error('获取课程信息失败:', err);
    }
  };

  const fetchQuestions = async (courseId) => {
    setLoading(true);
    try {
      const response = await api.get('/admin/questions', {
        params: {
          course_id: courseId,
          page: 1,
          page_size: 100,
        },
      });
      if (response.data) {
        setQuestions(response.data.questions || []);
      }
    } catch (err) {
      console.error('获取题目列表失败:', err);
      message.error('获取题目列表失败');
    } finally {
      setLoading(false);
    }
  };

  const handleDelete = (id) => {
    Modal.confirm({
      title: '确认删除',
      content: '确定要删除这道题目吗？',
      okText: '确认',
      cancelText: '取消',
      onOk: async () => {
        try {
          await api.delete(`/admin/questions/${id}`);
          message.success('删除成功');
          fetchQuestions(course_id);
        } catch (err) {
          message.error('删除失败: ' + (err.response?.data?.message || err.message));
        }
      },
    });
  };

  const handleEdit = (record) => {
    setEditingQuestion(record);
    setShowQuestionModal(true);
  };

  const handleCreate = () => {
    setEditingQuestion(null);
    setShowQuestionModal(true);
  };

  const handleQuestionSuccess = () => {
    setShowQuestionModal(false);
    setEditingQuestion(null);
    fetchQuestions(course_id);
  };

  const columns = [
    {
      title: '题目标题',
      dataIndex: 'title',
      key: 'title',
      width: 200,
    },
    {
      title: '题目内容',
      dataIndex: 'content',
      key: 'content',
      ellipsis: true,
      render: (text) => (
        <div style={{ maxWidth: 300, overflow: 'hidden', textOverflow: 'ellipsis' }}>
          {text}
        </div>
      ),
    },
    {
      title: '类型',
      dataIndex: 'type',
      key: 'type',
      width: 100,
      render: (type) => {
        const colorMap = {
          单选题: 'blue',
          多选题: 'green',
          编程题: 'orange',
        };
        return <Tag color={colorMap[type] || 'default'}>{type}</Tag>;
      },
    },
    {
      title: '语言',
      dataIndex: 'language',
      key: 'language',
      width: 150,
      render: (languages) => (
        <div>
          {languages && languages.length > 0
            ? languages.map((lang) => (
                <Tag key={lang} style={{ marginBottom: 4 }}>
                  {lang}
                </Tag>
              ))
            : '-'}
        </div>
      ),
    },
    {
      title: '操作',
      key: 'action',
      width: 150,
      render: (_, record) => (
        <Space size="small">
          <Button
            type="link"
            icon={<EditOutlined />}
            onClick={() => handleEdit(record)}
            size="small"
          >
            编辑
          </Button>
          <Button
            type="link"
            danger
            icon={<DeleteOutlined />}
            onClick={() => handleDelete(record.id)}
            size="small"
          >
            删除
          </Button>
        </Space>
      ),
    },
  ];

  return (
    <div style={{ padding: '24px' }}>
      <Breadcrumb style={{ marginBottom: 16 }}>
        <Breadcrumb.Item>
          <a onClick={() => navigate('/admin')}>
            <LeftOutlined /> 我发布的课程
          </a>
        </Breadcrumb.Item>
        <Breadcrumb.Item>题目管理</Breadcrumb.Item>
      </Breadcrumb>

      <Card>
        <div style={{ marginBottom: 16, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <h2 style={{ margin: 0 }}>
            {courseTitle ? `《${courseTitle}》的题目管理` : '题目管理'}
          </h2>
          <Space>
            <Button
              type="default"
              icon={<PlusOutlined />}
              onClick={handleCreate}
            >
              创建题目
            </Button>
            <Button
              type="primary"
              icon={<RobotOutlined />}
              onClick={() => setShowAIModal(true)}
            >
              AI生成题目
            </Button>
          </Space>
        </div>

        <Table
          columns={columns}
          dataSource={questions}
          rowKey="id"
          loading={loading}
          pagination={{
            pageSize: 10,
            showTotal: (total) => `共 ${total} 道题目`,
          }}
        />
      </Card>

      <AIGenerateModal
        visible={showAIModal}
        onCancel={() => setShowAIModal(false)}
        onSuccess={() => {
          setShowAIModal(false);
          fetchQuestions(course_id);
        }}
        courseId={parseInt(course_id)}
      />

      <QuestionModal
        visible={showQuestionModal}
        onCancel={() => {
          setShowQuestionModal(false);
          setEditingQuestion(null);
        }}
        onSuccess={handleQuestionSuccess}
        editRecord={editingQuestion}
        courseId={parseInt(course_id)}
      />
    </div>
  );
};

export default AdminQuestions;
