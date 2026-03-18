import React, { useState, useEffect } from 'react';
import { Form, Input, Upload, Button, message, Select, Card, Space, InputNumber, Checkbox, Typography, Spin, Modal } from 'antd';
import { UploadOutlined, InboxOutlined, UpOutlined, DownOutlined, DeleteOutlined } from '@ant-design/icons';
import { useNavigate } from 'react-router-dom';
import api from '../../utils/api';
import { parallelLimit } from '../../utils/parallel';
import _ from 'lodash';
import './index.css';

const { Text } = Typography;
const { TextArea } = Input;
const { Dragger } = Upload;
const CreateOrEditCourseModal = ({ visible, onCancel, originCourseID }) => {
  const [form] = Form.useForm();
  const [loading, setLoading] = useState(false);
  const [uploading, setUploading] = useState(false);
  const [categories, setCategories] = useState([]);
  const [selectedPaymentMethods, setSelectedPaymentMethods] = useState(['monthly', 'yearly', 'lifetime']);
  const [videos, setVideos] = useState([]);
  const [coverImage, setCoverImage] = useState(null);
  const [initialValues, setInitialValues] = useState(null);
  const [needUploadImage, setNeedUploadImage] = useState(false);
  const [needUploadVideos, setNeedUploadVideos] = useState(false);
  const [originVideoUIDs, setOriginVideoUIDs] = useState([]);
  const navigate = useNavigate();

  useEffect(() => {
    // 加载课程分类
    const loadCategories = async () => {
      try {
        const response = await api.get('/categories');
        setCategories(response.data || []);
      } catch (err) {
        message.error('加载课程分类失败');
      }
    };
    loadCategories();
  }, []);

  // 获取视频时长
  const getVideoDuration = (url) => {
    return new Promise((resolve, reject) => {
      const video = document.createElement('video');
      video.preload = 'metadata';
      video.onloadedmetadata = () => {
        resolve(video.duration);
      };
      video.onerror = () => {
        reject(new Error('无法获取视频时长'));
      };
      video.src = url;
    });
  };

  // 根据新建/编辑模式设置表单初始值
  useEffect(() => {
    const loadCourseDetail = async (course_id) => {
      try {
        const courseResponse = await api.get(`/courses/detail/${course_id}`);
        const categoryResponse = await api.get(`/admin/categories/by-course/${course_id}`);
        const videoResponse = await api.get('/video', {
          params: {
            course_id: parseInt(course_id),
          },
        });
        if (form) {
          // 设置普通字段值
          form.setFieldsValue({
            title: courseResponse.data.title,
            description: courseResponse.data.description,
            categories: categoryResponse.data.category_ids,
            paymentMethods: courseResponse.data.payment_methods,
            monthly_price: courseResponse.data.price_monthly,
            yearly_price: courseResponse.data.price_yearly,
            lifetime_price: courseResponse.data.price_lifetime,
          });
          setSelectedPaymentMethods(courseResponse.data.payment_methods);
          // 设置封面预览(不需要保存到表单)
          setCoverImage({
            url: courseResponse.data.cover_image,
            name: "cover.png"
          });

          // 获取视频相关信息
          const videoNames = courseResponse.data.video_name.split(',');
          const videoUIDs = courseResponse.data.video_uid.split(',');
          const videoSuffixs = courseResponse.data.video_suffix.split(',');
          const videoURLs = videoResponse.data.file_name_to_url;

          // 获取所有视频时长
          const durationPromises = videoUIDs.map(async (item, index) => {
            const duration = await getVideoDuration(videoURLs[`${item}.${videoSuffixs[index]}`]);
            return duration;
          });

          // 等待所有Promise完成
          Promise.all(durationPromises).then(videoDurations => {
            // 设置视频预览(不需要保存到表单)
            setVideos(
              videoNames.map((_, index) => ({
                uid: videoUIDs[index],
                name: videoNames[index],
                suffix: videoSuffixs[index],
                url: videoURLs[`${videoUIDs[index]}.${videoSuffixs[index]}`],
                duration: videoDurations[index],
              }))
            );
            // 记录原始视频UID
            setOriginVideoUIDs(videoUIDs);
          }).catch(error => {
            console.error('获取视频时长失败:', error);
          });
        }
      } catch (err) {
        message.error('加载课程详情失败');
      } finally {
        setLoading(false);
      }
    };

    if (visible) {
      setLoading(true);
      if (originCourseID !== 0) {
        setNeedUploadImage(false);
        setNeedUploadVideos(false);
        loadCourseDetail(originCourseID);
      } else {
        setNeedUploadImage(true);
        setNeedUploadVideos(true);
        setCoverImage(null);
        setVideos([]);
        setSelectedPaymentMethods(['monthly', 'yearly', 'lifetime']);
        setLoading(false);
      }
    }
  }, [visible, originCourseID]);

  useEffect(() => {
    // 保存表单初始值, 用于检查表单是否有修改
    if (visible && !loading && form) {
      setInitialValues(form.getFieldsValue());
    }
  }, [visible, loading, form]);

  // 比较当前表单值与初始值
  const checkFormChanges = () => {
    const currentValues = form.getFieldsValue();
    return !_.isEqual(initialValues, currentValues);
  };

  // 处理支付方式选择
  const handlePaymentMethodChange = (checkedValues) => {
    setSelectedPaymentMethods(checkedValues);
  };

  // 处理封面图片选择
  const handleCoverSelect = (info) => {
    setNeedUploadImage(true);
    const file = info.file;
    const isImage = file.type.startsWith('image/');
    const isAllowedType = ['image/jpeg', 'image/jpg', 'image/png'].includes(file.type);

    if (!isImage || !isAllowedType) {
      message.error('只支持上传 jpg、jpeg、png 格式的图片文件！');
      return;
    }

    // 创建图片URL用于预览
    const imageUrl = URL.createObjectURL(file);
    setCoverImage({
      file,
      url: imageUrl,
      name: file.name
    });

    // 更新表单值
    form.setFieldsValue({ cover: file });
  };

  // 移除封面图片
  const removeCoverImage = () => {
    setNeedUploadImage(true);
    setCoverImage(null);
    form.setFieldsValue({ cover: null });
  };

  // 处理视频文件选择
  const handleVideoSelect = async (info) => {
    setNeedUploadVideos(true);
    if (info.fileList) {
      // 收集所有需要处理的文件
      const newFiles = info.fileList.filter(file => file.originFileObj);

      // 并行获取所有视频的时长信息
      const newVideosPromises = newFiles.map(async file => {
        const duration = await getVideoDuration(URL.createObjectURL(file.originFileObj));
        const sizeInMB = (file.size / (1024 * 1024)).toFixed(2);
        return {
          uid: file.uid,
          // 替换原始文件名中的英文逗号为中文逗号, 因为数据库中用英文逗号分隔视频名
          name: file.name.replace(/,/g, '，').split('.')[0], // 去掉扩展名
          suffix: file.name.split('.').pop(),                // 保留文件扩展名
          sizeInMB: sizeInMB,
          duration: duration,
          file: file.originFileObj,
          status: 'selected'
        };
      });

      // 等待所有异步操作完成
      const newVideos = await Promise.all(newVideosPromises);

      // 一次性更新状态
      setVideos(prev => [...prev, ...newVideos]);
    }
  };

  // 重新排序视频
  const reorderVideo = (fromIndex, toIndex) => {
    setNeedUploadVideos(true);
    const result = [...videos];
    const [removed] = result.splice(fromIndex, 1);
    result.splice(toIndex, 0, removed);
    setVideos(result);
  };

  // 重命名视频
  const renameVideo = (uid, newName) => {
    setNeedUploadVideos(true);
    // 过滤掉英文逗号
    const filteredName = newName.replace(/,/g, '，');
    setVideos(prev => {
      return prev.map(video =>
        video.uid === uid ? {
          ...video, name: filteredName
        } : video
      );
    });
  };

  // 删除视频
  const deleteVideo = (uid) => {
    setNeedUploadVideos(true);
    setVideos(prev => {
      return prev.filter(video => video.uid !== uid);
    });
  };

  // 视频选择框配置
  const videoUploadProps = {
    name: 'video-dragger',
    multiple: false,
    accept: '.mp4,.avi,.mov',
    beforeUpload: () => false,
    onChange: handleVideoSelect,
    fileList: [] // 清空文件列表，使用自定义的状态管理
  };

  // 定义单个视频上传任务函数
  const uploadSingleVideo = async (video, courseID) => {
    const videoPresignedResponse = await api.post(`/admin/courses/init-multipart-upload/${courseID}`, {
      file_name: video.uid + '.' + video.suffix, // 加上扩展名
      file_size: video.file.size,
      content_type: video.file.type,
    });
    const uploadID = videoPresignedResponse.data.upload_id;
    const parts = videoPresignedResponse.data.parts;

    // 分片上传
    // 获取环境变量中的分片大小, 在.env文件中配置
    const PART_SIZE = Number(import.meta.env.VITE_OSS_UPLOAD_PARTSIZE);

    // 串行上传分片
    for (const part of parts) {
      const partIndex = part.part_number - 1;
      const start = partIndex * PART_SIZE;
      const end = Math.min(start + PART_SIZE, video.file.size);
      const partData = new File([video.file.slice(start, end)],
        `${video.uid}_part${partIndex + 1}.${video.suffix}`
      );

      const uploadVideoResponse = await fetch(part.url, {
        method: 'PUT',
        body: partData,
        headers: {}, // 分片上传不需要额外的headers
      });
      if (uploadVideoResponse.status !== 200) {
        throw new Error(`视频${video.name}上传视频分片 ${partIndex + 1} 失败`);
      }
    }

    //TODO 每个上传分片成功后, 通知服务器完成分片上传并进行分片合并
    await api.put(`/admin/courses/complete-multipart-upload/${courseID}`, {
      upload_id: uploadID,
      file_name: video.uid + '.' + video.suffix,
      video_name: video.name,
    });
  };

  // 新建课程
  const onCreate = async (values) => {
    try {
      //! 上传课程信息到服务器
      //TODO 创建课程请求
      const createCourseResponse = await api.post('/admin/courses', {
        title: values.title,
        description: values.description,
        payment_methods: values.paymentMethods,
        price_monthly: values.monthly_price || 0,
        price_yearly: values.yearly_price || 0,
        price_lifetime: values.lifetime_price || 0,
      });
      const courseID = createCourseResponse.data.id;

      //TODO 创建分类关联
      await api.put(`/admin/courses/bind-categories/${courseID}`, {
        category_ids: values.categories,
      });

      //TODO 获取OSS预签名上传URL
      const fileName = "cover." + coverImage.name.split(".")[1]; // cover.*
      const presignedResponse = await api.post(`/admin/courses/init-upload/${courseID}`, {
        file_name: fileName,
        content_type: coverImage.file.type,
      });
      const imgUploadUrl = presignedResponse.data.url;

      //TODO 上传封面图片到OSS
      const uploadImageResponse = await fetch(imgUploadUrl, {
        method: 'PUT',
        body: coverImage.file,
      });
      if (uploadImageResponse.status !== 200) {
        throw new Error('上传封面图片失败');
      }

      //TODO 封面图片上传成功后, 更新课程表里的封面图片URL
      await api.put(`/admin/courses/complete-upload-cover/${courseID}`, {
        file_name: fileName,
      });

      //TODO 并发上传视频分片
      // 设置最大并发数为2
      const MAX_CONCURRENT_UPLOADS = 2;

      // 使用并发控制上传所有视频
      await parallelLimit(videos, MAX_CONCURRENT_UPLOADS, (video) => uploadSingleVideo(video, courseID));

      //TODO 上传所有视频成功后, 更新课程表里的视频URL
      const videoNames = videos.map(video => video.name);
      const videoUIDs = videos.map(video => video.uid);
      const videoSuffixs = videos.map(video => video.suffix);

      const videoNameStr = videoNames.join(',');
      const videoUIDStr = videoUIDs.join(',');
      const videoSuffixStr = videoSuffixs.join(',');

      await api.put(`/admin/courses/update-video-info/${courseID}`, {
        video_uid: videoUIDStr,
        video_name: videoNameStr,
        video_suffix: videoSuffixStr,
      })

      message.success('课程创建成功！');

      //TODO 跳转到课程列表页面
      navigate(`/course-detail/${courseID}`);
    } catch (error) {
      message.error('课程创建失败，请重试');
      console.error('创建课程失败:', error);
    }
  };

  // 更新课程
  const onUpdate = async (values) => {
    try {
      //! 上传课程信息到服务器
      //TODO 更新课程请求
      await api.put(`/admin/courses/${originCourseID}`, {
        title: values.title,
        description: values.description,
        payment_methods: values.paymentMethods,
        price_monthly: values.monthly_price || 0,
        price_yearly: values.yearly_price || 0,
        price_lifetime: values.lifetime_price || 0,
      });

      //TODO 重写绑定分类关联
      await api.put(`/admin/courses/rebind-categories/${originCourseID}`, {
        category_ids: values.categories,
      });

      //TODO 获取OSS预签名上传URL
      if (needUploadImage) {
        const fileName = "cover." + coverImage.name.split(".")[1]; // cover.*
        const presignedResponse = await api.post(`/admin/courses/init-upload/${originCourseID}`, {
          file_name: fileName,
          content_type: coverImage.file.type,
        });
        const imgUploadUrl = presignedResponse.data.url;

        //TODO 上传封面图片到OSS
        const uploadImageResponse = await fetch(imgUploadUrl, {
          method: 'PUT',
          body: coverImage.file,
        });
        if (uploadImageResponse.status !== 200) {
          throw new Error('上传封面图片失败');
        }

        //TODO 封面图片上传成功后, 更新课程表里的封面图片URL
        await api.put(`/admin/courses/complete-upload-cover/${originCourseID}`, {
          file_name: fileName,
        });
      }

      // //TODO 并发上传视频
      if (needUploadVideos) {
        for (const video of videos) {
          if (originVideoUIDs.includes(video.uid)) {
            // 视频已存在, 跳过上传
            continue;
          } else {
            // 视频不存在, 上传新视频
            await uploadSingleVideo(video, originCourseID);
          }
        }
        //TODO 上传所有视频成功后, 更新课程表里的视频URL
        const videoNames = videos.map(video => video.name);
        const videoUIDs = videos.map(video => video.uid);
        const videoSuffixs = videos.map(video => video.suffix);

        const videoNameStr = videoNames.join(',');
        const videoUIDStr = videoUIDs.join(',');
        const videoSuffixStr = videoSuffixs.join(',');

        await api.put(`/admin/courses/update-video-info/${originCourseID}`, {
          video_uid: videoUIDStr,
          video_name: videoNameStr,
          video_suffix: videoSuffixStr,
        })
      }
      message.success('课程更新成功！');

      //TODO 跳转到课程列表页面
      onCancel();
      window.location.reload();
    } catch (error) {
      message.error('课程更新失败，请重试');
      console.error('更新课程失败:', error);
    }
  };

  // 提交表单
  const onFinish = async (values) => {
    setUploading(true);
    if (originCourseID > 0) {
      // 编辑课程
      await onUpdate(values);
    } else {
      // 新建课程
      await onCreate(values);
    }
    setUploading(false);
  };

  return (
    <Modal
      loading={loading}
      open={visible}
      onCancel={() => {
        // 二次确认
        const isFormChanged = checkFormChanges();
        if (isFormChanged) {
          Modal.confirm({
            title: '确认关闭',
            content: '表单内容已修改，确定要关闭吗？未保存的内容将丢失。',
            okText: '确定',
            cancelText: '取消',
            onOk: () => {
              setLoading(true);
              form.resetFields();
              setCoverImage(null);
              setVideos([]);
              setSelectedPaymentMethods([]);
              onCancel();
            },
            onCancel: () => {
              // 取消关闭，不执行任何操作
            }
          });
        } else {
          setLoading(true);
          form.resetFields();
          setCoverImage(null);
          setVideos([]);
          setSelectedPaymentMethods([]);
          onCancel();
        }
      }}
      footer={null}
      width={800}
      centered
    >
      <Spin fullscreen spinning={uploading} tip="上传中..." />
      <Card title={originCourseID > 0 ? '编辑课程' : '发布新课程'} className="create-course-card">
        <Form
          form={form}
          layout="vertical"
          onFinish={onFinish}
          validateTrigger="onSubmit"
        >
          <Form.Item
            name="title"
            label={<Text strong>课程名称</Text>}
            rules={[{ required: true, message: '请输入课程名称' }]}
          >
            <Input placeholder="请输入课程名称" />
          </Form.Item>

          <Form.Item
            name="description"
            label={<Text strong>课程描述</Text>}
            rules={[{ required: true, message: '请输入课程描述' }]}
          >
            <TextArea rows={4} placeholder="请输入课程描述" />
          </Form.Item>

          <Form.Item
            name="categories"
            label={<Text strong>课程分类</Text>}
          >
            <Select
              allowClear
              mode="multiple"
              placeholder="请选择课程分类, 可多选或置空"
              options={categories.map((item) => ({
                value: item.id,
                label: item.name
              }))}
            >
            </Select>
          </Form.Item>

          <Form.Item
            name="paymentMethods"
            label={<Text strong>支付方式</Text>}
            rules={[{
              validator: (_, value) => {
                if (!value || value.length === 0) {
                  return Promise.reject(new Error('请至少选择一种支付方式'));
                }
                return Promise.resolve();
              }
            }]}
            initialValue={['monthly', 'yearly', 'lifetime']}
            htmlFor='pay_monthly'
          >
            <Checkbox.Group
              options={[
                { id: 'pay_monthly', label: '月付', value: 'monthly' },
                { id: 'pay_yearly', label: '年付', value: 'yearly' },
                { id: 'pay_lifetime', label: '永久', value: 'lifetime' }
              ]}
              onChange={handlePaymentMethodChange}
            />
          </Form.Item>

          <Form.Item
            name="priceOptions"
            label={<Text strong>课程价格选项</Text>}
            htmlFor="monthly_price"
          >
            <Space style={{ justifyContent: 'flex-start' }}>
              {selectedPaymentMethods.includes('monthly') && (
                <Form.Item
                  id="monthly_price"
                  name="monthly_price"
                  label="月付价格"
                  rules={[{ required: selectedPaymentMethods.includes('monthly'), message: '请输入月付价格' }]}
                  style={{ marginRight: 24 }}
                >
                  <InputNumber
                    min={0}
                    step={1}
                    formatter={value => `¥ ${value}`.replace(/\B(?=(\d{3})+(?!\d))/g, ',')}
                    parser={value => value ? value.replace(/¥\s?|(,*)/g, '') : 0}
                    style={{ width: 150 }}
                  />
                </Form.Item>
              )}
              {selectedPaymentMethods.includes('yearly') && (
                <Form.Item
                  name="yearly_price"
                  label="年付价格"
                  rules={[{ required: selectedPaymentMethods.includes('yearly'), message: '请输入年付价格' }]}
                  style={{ marginRight: 24 }}
                >
                  <InputNumber
                    min={0}
                    step={1}
                    formatter={value => `¥ ${value}`.replace(/\B(?=(\d{3})+(?!\d))/g, ',')}
                    parser={value => value ? value.replace(/¥\s?|(,*)/g, '') : 0}
                    style={{ width: 150 }}
                  />
                </Form.Item>
              )}
              {selectedPaymentMethods.includes('lifetime') && (
                <Form.Item
                  name="lifetime_price"
                  label="永久价格"
                  rules={[{ required: selectedPaymentMethods.includes('lifetime'), message: '请输入永久价格' }]}
                >
                  <InputNumber
                    min={0}
                    step={1}
                    formatter={value => `¥ ${value}`.replace(/\B(?=(\d{3})+(?!\d))/g, ',')}
                    parser={value => value ? value.replace(/¥\s?|(,*)/g, '') : 0}
                    style={{ width: 150 }}
                  />
                </Form.Item>
              )}
              {selectedPaymentMethods.length === 0 && <p>无</p>}
            </Space>
          </Form.Item>

          <Form.Item
            name="cover"
            label={<Text strong>课程封面</Text>}
            rules={[{ required: needUploadImage, message: '请上传课程封面' }]}
            htmlFor="cover_upload"
          >
            <div>
              <Upload
                id="cover_upload"
                name="file"
                multiple={false}
                accept=".jpg,.jpeg,.png"
                beforeUpload={() => false} // 阻止自动上传
                onChange={handleCoverSelect}
                showUploadList={false}
              >
                <Button icon={<UploadOutlined />}>选择图片</Button>
              </Upload>

              {coverImage && (
                <div style={{ marginTop: 16, display: 'flex', alignItems: 'center' }}>
                  <img
                    src={coverImage.url}
                    alt="课程封面预览"
                    style={{ width: 300, height: 181, objectFit: 'contain', border: '1px solid #d9d9d9', backgroundColor: '#f5f5f5' }}
                  />
                  <div style={{ marginLeft: 16 }}>
                    <p>{coverImage.name}</p>
                    <Button danger onClick={removeCoverImage}>
                      移除
                    </Button>
                  </div>
                </div>
              )}

              <p style={{ marginTop: 8, color: '#666', fontSize: '12px' }}>
                支持上传jpg、jpeg、png格式文件
              </p>
            </div>
          </Form.Item>

          <Form.Item
            name="videos"
            label={<Text strong>课程视频</Text>}
            rules={[
              {
                validator: () => {
                  if (!videos || videos.length === 0) {
                    return Promise.reject(new Error('请至少上传一个课程视频'));
                  }
                  const fileNames = videos.map(video => video.name);
                  const uniqueFileNames = new Set(fileNames);
                  if (fileNames.length !== uniqueFileNames.size) {
                    return Promise.reject(new Error('视频标题不能重复'));
                  } else {
                    return Promise.resolve();
                  }
                },
              },
            ]}
            initialValue={[]}
            htmlFor="videos_upload"
          >
            <div>
              <Dragger {...videoUploadProps} id='videos_upload'>
                <p className="ant-upload-drag-icon">
                  <InboxOutlined />
                </p>
                <p className="ant-upload-text">点击或拖拽视频文件到此处上传</p>
                <p className="ant-upload-hint">
                  支持上传多个mp4、avi、mov格式文件（请逐一选择），建议每个文件大小不超过100MB
                </p>
              </Dragger>

              {videos.length > 0 && (
                <div style={{ marginTop: 24 }}>
                  <Text strong>已选择的视频：</Text>
                  <Text style={{ marginLeft: 2 }}>（在下方修改视频标题和顺序, 文件名禁止包含英文逗号","）</Text>
                  <div style={{ marginTop: 12 }}>
                    {videos.map((video, index) => (
                      <div
                        key={video.uid}
                        style={{
                          display: 'flex',
                          alignItems: 'center',
                          width: '100%',
                          padding: '12px 0',
                          borderBottom: index < videos.length - 1 ? '1px solid #f0f0f0' : 'none'
                        }}
                      >
                        <Input
                          id={video.uid}
                          value={video.name}
                          onChange={(e) => renameVideo(video.uid, e.target.value)}
                          style={{ width: 350, marginRight: 24 }}
                        />
                        {video.sizeInMB && <Text style={{ marginRight: 24 }}>大小：{video.sizeInMB} MB</Text>}
                        <Text style={{ marginRight: 24 }}>时长：{video.duration > 0 ?
                          `${Math.floor(video.duration / 60)}:${Math.floor(video.duration % 60).toString().padStart(2, '0')}` :
                          '计算中'}</Text>
                        <Space>
                          <Button
                            icon={<UpOutlined />}
                            size="small"
                            onClick={() => reorderVideo(index, index - 1)}
                            disabled={index === 0}
                          />
                          <Button
                            icon={<DownOutlined />}
                            size="small"
                            onClick={() => reorderVideo(index, index + 1)}
                            disabled={index === videos.length - 1}
                          />
                          <Button
                            icon={<DeleteOutlined />}
                            size="small"
                            danger
                            onClick={() => deleteVideo(video.uid)}
                          />
                        </Space>
                      </div>
                    ))}
                  </div>
                </div>
              )}
            </div>
          </Form.Item>

          <Form.Item>
            <Space size="middle" className="mt-2">
              {/* 发布课程按钮 */}
              <Button type="primary" htmlType="submit">
                {originCourseID > 0 ? '保存修改' : '发布课程'}
              </Button>
              {/* 重置按钮 */}
              <Button onClick={() => {
                form.resetFields();
                setCoverImage(null);
                setSelectedPaymentMethods(['monthly', 'yearly', 'lifetime']);
                setVideos([]);
              }}>
                清空
              </Button>
            </Space>
          </Form.Item>
        </Form>
      </Card>
    </Modal >
  );
};

export default CreateOrEditCourseModal;
