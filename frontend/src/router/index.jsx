import { createBrowserRouter, RouterProvider, Navigate, Outlet } from 'react-router-dom';
import { useState, useEffect } from 'react';
import { useParams } from 'react-router-dom';
import { Spin } from 'antd';

import App from '../App';
import Login from '../pages/Login';
import Register from '../pages/Register';
import NotFound from '../pages/NotFound';
import CoursesList from '../pages/Courses';
import CourseDetail from '../pages/CourseDetail';
import Payment from '../pages/Payment';
import MyPublished from '../pages/MyPublished';
import MyCourses from '../pages/MyCourses';
import AdminQuestions from '../pages/AdminQuestions';
import api from '../utils/api';

// 受保护的路由组件
const ProtectedRoute = ({ children }) => {
  const [isChecking, setIsChecking] = useState(true);
  const [isLoggedIn, setIsLoggedIn] = useState(false);

  useEffect(() => {
    const checkAuth = async () => {
      try {
        // 调用鉴权接口验证登录状态
        const response = await api.get('/user/profile');
        if (!response || !response.data) {
          throw new Error('登录状态校验失败');
        }
        localStorage.setItem('userInfo', JSON.stringify({
          userID: response.data.id,
          userName: response.data.username,
          email: response.data.email,
          role: response.data.role,
          loginTime: response.data.last_login_time,
        }));
        setIsLoggedIn(true);
      } catch {
        setIsLoggedIn(false);
      } finally {
        setIsChecking(false);
      }
    };

    checkAuth();
  }, []);

  // 检查中时显示全屏加载
  if (isChecking) {
    return (
      <Spin size="large" />
    );
  }

  // 未登录则重定向到登录页
  if (!isLoggedIn) {
    return <Navigate to="/login" />;
  }

  return <>{children}</>;
};

const AdminRoute = ({ children }) => {
  // 从本地缓存读取角色信息，判断是否为管理员
  const userInfo = localStorage.getItem('userInfo');
  if (!userInfo) {
    return <Navigate to="/login" replace />;
  }
  const isAdmin = JSON.parse(userInfo).role === 1;

  // 非管理员 → 跳404；是管理员 → 渲染页面
  return isAdmin ? children : <NotFound />;
};

// 占位组件
const Developing = (props) => {
  return (
    <div className="p-4">
      <p>{props.msg} 页面，正在开发中...</p>
    </div>
  );
};

// 路由配置（完全保留原嵌套结构、鉴权规则）
const router = createBrowserRouter([
  //! 公开路由（无需登录）
  { index: true, element: <Navigate to="/courses" replace /> },
  { path: '/login', element: <Login /> },
  { path: '/register', element: <Register /> },
  {
    path: '/courses',
    element: (
      <App />
    ),
    children: [
      { index: true, element: <CoursesList /> },
    ],
  },
  // 受保护的主路由（嵌套路由，需要登录）
  {
    path: '/',
    element: (
      <ProtectedRoute>
        <App />
      </ProtectedRoute>
    ),
    children: [
      { path: 'my-courses', element: <MyCourses /> },
      { path: 'course-detail/:course_id', element: <CourseDetail /> },
      { path: 'payment/:order_number', element: <Payment /> },

      //! 需要管理员权限的路由
      {
        path: 'admin',
        element: (
          <AdminRoute>
            <Outlet />
          </AdminRoute>
        ),
        children: [
          {
            index: true, element: <MyPublished />
          },
          {
            path: 'questions/:course_id', element: <AdminQuestions />
          },
        ]
      },

      //! 兜底路由
      { path: '*', element: <NotFound /> },
    ],
  },
]);

export default function Router() {
  return <RouterProvider router={router} />;
}