import React, { useState, useEffect } from 'react';
import { Table, message, Spin } from 'antd';
import { Link } from 'react-router-dom';
import api from '../../utils/api';

const MyCourses = () => {
  const [courses, setCourses] = useState([]);
  const [loading, setLoading] = useState(true);
  const PermanentExpiration = new Date('0001-01-01T08:05:43');

  useEffect(() => {
    const fetchPurchasedCourses = async () => {
      try {
        setLoading(true);
        const response = await api.get('/courses/purchased');
        if (response && response.data) {
          if (response.data.courses && response.data.expires_at) {
            setCourses(response.data.courses.map((course, index) => ({
              ...course,
              expiresAt: new Date(response.data.expires_at[index])
            })));
          } else {
            message.info('暂无已购课程');
          }
        }
      } catch (error) {
        message.error('获取已购课程失败');
        console.error('获取已购课程失败:', error);
      } finally {
        setLoading(false);
      }
    };

    fetchPurchasedCourses();
  }, []);

  const formatExpiryDate = (expiresAt) => {
    if (expiresAt.getTime() === PermanentExpiration.getTime()) {
      return <span className='text-green-700'>永久有效</span>;
    }
    return <span className='text-orange-600'>{expiresAt.toLocaleString('zh-CN')}</span>;
  };

  const columns = [
    {
      title: '课程标题',
      dataIndex: 'title',
      key: 'title',
      render: (text, record) => (
        <Link to={`/course-detail/${record.id}`} style={{ color: '#1890ff' }}>
          {text}
        </Link>
      ),
    },
    {
      title: '课程描述',
      dataIndex: 'description',
      key: 'description',
      width: 600,
    },
    {
      title: '到期时间',
      dataIndex: 'expiresAt',
      key: 'expiresAt',
      render: (expiresAt) => formatExpiryDate(expiresAt),
    },
  ];

  return (
    <div>
      <div className='mb-4'>
        <span className='text-2xl font-bold mr-6'>
          已购买的课程
        </span>
      </div>
      {loading ? (
        <Spin size="large" style={{ margin: '100px 0' }} />
      ) : (
        <Table
          columns={columns}
          dataSource={courses}
          rowKey="id"
          pagination={{
            total: courses.length,
            pageSize: 10,
          }}
        />
      )}
    </div>
  );
};

export default MyCourses;