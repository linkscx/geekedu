import React, { useState, useEffect } from 'react';
import { PlusOutlined, EditOutlined } from '@ant-design/icons';
import { Button, Table, message } from 'antd';
import { useNavigate } from 'react-router-dom';
import CreateOrEditCourseModal from '../../components/CreateOrEditCourseModal';
import api from '../../utils/api';

const MyPublished = () => {
  const navigate = useNavigate();
  const [showModal, setShowModal] = useState(false);
  const [originCourseID, setOriginCourseID] = useState(0);
  const [courses, setCourses] = useState([]);

  useEffect(() => {
    // 设置页面标题
    document.title = `我的发布课程 - GeekEdu`;

    return () => {
      document.title = "GeekEdu在线知识付费平台";
    };
  }, []);

  useEffect(() => {
    const loadMyPublishedCourses = async () => {
      try {
        const response = await api.get('/admin/courses/my-published');
        setCourses(response.data.courses || []);
      } catch (error) {
        message.error('获取用户发布的课程失败');
        console.error('获取用户发布的课程失败:', error);
      }
    };
    loadMyPublishedCourses();
  }, []);

  const handleShowCreateModal = () => {
    setOriginCourseID(0);
    setShowModal(true);
  };

  const handleShowEditModal = (courseID) => {
    setOriginCourseID(courseID);
    setShowModal(true);
  };

  const handleCloseModal = () => {
    setShowModal(false);
    setOriginCourseID(0);
  };

  const handleDeleteCourse = async (courseID) => {
    try {
      await api.delete(`/admin/courses/${courseID}`);
      setCourses(courses.filter(course => course.id !== courseID));
      message.success('课程删除成功');
    } catch (error) {
      message.error('删除课程失败');
      console.error('删除课程失败:', error);
    }
  };

  const columns = [
    {
      title: '课程标题',
      dataIndex: 'title',
      key: 'title',
      // 点击进入课程详情
      render: (title, record) => (
        <a href={`/course-detail/${record.id}`} target="_blank" rel="noopener noreferrer">
          {title}
        </a>
      ),
    },
    {
      title: '课程描述',
      width: 600,
      dataIndex: 'description',
      key: 'description',
    },
    {
      title: '操作',
      key: 'action',
      render: (_, record) => (
        <div>
          <Button
            type="primary"
            style={{ marginRight: 8 }}
            onClick={() => handleShowEditModal(record.id)}
          >
            编辑
          </Button>
          <Button
            danger
            style={{ marginRight: 8 }}
            onClick={() => {
              if (window.confirm('确定删除这门课程吗？')) { // 二次确认
                handleDeleteCourse(record.id);
              }
            }}
          >
            删除
          </Button>
          <Button
            icon={<EditOutlined />}
            onClick={() => navigate(`/admin/questions/${record.id}`)}
          >
            管理题目
          </Button>
        </div>
      ),
    },
  ];

  return (
    <div>
      <div className='mb-4'>
        <span className='text-2xl font-bold mr-6'>
          我发布的课程
        </span>
        <Button type="primary" onClick={handleShowCreateModal}>
          <PlusOutlined /> 创建课程
        </Button>
      </div>

      <div className='px-4 py-2'>
        <Table
          columns={columns}
          dataSource={courses}
          pagination={{
            total: courses.length,
            pageSize: 10,
          }}
          rowKey="id"
        />
      </div>

      <CreateOrEditCourseModal
        visible={showModal}
        onCancel={handleCloseModal}
        originCourseID={originCourseID}
      />
    </div>
  );
};

export default MyPublished;
