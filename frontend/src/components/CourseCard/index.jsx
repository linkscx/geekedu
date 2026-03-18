const CourseCard = ({ item }) => {
  item = item || {
    title: '课程标题',
    created_by: 1,
    cover_image: '',
    url: '#',
  };
  return (
    <a href={item.url} target="_blank" className="block w-52 mx-1 my-1 bg-white rounded-lg 
    shadow-sm overflow-hidden transition-all hover:shadow-md hover:-translate-y-0.5">
      {/* 卡片封面+标签区域 */}
      <div className="relative w-full h-45">
        <img
          src={item.cover_image || null}
          className="w-full h-full object-cover"
        />
      </div>
      {/* 卡片内容区域 */}
      <div className="p-3">
        <h3 className="font-semibold text-base mb-1 line-clamp-1">{item.title}</h3>
        <p className="text-gray-500 text-m">@{item.created_by_name}</p>
      </div>
    </a>
  );
};

export default CourseCard;
