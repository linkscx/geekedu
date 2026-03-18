import { Menu, Space, message, Row, Col, Input, Pagination } from 'antd';
import { useState, useEffect } from 'react';
import { SearchOutlined, CloseOutlined } from '@ant-design/icons';
import React from 'react';
import api from '../../utils/api';
import CourseCard from '../../components/CourseCard';
import './index.css'

const CoursesList = () => {
  useEffect(() => {
    // 设置页面标题
    document.title = `课程列表 - GeekEdu`;

    return () => {
      document.title = "GeekEdu在线知识付费平台";
    };
  }, []);

  // 课程列表
  const [courses, setCourses] = useState([]);
  // 菜单项
  const [menuItems, setMenuItems] = useState([]);
  // 类别状态
  const [currentCategory, setCurrentCategory] = useState('0');
  // 搜索关键字
  const [searchValues, setSearchValues] = useState('');
  // 搜索输入框值
  const [input, setInput] = useState('');
  // 分页参数
  const [pagination, setPagination] = useState({
    current: 1,
    pageSize: 20,
    total: 0,
    showSizeChanger: true,
    showQuickJumper: true,
    pageSizeOptions: [5, 10, 20, 50],
    showTotal: (total) => `共 ${total} 条`,
    locale: {
      items_per_page: '条',
      jump_to: '跳至',
      page: '页',
    },
  });

  // 从Session Storage获取当前所选分类
  useEffect(() => {
    const storedCategory = sessionStorage.getItem('currentCategory');
    if (storedCategory) {
      setCurrentCategory(storedCategory);
    }
  }, []);

  // 获取分类列表, 初始化菜单
  useEffect(() => {
    const fetchCategories = async () => {
      try {
        // 调用分类列表接口
        const response = await api.get('/categories');
        // 初始化菜单项
        setMenuItems(
          [{ label: '全部', key: '0' },
          ...response.data.map((category) => ({
            label: category.name,
            key: String(category.id),
          }))]);
      } catch (error) {
        setMenuItems([{ label: '全部', key: '0' }]);
        console.error('获取分类失败:', error);
      }
    };

    fetchCategories();
  }, []);

  const onMenuClick = e => {
    setCurrentCategory(e.key);
    // 将当前所选分类存储到Session Storage
    sessionStorage.setItem('currentCategory', e.key);
  };

  // 加载课程列表
  const loadCourses = async () => {
    try {
      // 调用课程列表接口
      const params = {
        page: pagination.current,
        page_size: pagination.pageSize,
        keywords: searchValues,
        category_id: parseInt(currentCategory, 10),
      };
      const response = await api.get('/courses/list', { params });
      // 设置课程列表和分页总数
      if (response.data.total === 0) {
        message.info('未找到相关课程');
        setCourses([]);
        setPagination({ ...pagination, total: 0 });
        return;
      }
      setCourses(response.data.courses.map((item) => ({
        ...item,
        url: "/course-detail/" + item.id,
      })));
      setPagination({ ...pagination, total: response.data.total });
    } catch (err) {
      message.error('加载课程失败');
    }
  };

  // 首次加载+参数变化时重新加载
  useEffect(() => {
    loadCourses();
  }, [pagination.current, pagination.pageSize, currentCategory, searchValues]);

  // 搜索
  const handleSearch = (value) => {
    setSearchValues(value.trim());
    setPagination({ ...pagination, current: 1 }); // 重置到第一页
  };

  const handleInputChange = (e) => {
    setInput(e.target.value);
  };

  return (<>
    <Space orientation="vertical" size={16} className='w-full'>
      {/* 分类 */}
      <div className='flex items-center gap-5 w-full'>
        <p className='text-2xl font-bold'>
          课程列表
        </p>
        <div className="divider"></div>
        <Menu
          onClick={onMenuClick} selectedKeys={[currentCategory]} mode="horizontal"
          items={menuItems} className="custom-menu flex-1"
        />

        {/* 搜索框 */}
        <div className="flex-1 pl-4">
          <Input
            id="search-input"
            placeholder="请输入查询关键字，多个关键字以空格分隔"
            value={input}
            onChange={handleInputChange}
            // 搜索按钮
            prefix={<SearchOutlined className="cursor-pointer mr-1"
              onClick={() => {
                handleSearch(input);
              }}
            />}
            // 重置按钮
            suffix={input.trim() && <CloseOutlined
              className="cursor-pointer ml-1 text-gray-600"
              onClick={() => {
                setInput('');
                handleSearch('');
              }}
            />}
            onPressEnter={() => handleSearch(input)}
            className='w-full'
          />
        </div>
      </div>

      {/* 课程列表 */}
      <div className='w-full mx-4 my-1'>
        <Row gutter={[16, 24]} className="w-full">
          {courses.map((item) => (
            <Col
              key={item.id}
              span={4.8}
            >
              <CourseCard item={item} />
            </Col>
          ))}
        </Row>
      </div>

      {/* 页码 */}
      <div className='flex justify-center pr-4'>
        <Pagination
          {...pagination}
          onChange={(page, pageSize) => {
            console.log('page, pageSize', page, pageSize);
            setPagination({ ...pagination, current: page, pageSize: pageSize });
          }}
          showQuickJumper
        />
      </div>
    </Space >
  </>);
}

export default CoursesList;